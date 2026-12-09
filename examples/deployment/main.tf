terraform {
  required_providers {
    clusterbase = { source = "clusterbase/clusterbase" }
  }
}

variable "organization_id" { type = string }
variable "model" { type = string }
variable "existing_agent_id" { type = string }

resource "clusterbase_agent" "sample" {
  organization_id = var.organization_id
  name            = "Terraform deployment example"
  model           = var.model
  system          = "Respond with the word ready."
}

data "clusterbase_agent" "existing" {
  id = var.existing_agent_id
}

resource "clusterbase_deployment" "sample" {
  organization_id = var.organization_id
  name            = "Terraform sample"
  agent_id        = clusterbase_agent.sample.id
  agent_version   = clusterbase_agent.sample.version
  kickoff         = "Respond with the word ready."
}

resource "clusterbase_deployment" "existing" {
  organization_id = var.organization_id
  name            = "Terraform existing agent"
  agent_id        = data.clusterbase_agent.existing.id
  agent_version   = data.clusterbase_agent.existing.version
  kickoff         = "Respond with the word ready."
}
