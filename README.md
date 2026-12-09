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
