"""Generate the provider's projection of the pinned Agents OpenAPI schemas."""
import argparse
import json
import subprocess
from pathlib import Path

root = Path(__file__).resolve().parents[1]
source = "docs/managed-agents/openapi.json"
revision = "8f25ae43a2e7c34f62bfa18583c44bc8b75d4541"
parser = argparse.ArgumentParser()
parser.add_argument("--check", action="store_true")
parser.add_argument("--agents", type=Path, default=root.parent / "agents")
args = parser.parse_args()
schemas = json.loads(subprocess.check_output(
    ["git", "-C", args.agents, "show", f"{revision}:{source}"]
))["components"]["schemas"]

fields = {
    "AgentResponse": "id org_id definition_source managed_source archived_at name model system version metadata",
    "CreateAgentRequest": "org_id name model system metadata",
    "AgentPatch": "version name model system metadata",
    "AgentList": "data has_more",
}
names = {"id": "ID", "org_id": "Org", "definition_source": "Source",
         "managed_source": "Managed", "archived_at": "Archived", "has_more": "HasMore"}
lines = ["// Code generated from Agents OpenAPI. DO NOT EDIT.", "package provider"]
for model, selected in fields.items():
    schema = schemas[model]
    lines.append(f"type {model} struct {{")
    for key in selected.split():
        prop = schema["properties"][key]
        if "$ref" in prop:
            prop = schemas[prop["$ref"].split("/")[-1]]
        kind = prop["type"]
        if isinstance(kind, list):
            kind, = [t for t in kind if t != "null"]
        if kind == "array":
            typ = "[]" + prop["items"]["$ref"].split("/")[-1]
        elif kind == "object":
            assert prop["additionalProperties"]["type"] == "string"
            typ = "map[string]string"
        else:
            typ = {"string": "string", "integer": "int64", "boolean": "bool"}[kind]
        optional = key not in schema.get("required", [])
        if optional and kind != "object":
            typ = "*" + typ
        if model == "AgentPatch" and key == "system":
            typ = "**string"  # omitted, explicit null, or a string
        if model == "AgentList" and key == "has_more":
            typ = "*bool"  # require presence before treating a list as complete
        tag = key + (",omitempty" if optional else "")
        lines.append(f'{names.get(key, key.title())} {typ} `json:"{tag}"`')
    lines.append("}")
generated = subprocess.check_output(["gofmt"], input="\n".join(lines).encode())
destination = root / "internal/provider/wire_gen.go"
if args.check:
    if destination.read_bytes() != generated:
        raise SystemExit("Regenerate the provider bindings with python3 scripts/generate.py")
else:
    destination.write_bytes(generated)
