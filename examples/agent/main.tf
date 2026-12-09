terraform {
  required_providers {
    clusterbase = {
      source = "clusterbase/clusterbase"
    }
  }
}

variable "organization_id" { type = string }
variable "model" { type = string }

resource "clusterbase_agent" "reviewer" {
  organization_id = var.organization_id
  name            = "Review assistant"
  model           = var.model
  system          = "Summarize the changes and identify open questions."
  metadata        = { team = "engineering" }
}

output "agent_id" { value = clusterbase_agent.reviewer.id }
output "version" { value = clusterbase_agent.reviewer.version }
