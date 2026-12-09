package provider

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type agentResource struct{ api *client }
type agentState struct {
	ID       types.String `tfsdk:"id"`
	Org      types.String `tfsdk:"organization_id"`
	Name     types.String `tfsdk:"name"`
	Model    types.String `tfsdk:"model"`
	System   types.String `tfsdk:"system"`
	Metadata types.Map    `tfsdk:"metadata"`
	Version  types.Int64  `tfsdk:"version"`
}

func (a AgentResponse) state(org string, prior types.Map) (agentState, error) {
	if a.Org == nil || *a.Org != org || a.Source != "user" || a.Managed != nil {
		return agentState{}, fmt.Errorf("only customer-created agents belonging to organization %s can be managed; use the owning manifest for declarative agents", org)
	}
	if a.ID == "" || a.Version < 1 {
		return agentState{}, fmt.Errorf("missing agent identity or version in API response")
	}
	metadata := types.MapNull(types.StringType)
	if len(a.Metadata) > 0 || !prior.IsNull() && !prior.IsUnknown() {
		values := map[string]attr.Value{}
		for key, value := range a.Metadata {
			values[key] = types.StringValue(value)
		}
		metadata = types.MapValueMust(types.StringType, values)
	}
	return agentState{
		Metadata: metadata,
		ID:       types.StringValue(a.ID),
		Org:      types.StringValue(org),
		Name:     types.StringValue(a.Name),
		Model:    types.StringValue(a.Model),
		System:   types.StringPointerValue(a.System),
		Version:  types.Int64Value(a.Version),
	}, nil
}

func (*agentResource) Metadata(_ context.Context, q resource.MetadataRequest, r *resource.MetadataResponse) {
	r.TypeName = q.ProviderTypeName + "_agent"
}

func (*agentResource) Schema(_ context.Context, _ resource.SchemaRequest, r *resource.SchemaResponse) {
	r.Schema = schema.Schema{Description: "Manages a customer agent definition. Destroy archives the definition.", Attributes: map[string]schema.Attribute{
		"organization_id": schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		"metadata":        schema.MapAttribute{Optional: true, ElementType: types.StringType, Description: "Agent metadata. Empty-string values are reserved for removing keys."},
		"name":            schema.StringAttribute{Required: true},
		"model":           schema.StringAttribute{Required: true},
		"system":          schema.StringAttribute{Optional: true},
		"id":              schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"version":         schema.Int64Attribute{Computed: true},
	}}
}

func (a *agentResource) Configure(_ context.Context, q resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if q.ProviderData != nil {
		a.api = q.ProviderData.(*client)
	}
}

func (*agentResource) ValidateConfig(ctx context.Context, q resource.ValidateConfigRequest, r *resource.ValidateConfigResponse) {
	var m types.Map
	r.Diagnostics.Append(q.Config.GetAttribute(ctx, path.Root("metadata"), &m)...)
	for key, v := range m.Elements() {
		s := v.(types.String)
		if !s.IsUnknown() && s.ValueString() == "" {
			r.Diagnostics.AddAttributeError(path.Root("metadata").AtMapKey(key), "Invalid metadata value", "Use a nonempty string. Remove the key to delete it.")
		}
	}
}

func (a *agentResource) Create(ctx context.Context, q resource.CreateRequest, r *resource.CreateResponse) {
	var p agentState
	r.Diagnostics.Append(q.Plan.Get(ctx, &p)...)
	if r.Diagnostics.HasError() {
		return
	}
	body := CreateAgentRequest{Org: p.Org.ValueStringPointer(), Name: p.Name.ValueString(), Model: p.Model.ValueString(), System: p.System.ValueStringPointer()}
	if !p.Metadata.IsNull() {
		var values map[string]string
		r.Diagnostics.Append(p.Metadata.ElementsAs(ctx, &values, false)...)
		if r.Diagnostics.HasError() {
			return
		}
		body.Metadata = values
	}
	var v AgentResponse
	_, err := a.api.request(ctx, "POST", "/v1/agents", body, &v)
	if err != nil {
		r.Diagnostics.AddError("Could not create agent", err.Error())
		return
	}
	state, err := v.state(p.Org.ValueString(), p.Metadata)
	if err != nil {
		r.Diagnostics.AddError("Invalid created agent", err.Error())
		return
	}
	r.Diagnostics.Append(r.State.Set(ctx, state)...)
}

func (a *agentResource) lookup(ctx context.Context, s agentState) (agentState, bool, error) {
	var v AgentResponse
	status, err := a.api.request(ctx, "GET", agentPath(s.ID.ValueString()), nil, &v)
	if status == 404 {
		// The item endpoint also masks lost organization access with 404.
		var list AgentList
		_, err = a.api.request(ctx, "GET", "/v1/agents?org_id="+url.QueryEscape(s.Org.ValueString()), nil, &list)
		if err != nil {
			return agentState{}, false, err
		}
		if list.Data == nil || list.HasMore == nil || *list.HasMore {
			return agentState{}, false, fmt.Errorf("could not confirm agent absence from a complete organization listing")
		}
		for _, item := range list.Data {
			if item.ID == s.ID.ValueString() {
				return agentState{}, false, fmt.Errorf("organization listing still contains the missing agent")
			}
		}
		return agentState{}, false, nil
	}
	if err != nil {
		return agentState{}, false, err
	}
	if v.ID != s.ID.ValueString() {
		return agentState{}, false, fmt.Errorf("agent lookup returned an unexpected ID")
	}
	state, err := v.state(s.Org.ValueString(), s.Metadata)
	return state, v.Archived == nil, err
}

func (a *agentResource) Read(ctx context.Context, q resource.ReadRequest, r *resource.ReadResponse) {
	var s agentState
	r.Diagnostics.Append(q.State.Get(ctx, &s)...)
	if r.Diagnostics.HasError() {
		return
	}
	state, exists, err := a.lookup(ctx, s)
	if err != nil {
		r.Diagnostics.AddError("Could not refresh agent", err.Error())
		return
	}
	if !exists {
		r.State.RemoveResource(ctx)
		return
	}
	r.Diagnostics.Append(r.State.Set(ctx, state)...)
}

func (a *agentResource) Update(ctx context.Context, q resource.UpdateRequest, r *resource.UpdateResponse) {
	var p, s agentState
	r.Diagnostics.Append(q.Plan.Get(ctx, &p)...)
	r.Diagnostics.Append(q.State.Get(ctx, &s)...)
	if r.Diagnostics.HasError() {
		return
	}
	body := AgentPatch{Version: s.Version.ValueInt64()}
	if !p.Name.Equal(s.Name) {
		body.Name = p.Name.ValueStringPointer()
	}
	if !p.Model.Equal(s.Model) {
		body.Model = p.Model.ValueStringPointer()
	}
	if !p.System.Equal(s.System) {
		system := p.System.ValueStringPointer()
		body.System = &system
	}
	if !p.Metadata.Equal(s.Metadata) {
		changes := map[string]string{}
		for key := range s.Metadata.Elements() {
			changes[key] = ""
		}
		for key, value := range p.Metadata.Elements() {
			changes[key] = value.(types.String).ValueString()
		}
		body.Metadata = changes
	}
	var v AgentResponse
	_, err := a.api.request(ctx, "PATCH", agentPath(s.ID.ValueString()), body, &v)
	if err != nil {
		r.Diagnostics.AddError("Could not update agent", err.Error())
		return
	}
	state, err := v.state(s.Org.ValueString(), p.Metadata)
	if err != nil {
		r.Diagnostics.AddError("Invalid updated agent", err.Error())
		return
	}
	r.Diagnostics.Append(r.State.Set(ctx, state)...)
}

func (a *agentResource) Delete(ctx context.Context, q resource.DeleteRequest, r *resource.DeleteResponse) {
	var s agentState
	r.Diagnostics.Append(q.State.Get(ctx, &s)...)
	if r.Diagnostics.HasError() {
		return
	}
	_, exists, err := a.lookup(ctx, s)
	if err == nil && exists {
		var receipt AgentResponse
		_, err = a.api.request(ctx, "POST", agentPath(s.ID.ValueString())+"/archive", nil, &receipt)
		if err == nil && (receipt.ID != s.ID.ValueString() || receipt.Org == nil || *receipt.Org != s.Org.ValueString() || receipt.Archived == nil || *receipt.Archived == "") {
			err = fmt.Errorf("Agents API did not confirm archival of the requested agent")
		}
	}
	if err != nil {
		r.Diagnostics.AddError("Could not archive agent", err.Error())
	}
}

func (*agentResource) ImportState(ctx context.Context, q resource.ImportStateRequest, r *resource.ImportStateResponse) {
	org, id, ok := strings.Cut(q.ID, "/")
	if !ok || org == "" || id == "" || strings.Contains(id, "/") {
		r.Diagnostics.AddError("Invalid import ID", "Use organization_id/agent_id.")
		return
	}
	r.Diagnostics.Append(r.State.SetAttribute(ctx, path.Root("organization_id"), org)...)
	r.Diagnostics.Append(r.State.SetAttribute(ctx, path.Root("id"), id)...)
}
