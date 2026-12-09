package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type agentLookup struct{ api *client }
type lookupState struct {
	ID      types.String `tfsdk:"id"`
	Version types.Int64  `tfsdk:"version"`
	Name    types.String `tfsdk:"name"`
}

func (*agentLookup) Metadata(_ context.Context, q datasource.MetadataRequest, r *datasource.MetadataResponse) {
	r.TypeName = q.ProviderTypeName + "_agent"
}

func (*agentLookup) Schema(_ context.Context, _ datasource.SchemaRequest, r *datasource.SchemaResponse) {
	r.Schema = schema.Schema{Description: "Looks up an active agent by ID, including manifest-managed agents.", Attributes: map[string]schema.Attribute{
		"id":      schema.StringAttribute{Required: true},
		"version": schema.Int64Attribute{Computed: true},
		"name":    schema.StringAttribute{Computed: true},
	}}
}

func (a *agentLookup) Configure(_ context.Context, q datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if q.ProviderData != nil {
		a.api = q.ProviderData.(*client)
	}
}

func (a *agentLookup) Read(ctx context.Context, q datasource.ReadRequest, r *datasource.ReadResponse) {
	var s lookupState
	r.Diagnostics.Append(q.Config.Get(ctx, &s)...)
	if r.Diagnostics.HasError() {
		return
	}
	var agent AgentResponse
	_, err := a.api.request(ctx, "GET", agentPath(s.ID.ValueString()), nil, &agent)
	if err != nil {
		r.Diagnostics.AddError("Agent lookup failed", err.Error())
		return
	}
	if agent.ID != s.ID.ValueString() || agent.Archived != nil || agent.Version < 1 {
		r.Diagnostics.AddError("Agent unavailable", "Expected an active agent with the requested ID and a version.")
		return
	}
	s.Version = types.Int64Value(agent.Version)
	s.Name = types.StringValue(agent.Name)
	r.Diagnostics.Append(r.State.Set(ctx, s)...)
}
