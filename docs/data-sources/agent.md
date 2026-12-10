---
page_title: "clusterbase_agent Data Source"
description: "Read an active agent definition by ID."
---

# clusterbase_agent

Provide the required string `id` to read the agent's `name` and current integer `version`. This includes manifest-managed definitions.

```terraform
data "clusterbase_agent" "existing" {
  id = var.agent_id
}
```
