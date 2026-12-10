# Clusterbase Terraform provider

Manage organization-owned customer agent definitions with Terraform. The provider source address is `clusterbase/clusterbase`. This development build runs locally.

## Run the example

Build the provider into a development directory:

```sh
mkdir -p "$PWD/bin"
go build -o "$PWD/bin/terraform-provider-clusterbase" .
```

Create a Terraform CLI configuration file with the absolute build directory:

```hcl
provider_installation {
  dev_overrides {
    "clusterbase/clusterbase" = "/absolute/path/to/terraform-provider-clusterbase/bin"
  }
  direct {}
}
```

Set `TF_CLI_CONFIG_FILE` to the path of that file. Supply the bearer credential through `CLUSTERBASE_TOKEN`. The organization API key scope for definitions is `agents:use`. An authorized user bearer also works. The default origin is `https://agents.clusterbase.dev`. To target staging, add this block to the example configuration:

```hcl
provider "clusterbase" {
  endpoint = "https://managed-agents.staging.clusterbase.dev"
}
```

Set `TF_VAR_organization_id` to the intended organization and `TF_VAR_model` to an available model ID. With the development override active, run:

```sh
terraform -chdir=examples/agent plan
terraform -chdir=examples/agent apply
```

## Agent lifecycle

The resource manages name, model, system instructions, and metadata. Changes to organization ID replace the agent. The service assigns the ID and version. Updates carry the version Terraform observed at refresh. If another writer changes the definition, review a fresh plan. Terraform owns the complete metadata map. Removing a key deletes it from the agent. Existing settings outside the schema are preserved during updates.

Import an existing customer-created agent into a matching configuration:

```sh
terraform -chdir=examples/agent import clusterbase_agent.reviewer 'ORGANIZATION_ID/AGENT_ID'
```

Manifest-managed agents stay under their manifest owner's control. Terraform destroy archives the agent and removes it from state. Its history remains on the service. An externally archived agent is replaced on the next apply. If a lookup returns 404, the provider checks access to the configured organization before accepting the agent as missing.

## Local verification

Run `make check` with Go, Terraform, Python 3 and OpenSSL installed. The gate builds the provider, runs Terraform against an isolated HTTPS fixture and verifies create, refresh, edit, import, conflict, access loss, manifest ownership and destroy. Live acceptance requires a reachable Agents service and an authorized credential.

The contract check reads the pinned Agents OpenAPI revision from a sibling `agents` Git checkout. The generated Go types are included for standalone builds.

## Deployments

The [deployment example](examples/deployment/main.tf) pins one deployment to a Terraform-managed agent and a second to an existing agent by ID. A user bearer for the same actor is required across deployment operations. Organization API keys can read agent definitions but the deployment API requires a user bearer.

Use `clusterbase_agent` as a data source to read the name and current version of an active agent, including a manifest-managed definition. A `clusterbase_deployment` manages a name, one text kickoff, organization, and explicit agent pin. Editing the name or kickoff updates the deployment in place. A change to the organization, agent ID, or version replaces it. For the tested actor-owned agent, a pinned revision could run immediately after editing, without a publish step. Applying the resource creates its configuration. Use the run action below for an explicit invocation.

Deployment reads return HTTP 404 for both an unknown ID and a different actor. On that response, refresh retains the state and reports the ambiguity. Confirm the actor and remote deletion before removing state manually.

Use Terraform’s `lifecycle { create_before_destroy = true }` when the previous deployment must stay available until the service accepts its replacement.

### Publish an agent revision

Terraform 1.14 and later can publish a specific revision with an action. The
credential needs permission to read and publish the agent. The provider checks
the organization before publishing and verifies the revision in the API receipt.

```hcl
action "clusterbase_publish_agent" "reviewer" {
  config {
    organization_id = var.organization_id
    agent_id        = clusterbase_agent.reviewer.id
    version         = clusterbase_agent.reviewer.version
  }
}
```

After creating the agent, invoke the action with
`terraform apply -invoke=action.clusterbase_publish_agent.reviewer`.

### Run a deployment

With an Agents release supporting the manual `Idempotency-Key` contract, invoke
`terraform apply -invoke=action.clusterbase_run_deployment.qa` to start a run.
Use a stable occurrence or CI job identifier. Retrying one invocation uses the
same key. Choose a new key when a separate, billable run is intended.

```hcl
action "clusterbase_run_deployment" "qa" {
  config {
    organization_id = var.organization_id
    deployment_id   = clusterbase_deployment.qa.id
    idempotency_key = var.occurrence_id
  }
}
```

The action confirms admission and reports the run and session IDs. Run history
provides terminal status after execution.
