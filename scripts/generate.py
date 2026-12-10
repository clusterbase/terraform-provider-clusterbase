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
parser.add_argument("--agents", type=Path, help="Refresh the public schema projection from the pinned service checkout")
args = parser.parse_args()
snapshot = root / "scripts" / "agent-schemas.json"
fields = {
    "PinnedAgent": "id version",
    "TextBlock": "type text",
    "CreateDeploymentRequest": "name org_id agent kickoff",
    "PatchDeploymentRequest": "name kickoff",
    "Deployment": "id name org_id agent_id agent_version managed_source kickoff",

    "AgentResponse": "id org_id definition_source managed_source archived_at name model system version metadata",
    "CreateAgentRequest": "org_id name model system metadata",
    "AgentPatch": "version name model system metadata",
    "AgentList": "data has_more",
}
if args.agents:
    schemas = json.loads(subprocess.check_output(
        ["git", "-C", args.agents, "show", f"{revision}:{source}"]
    ))["components"]["schemas"]

    schemas["PinnedAgent"] = next(v for v in schemas["AgentRef"]["oneOf"] if v["type"] == "object")
    schemas["TextBlock"] = next(v for v in schemas["TextBlock"]["oneOf"] if v["properties"]["type"]["enum"] == ["text"])
    # Keep only fields consumed by this provider.
    projected = {}
    for model, selected in fields.items():
        props = {}
        for key in selected.split():
            prop = schemas[model]["properties"][key]
            if prop.get("$ref", "").endswith("/AgentDefinitionSource"):
                prop = schemas["AgentDefinitionSource"]
            props[key] = {k: v for k, v in prop.items() if k in ("type", "$ref", "items", "additionalProperties")}
        projected[model] = {"required": sorted(set(selected.split()) & set(schemas[model].get("required", []))), "properties": props}
    content = json.dumps(projected, indent=2, sort_keys=True) + "\n"
    if args.check:
        if snapshot.read_text() != content:
            raise SystemExit("Public schema projection differs from the pinned service contract")
    else:
        snapshot.write_text(content)
schemas = json.loads(snapshot.read_text())
names = {"id": "ID", "org_id": "Org", "definition_source": "Source",
         "managed_source": "Managed", "archived_at": "Archived", "has_more": "HasMore", "agent_id": "AgentID", "agent_version": "AgentVersion"}
lines = ["// Code generated from Agents OpenAPI. DO NOT EDIT.", "package provider"]
for model, selected in fields.items():
    schema = schemas[model]
    lines.append(f"type {model} struct {{")
    for key in selected.split():
        prop = schema["properties"][key]
        if prop.get("$ref") == "#/components/schemas/AgentRef":
            lines.append('Agent PinnedAgent `json:"agent"`')
            continue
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
        if optional and kind not in ("object", "array"):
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
