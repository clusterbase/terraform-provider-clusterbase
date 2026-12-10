---
page_title: "clusterbase_agent Resource"
description: "Manage an organization-owned agent definition."
---

# clusterbase_agent

Required strings are `organization_id`, `name`, and `model`. Optional attributes are `system` (string) and `metadata` (map of nonempty strings). Read-only attributes are `id` and `version`. Changing the organization replaces the agent. Destroy archives it.

```terraform
resource "clusterbase_agent" "reviewer" {
  organization_id = var.organization_id
  name            = "Reviewer"
  model           = var.model
}
```

Import an existing customer-created agent with `terraform import clusterbase_agent.reviewer ORGANIZATION_ID/AGENT_ID`.
