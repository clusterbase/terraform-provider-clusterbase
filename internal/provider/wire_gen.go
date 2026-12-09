// Code generated from Agents OpenAPI. DO NOT EDIT.
package provider

type AgentResponse struct {
	ID       string            `json:"id"`
	Org      *string           `json:"org_id,omitempty"`
	Source   string            `json:"definition_source"`
	Managed  *string           `json:"managed_source,omitempty"`
	Archived *string           `json:"archived_at,omitempty"`
	Name     string            `json:"name"`
	Model    string            `json:"model"`
	System   *string           `json:"system,omitempty"`
	Version  int64             `json:"version"`
	Metadata map[string]string `json:"metadata"`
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
