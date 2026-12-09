package provider

import (
	"context"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"math"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type deploymentResource struct{ api *client }
type deploymentState struct {
	ID      types.String `tfsdk:"id"`
	Org     types.String `tfsdk:"organization_id"`
	Name    types.String `tfsdk:"name"`
	AgentID types.String `tfsdk:"agent_id"`
	Version types.Int64  `tfsdk:"agent_version"`
	Kickoff types.String `tfsdk:"kickoff"`
}

func (*deploymentResource) Metadata(_ context.Context, q resource.MetadataRequest, r *resource.MetadataResponse) {
	r.TypeName = q.ProviderTypeName + "_deployment"
}

func (*deploymentResource) Schema(_ context.Context, _ resource.SchemaRequest, r *resource.SchemaResponse) {
	immutable := schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}}
	r.Schema = schema.Schema{Description: "An actor-owned deployment pinned to one agent revision with a text kickoff.", Attributes: map[string]schema.Attribute{
		"id":              schema.StringAttribute{Computed: true},
		"organization_id": immutable,
		"agent_id":        immutable,
		"agent_version":   schema.Int64Attribute{Required: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}},
		"name":            schema.StringAttribute{Required: true},
		"kickoff":         schema.StringAttribute{Required: true},
	}}
}

func (*deploymentResource) ValidateConfig(ctx context.Context, q resource.ValidateConfigRequest, r *resource.ValidateConfigResponse) {
	var pin types.Int64
	field := path.Root("agent_version")
	r.Diagnostics.Append(q.Config.GetAttribute(ctx, field, &pin)...)
	if !pin.IsUnknown() && !pin.IsNull() && (pin.ValueInt64() < 1 || pin.ValueInt64() > math.MaxUint32) {
		r.Diagnostics.AddAttributeError(field, "Invalid agent version", "Use an agent revision between 1 and 4294967295.")
	}
}

func (d *deploymentResource) Configure(_ context.Context, q resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if q.ProviderData != nil {
		d.api = q.ProviderData.(*client)
	}
}

func (s deploymentState) path() string {
	return "/v1/deployments/" + url.PathEscape(s.ID.ValueString())
}

func (s deploymentState) blocks() []TextBlock {
	return []TextBlock{{Type: "text", Text: s.Kickoff.ValueString()}}
}

func (s *deploymentState) sync(v Deployment) error {
	if v.ID == "" || (!s.ID.IsUnknown() && !s.ID.IsNull() && s.ID.ValueString() != v.ID) {
		return fmt.Errorf("deployment response has an unexpected ID")
	}
	if v.Managed != nil {
		return fmt.Errorf("deployment is manifest-managed")
	}
	if v.Org == nil || *v.Org != s.Org.ValueString() {
		return fmt.Errorf("deployment belongs to an unexpected organization")
	}
	if v.AgentID == "" || v.AgentVersion == nil {
		return fmt.Errorf("deployment requires a pinned agent")
	}
	if len(v.Kickoff) != 1 || v.Kickoff[0].Type != "text" {
		return fmt.Errorf("expected one text kickoff block")
	}
	s.ID = types.StringValue(v.ID)
	s.Name = types.StringValue(v.Name)
	s.AgentID = types.StringValue(v.AgentID)
	s.Version = types.Int64Value(*v.AgentVersion)
	s.Kickoff = types.StringValue(v.Kickoff[0].Text)
	return nil
}

func (d *deploymentResource) Create(ctx context.Context, q resource.CreateRequest, r *resource.CreateResponse) {
	var s deploymentState
	r.Diagnostics.Append(q.Plan.Get(ctx, &s)...)
	if r.Diagnostics.HasError() {
		return
	}
	body := CreateDeploymentRequest{Name: s.Name.ValueString(), Org: s.Org.ValueStringPointer(), Agent: PinnedAgent{ID: s.AgentID.ValueString(), Version: s.Version.ValueInt64()}, Kickoff: s.blocks()}
	var v Deployment
	_, err := d.api.request(ctx, "POST", "/v1/deployments", body, &v)
	if err == nil {
		err = s.sync(v)
	}
	if err != nil {
		r.Diagnostics.AddError("Could not create deployment", err.Error())
		return
	}
	r.Diagnostics.Append(r.State.Set(ctx, s)...)
}

func (d *deploymentResource) Read(ctx context.Context, q resource.ReadRequest, r *resource.ReadResponse) {
	var s deploymentState
	r.Diagnostics.Append(q.State.Get(ctx, &s)...)
	if r.Diagnostics.HasError() {
		return
	}
	var v Deployment
	status, err := d.api.request(ctx, "GET", s.path(), nil, &v)
	if err == nil {
		err = s.sync(v)
	}
	if err != nil {
		detail := err.Error()
		if status == 404 {
			detail += ". Confirm you are using the original actor. If deletion is independently confirmed, remove the deployment from state."
		}
		r.Diagnostics.AddError("Could not refresh deployment", detail)
		return
	}
	r.Diagnostics.Append(r.State.Set(ctx, s)...)
}

func (d *deploymentResource) Update(ctx context.Context, q resource.UpdateRequest, r *resource.UpdateResponse) {
	var plan, state deploymentState
	r.Diagnostics.Append(q.Plan.Get(ctx, &plan)...)
	r.Diagnostics.Append(q.State.Get(ctx, &state)...)
	if r.Diagnostics.HasError() {
		return
	}
	var patch PatchDeploymentRequest
	if !plan.Name.Equal(state.Name) {
		patch.Name = plan.Name.ValueStringPointer()
	}
	if !plan.Kickoff.Equal(state.Kickoff) {
		patch.Kickoff = plan.blocks()
	}
	var v Deployment
	_, err := d.api.request(ctx, "PATCH", state.path(), patch, &v)
	if err == nil {
		err = state.sync(v)
	}
	if err != nil {
		r.Diagnostics.AddError("Could not update deployment", err.Error())
		return
	}
	r.Diagnostics.Append(r.State.Set(ctx, state)...)
}

func (d *deploymentResource) Delete(ctx context.Context, q resource.DeleteRequest, r *resource.DeleteResponse) {
	var s deploymentState
	r.Diagnostics.Append(q.State.Get(ctx, &s)...)
	if r.Diagnostics.HasError() {
		return
	}
	status, err := d.api.request(ctx, "DELETE", s.path(), nil, nil)
	if err != nil {
		r.Diagnostics.AddError("Could not delete deployment", err.Error())
		return
	}
	if status != 204 {
		r.Diagnostics.AddError("Unconfirmed deletion", fmt.Sprintf("Expected HTTP 204, received %d.", status))
	}
}
