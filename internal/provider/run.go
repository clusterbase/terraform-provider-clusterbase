package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type runDeploymentAction struct{ api *client }

func (*runDeploymentAction) Metadata(_ context.Context, q action.MetadataRequest, r *action.MetadataResponse) {
	r.TypeName = q.ProviderTypeName + "_run_deployment"
}

func (*runDeploymentAction) Schema(_ context.Context, _ action.SchemaRequest, r *action.SchemaResponse) {
	r.Schema = schema.Schema{
		Description: "Start a deployment run and report its admitted run and session IDs.",
		Attributes: map[string]schema.Attribute{
			"organization_id": schema.StringAttribute{Required: true},
			"deployment_id":   schema.StringAttribute{Required: true},
			"idempotency_key": schema.StringAttribute{Required: true, Description: "Stable identifier for one intended invocation. Reuse it when retrying."},
		},
	}
}

func (a *runDeploymentAction) Configure(_ context.Context, q action.ConfigureRequest, _ *action.ConfigureResponse) {
	if q.ProviderData != nil {
		a.api = q.ProviderData.(*client)
	}
}

func (a *runDeploymentAction) Invoke(ctx context.Context, q action.InvokeRequest, r *action.InvokeResponse) {
	var config struct {
		Org        types.String `tfsdk:"organization_id"`
		Deployment types.String `tfsdk:"deployment_id"`
		Key        types.String `tfsdk:"idempotency_key"`
	}
	r.Diagnostics.Append(q.Config.Get(ctx, &config)...)
	if r.Diagnostics.HasError() {
		return
	}
	org, id, key := config.Org.ValueString(), config.Deployment.ValueString(), config.Key.ValueString()
	if org == "" || id == "" || !validRunKey(key) {
		r.Diagnostics.AddError("Invalid invocation", "Provide an organization, deployment ID and retry key of 1 to 128 visible ASCII bytes.")
		return
	}
	path := deploymentPath(id)
	var target Deployment
	if _, err := a.api.request(ctx, "GET", path, nil, &target); err != nil {
		r.Diagnostics.AddError("Could not read deployment", err.Error())
		return
	}
	if target.ID != id || target.Org == nil || *target.Org != org {
		r.Diagnostics.AddError("Invalid deployment target", "The deployment must belong to the selected organization.")
		return
	}
	// Older Agents releases accept the same POST and silently ignore its retry key.
	if err := a.api.requireKeyedDeploymentRuns(ctx); err != nil {
		r.Diagnostics.AddError("Keyed deployment runs unavailable", err.Error())
		return
	}
	var receipt Session
	status, err := a.api.requestWithKey(ctx, "POST", path+"/run", nil, &receipt, key)
	if err != nil {
		r.Diagnostics.AddError("Deployment admission failed", err.Error())
		return
	}
	if status != 202 || receipt.ID == "" || receipt.RunID == nil || *receipt.RunID == "" || receipt.DeploymentID == nil || *receipt.DeploymentID != id || receipt.Org == nil || *receipt.Org != org {
		r.Diagnostics.AddError("Invalid run receipt", "Agents did not confirm the deployment, organization, run and session. Inspect deployment history before another invocation.")
		return
	}
	r.SendProgress(action.InvokeProgressEvent{Message: fmt.Sprintf("Admitted run %s in session %s", *receipt.RunID, receipt.ID)})
}

func validRunKey(key string) bool {
	if len(key) == 0 || len(key) > 128 {
		return false
	}
	for i := 0; i < len(key); i++ {
		if key[i] < 0x21 || key[i] > 0x7e {
			return false
		}
	}
	return true
}

func (c *client) requireKeyedDeploymentRuns(ctx context.Context) error {
	var spec struct {
		Paths map[string]struct {
			Post struct {
				Parameters []struct {
					Name string `json:"name"`
					In   string `json:"in"`
				} `json:"parameters"`
			} `json:"post"`
		} `json:"paths"`
	}
	if _, err := c.request(ctx, "GET", "/openapi.json", nil, &spec); err != nil {
		return err
	}
	for _, parameter := range spec.Paths["/v1/deployments/{id}/run"].Post.Parameters {
		if parameter.In == "header" && strings.EqualFold(parameter.Name, "Idempotency-Key") {
			return nil
		}
	}
	return fmt.Errorf("the Agents deployment run endpoint must advertise Idempotency-Key before a run can start")
}
