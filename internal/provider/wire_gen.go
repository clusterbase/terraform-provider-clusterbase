// Code generated from Agents OpenAPI. DO NOT EDIT.
package provider

type PinnedAgent struct {
	ID      string `json:"id"`
	Version int64  `json:"version"`
}
type TextBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}
type CreateDeploymentRequest struct {
	Name    string      `json:"name"`
	Org     *string     `json:"org_id,omitempty"`
	Agent   PinnedAgent `json:"agent"`
	Kickoff []TextBlock `json:"kickoff"`
}
type PatchDeploymentRequest struct {
	Name    *string     `json:"name,omitempty"`
	Kickoff []TextBlock `json:"kickoff,omitempty"`
}
type Deployment struct {
	ID           string      `json:"id"`
	Name         string      `json:"name"`
	Org          *string     `json:"org_id,omitempty"`
	AgentID      string      `json:"agent_id"`
	AgentVersion *int64      `json:"agent_version,omitempty"`
	Managed      *string     `json:"managed_source,omitempty"`
	Kickoff      []TextBlock `json:"kickoff"`
}
type AgentResponse struct {
	ID               string            `json:"id"`
	Org              *string           `json:"org_id,omitempty"`
	Source           string            `json:"definition_source"`
	Managed          *string           `json:"managed_source,omitempty"`
	Archived         *string           `json:"archived_at,omitempty"`
	Name             string            `json:"name"`
	Model            string            `json:"model"`
	System           *string           `json:"system,omitempty"`
	Version          int64             `json:"version"`
	PublishedVersion *int64            `json:"published_version,omitempty"`
	Metadata         map[string]string `json:"metadata"`
}
type PublishAgentRequest struct {
	Version int64 `json:"version"`
}
type Session struct {
	ID           string  `json:"id"`
	DeploymentID *string `json:"deployment_id,omitempty"`
	Org          *string `json:"org_id,omitempty"`
	RunID        *string `json:"run_id,omitempty"`
}
type CreateAgentRequest struct {
	Org      *string           `json:"org_id,omitempty"`
	Name     string            `json:"name"`
	Model    string            `json:"model"`
	System   *string           `json:"system,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
}
type AgentPatch struct {
	Version  int64             `json:"version"`
	Name     *string           `json:"name,omitempty"`
	Model    *string           `json:"model,omitempty"`
	System   **string          `json:"system,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
}
type AgentList struct {
	Data    []AgentResponse `json:"data"`
	HasMore *bool           `json:"has_more"`
}
