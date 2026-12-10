---
page_title: "clusterbase_deployment Resource"
description: "Deploy an agent at a specific revision."
---

# clusterbase_deployment

Use the same user identity for all operations. Required strings are `organization_id`, `name`, `agent_id`, and `kickoff`. The required integer `agent_version` pins the revision. Terraform reads the assigned `id`. Changing the organization, agent, or revision replaces the deployment. Invoke runs separately through the Agents API.

```terraform
resource "clusterbase_deployment" "reviewer" {
  organization_id = var.organization_id
  name            = "Review"
  agent_id        = clusterbase_agent.reviewer.id
  agent_version   = clusterbase_agent.reviewer.version
  kickoff         = "Review the proposed changes."
}
```
