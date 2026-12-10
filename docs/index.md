---
page_title: "Clusterbase Provider"
description: "Manage Clusterbase agent definitions and deployments."
---

# Clusterbase Provider

Set `CLUSTERBASE_TOKEN` to a bearer credential. Organization keys with the `agents:use` scope can manage agent definitions. Use a user bearer for actor-owned deployments.

```terraform
terraform {
  required_providers {
    clusterbase = {
      source  = "clusterbase/clusterbase"
      version = "~> 0.1.0"
    }
  }
}
```

Optional provider settings include `endpoint` (HTTPS origin, default `https://agents.clusterbase.dev`) and `token` (sensitive credential overriding the environment).
