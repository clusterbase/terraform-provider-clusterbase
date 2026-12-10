"""Exercise the compiled provider through Terraform against an isolated HTTPS API."""
import json
import os
import ssl
import subprocess
import tempfile
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


class Agents(BaseHTTPRequestHandler):
    agent = {}
    deployments = {}
    membership = True
    missing = False
    listing = {"data": [], "has_more": False}
    archive_confirmed = True
    publish_confirmed = True
    publications = 0
    run_keys = []
    valid_run_receipt = True
    keyed_runs = True
    run_code = 202

    def log_message(self, *args):
        pass

    def reply(self, code, payload=None):
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(json.dumps(payload).encode())

    def authorized(self):
        if self.headers.get("Authorization") == "Bearer fixture":
            return True
        self.reply(401)
        return False

    def do_GET(self):
        if not self.authorized():
            return
        if self.path == "/openapi.json":
            params = [{"name": "Idempotency-Key", "in": "header"}] if self.keyed_runs else []
            return self.reply(200, {"paths": {"/v1/deployments/{id}/run": {"post": {"parameters": params}}}})
        if self.path in self.deployments:
            return self.reply(200, self.deployments[self.path])
        if self.path == "/v1/agents?org_id=org":
            return self.reply(200 if self.membership else 403, self.listing)
        if self.path == "/v1/agents/agent_1" and self.membership and not self.missing:
            return self.reply(200, self.agent)
        self.reply(404)

    def do_POST(self):
        if not self.authorized():
            return
        if self.path == "/v1/deployments/test-deployment/run":
            key = self.headers.get("Idempotency-Key")
            if not key:
                return self.reply(400)
            self.run_keys.append(key)
            receipt = dict(id="sesn-one", org_id="org", deployment_id="test-deployment", run_id="run-one")
            if not self.valid_run_receipt:
                receipt["org_id"] = "other"
            return self.reply(self.run_code, receipt)
        if self.path == "/v1/deployments":
            deployment = self.read_body()
            pin = deployment.pop("agent")
            deployment.update(id="test-deployment", agent_id=pin["id"], agent_version=pin["version"])
            self.deployments["/v1/deployments/test-deployment"] = deployment
            return self.reply(201, deployment)
        if self.path == "/v1/agents/agent_1/publish":
            type(self).publications += 1
            revision = self.read_body()["version"]
            if not self.publish_confirmed:
                return self.reply(200, dict(self.agent, published_version=revision + 1))
            if revision < 1 or revision > self.agent["version"]:
                return self.reply(404)
            self.agent["published_version"] = revision
            return self.reply(200, self.agent)
        if self.path == "/v1/agents/agent_1/archive":
            if not self.archive_confirmed:
                return self.reply(200, {})
            self.agent["archived_at"] = "2026-12-08T00:00:00Z"
            return self.reply(200, self.agent)
        if self.path != "/v1/agents":
            return self.reply(404)
        self.agent.update(self.read_body(), id="agent_1",
                          definition_source="user", version=1)
        self.reply(201, self.agent)

    def read_body(self):
        return json.loads(self.rfile.read(int(self.headers["Content-Length"])))

    def do_PATCH(self):
        if not self.authorized():
            return
        if self.path in self.deployments:
            self.deployments[self.path].update(self.read_body())
            return self.reply(200, self.deployments[self.path])
        if self.path != "/v1/agents/agent_1":
            return self.reply(404)
        patch = self.read_body()
        if patch.pop("version") != self.agent["version"]:
            return self.reply(409)
        for key, value in patch.pop("metadata", {}).items():
            if value:
                self.agent["metadata"][key] = value
            else:
                self.agent["metadata"].pop(key, None)
        self.agent.update(patch)
        self.agent["version"] += 1
        self.reply(200, self.agent)

    def do_DELETE(self):
        if not self.authorized():
            return
        if self.deployments.pop(self.path, None) is None:
            return self.reply(404)
        self.send_response(204)
        self.end_headers()


def exercise(work):
    cert, key = work / "cert.pem", work / "key.pem"
    subprocess.run(["openssl", "req", "-x509", "-newkey", "rsa:2048", "-nodes",
                    "-keyout", key, "-out", cert, "-subj", "/CN=localhost",
                    "-addext", "subjectAltName=IP:127.0.0.1", "-days", "1"],
                   check=True, stderr=subprocess.DEVNULL)
    server = ThreadingHTTPServer(("127.0.0.1", 0), Agents)
    tls = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
    tls.load_cert_chain(cert, key)
    server.socket = tls.wrap_socket(server.socket, server_side=True)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    binary = work / "bin" / "terraform-provider-clusterbase"
    subprocess.run(["go", "build", "-o", binary, "."], cwd=ROOT, check=True)
    rc = work / "terraform.rc"
    rc.write_text('provider_installation {\n dev_overrides {\n'
                  f'"clusterbase/clusterbase" = "{binary.parent}"\n }}\n}}\n')
    config = work / "main.tf"
    base = (ROOT / "examples/agent/main.tf").read_text()
    config.write_text(base + f'\nprovider "clusterbase" {{ endpoint = "https://127.0.0.1:{server.server_port}" }}\n')
    env = dict(os.environ, TF_CLI_CONFIG_FILE=str(rc), SSL_CERT_FILE=str(cert),
               CLUSTERBASE_TOKEN="fixture", TF_VAR_organization_id="org", TF_VAR_model="test")

    def tf(*args, expected=0):
        run = subprocess.run(["terraform", *args], cwd=work, env=env,
                             capture_output=True, text=True)
        assert run.returncode == expected, run.stdout + run.stderr
        return run.stdout + run.stderr

    tf("validate")
    tf("apply", "-auto-approve")
    publish_config = work / "publish.tf"
    publish_config.write_text('''action "clusterbase_publish_agent" "reviewer" {
  config {
    organization_id = var.organization_id
    agent_id = clusterbase_agent.reviewer.id
    version = clusterbase_agent.reviewer.version
  }
}
''')
    tf("apply", "-auto-approve", "-invoke=action.clusterbase_publish_agent.reviewer")
    assert Agents.agent["published_version"] == Agents.agent["version"]
    Agents.agent["version"] = 2
    action_hcl = publish_config.read_text().replace("clusterbase_agent.reviewer.version", "1")
    publish_config.write_text(action_hcl)
    tf("apply", "-auto-approve", "-invoke=action.clusterbase_publish_agent.reviewer")
    assert Agents.agent["published_version"] == 1 and Agents.agent["version"] == 2
    publish_config.write_text(action_hcl.replace("var.organization_id", '"wrong-org"'))
    assert "Invalid publication target" in tf("apply", "-auto-approve", "-invoke=action.clusterbase_publish_agent.reviewer", expected=1)
    assert Agents.publications == 2
    publish_config.write_text(action_hcl)
    Agents.publish_confirmed = False
    assert "Invalid publication receipt" in tf("apply", "-auto-approve", "-invoke=action.clusterbase_publish_agent.reviewer", expected=1)
    Agents.publish_confirmed = True
    publish_config.unlink()
    tf("plan", "-detailed-exitcode")
    config.write_text("\n".join(line for line in config.read_text().splitlines()
                                if not line.strip().startswith(("system ", "metadata "))))
    tf("apply", "-auto-approve")
    assert Agents.agent["system"] is None and Agents.agent["metadata"] == {}
    tf("state", "rm", "clusterbase_agent.reviewer")
    tf("import", "clusterbase_agent.reviewer", "org/agent_1")
    tf("plan", "-detailed-exitcode")
    Agents.agent.update(name="outside Terraform", version=3)
    tf("plan", "-out=change.tfplan", "-detailed-exitcode", expected=2)
    Agents.agent["version"] += 1
    assert "since planning" in tf("apply", "change.tfplan", expected=1)
    tf("apply", "-auto-approve")
    Agents.membership = False
    assert "403" in tf("plan", expected=1)
    Agents.membership = True
    Agents.agent["managed_source"] = "applied"
    assert "owning manifest" in tf("plan", expected=1)
    Agents.agent.pop("managed_source")
    Agents.missing = True
    Agents.listing = {"data": [Agents.agent], "has_more": False}
    assert "still contains" in tf("plan", expected=1)
    Agents.listing = {}
    assert "complete organization" in tf("plan", expected=1)
    Agents.missing = False
    Agents.archive_confirmed = False
    assert "confirm archival" in tf("destroy", "-auto-approve", expected=1)
    assert "clusterbase_agent.reviewer" in tf("state", "list")
    Agents.archive_confirmed = True
    tf("destroy", "-auto-approve")
    assert Agents.agent["archived_at"] and not tf("state", "list").strip()
    # Adopt an existing manifest agent as a read-only deployment input.
    Agents.agent.pop("archived_at")
    Agents.agent["managed_source"] = "applied"
    example = (ROOT / "examples/deployment/main.tf").read_text()
    lookup = example[example.index('data "clusterbase_agent"'):example.index('resource "clusterbase_deployment"')]
    deployment = example[example.index('resource "clusterbase_deployment" "existing"'):]
    config.write_text(config.read_text().split('resource "clusterbase_agent"')[0]
                      + f'provider "clusterbase" {{ endpoint = "https://127.0.0.1:{server.server_port}" }}\n'
                      + lookup.replace("var.existing_agent_id", '"agent_1"') + deployment)
    tf("apply", "-auto-approve")
    invocation = work / "invoke.tf"
    invoke_hcl = '''action "clusterbase_run_deployment" "qa" {
  config {
    organization_id = var.organization_id
    deployment_id = clusterbase_deployment.existing.id
    idempotency_key = "occurrence-one"
  }
}
'''
    def invoke(expected=0):
        return tf("apply", "-auto-approve", "-invoke=action.clusterbase_run_deployment.qa", expected=expected)
    invocation.write_text(invoke_hcl)
    for _ in range(2):
        output = invoke()
        assert "run-one" in output and "sesn-one" in output, output
    assert Agents.run_keys == ["occurrence-one", "occurrence-one"]
    invocation.write_text(invoke_hcl.replace("var.organization_id", '"other"'))
    assert "Invalid deployment target" in invoke(expected=1)
    invocation.write_text(invoke_hcl.replace("occurrence-one", "invalid key"))
    assert "Invalid invocation" in invoke(expected=1)
    assert len(Agents.run_keys) == 2
    invocation.write_text(invoke_hcl)
    Agents.keyed_runs = False
    assert "Keyed deployment runs unavailable" in invoke(expected=1)
    assert len(Agents.run_keys) == 2
    Agents.keyed_runs = True
    Agents.run_code = 200
    assert "Invalid run receipt" in invoke(expected=1)
    Agents.run_code = 202
    Agents.valid_run_receipt = False
    assert "Invalid run receipt" in invoke(expected=1)
    invocation.unlink()
    valid = config.read_text()
    for invalid in ("-1", "4294967296"):
        config.write_text(valid.replace("data.clusterbase_agent.existing.version", invalid))
        assert "Invalid agent version" in tf("plan", expected=1)
    config.write_text(valid.replace("Terraform existing agent", "Renamed")
                      .replace("Respond with the word ready.", "Say hello."))
    tf("apply", "-auto-approve")
    assert Agents.deployments["/v1/deployments/test-deployment"]["name"] == "Renamed"
    assert Agents.deployments["/v1/deployments/test-deployment"]["kickoff"] == [{"type": "text", "text": "Say hello."}]
    Agents.agent["version"] += 1
    tf("plan", "-out=pin.tfplan")
    plan = json.loads(tf("show", "-json", "pin.tfplan"))
    changes = next(item for item in plan["resource_changes"] if item["type"] == "clusterbase_deployment")
    assert changes["change"]["actions"] == ["delete", "create"]
    tf("apply", "pin.tfplan")
    tf("plan", "-detailed-exitcode")
    tf("destroy", "-auto-approve")
    assert not Agents.deployments and "archived_at" not in Agents.agent
    server.shutdown()
    server.server_close()


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as tmp:
        exercise(Path(tmp))
    print("Terraform agent lifecycle passed")
