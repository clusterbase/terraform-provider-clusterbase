package provider

import (
	"context"
	"math"

	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type publishAgentAction struct{ api *client }

func (*publishAgentAction) Metadata(_ context.Context, q action.MetadataRequest, r *action.MetadataResponse) {
	r.TypeName = q.ProviderTypeName + "_publish_agent"
}

func (*publishAgentAction) Schema(_ context.Context, _ action.SchemaRequest, r *action.SchemaResponse) {
	r.Schema = schema.Schema{
		Description: "Publish an exact revision of a customer agent in its organization.",
		Attributes: map[string]schema.Attribute{
			"organization_id": schema.StringAttribute{Required: true},
			"agent_id":        schema.StringAttribute{Required: true},
			"version":         schema.Int64Attribute{Required: true},
		},
	}
}

func (a *publishAgentAction) Configure(_ context.Context, q action.ConfigureRequest, _ *action.ConfigureResponse) {
	if q.ProviderData != nil {
		a.api = q.ProviderData.(*client)
	}
}

func (a *publishAgentAction) Invoke(ctx context.Context, q action.InvokeRequest, r *action.InvokeResponse) {
	var config struct {
		Org     types.String `tfsdk:"organization_id"`
		Agent   types.String `tfsdk:"agent_id"`
		Version types.Int64  `tfsdk:"version"`
	}
	r.Diagnostics.Append(q.Config.Get(ctx, &config)...)
	if r.Diagnostics.HasError() {
		return
	}
	id, org, version := config.Agent.ValueString(), config.Org.ValueString(), config.Version.ValueInt64()
	if id == "" || org == "" || version < 1 || version > math.MaxUint32 {
		r.Diagnostics.AddError("Invalid publication target", "Provide an organization, an agent ID, and a positive 32-bit revision.")
		return
	}
	path := agentPath(id)
	var current AgentResponse
	if _, err := a.api.request(ctx, "GET", path, nil, &current); err != nil {
		r.Diagnostics.AddError("Could not read publication target", err.Error())
		return
	}
	if current.ID != id || current.Org == nil || *current.Org != org || current.Source != "user" || current.Managed != nil || current.Archived != nil {
		r.Diagnostics.AddError("Invalid publication target", "The agent must be an active customer definition in the selected organization.")
		return
	}
	var receipt AgentResponse
	if _, err := a.api.request(ctx, "POST", path+"/publish", PublishAgentRequest{Version: version}, &receipt); err != nil {
		r.Diagnostics.AddError("Could not publish agent", err.Error())
		return
	}
	if receipt.ID != id || receipt.Org == nil || *receipt.Org != org || receipt.PublishedVersion == nil || *receipt.PublishedVersion != version {
		r.Diagnostics.AddError("Invalid publication receipt", "Agents did not confirm the requested organization, agent and published revision.")
	}
}
