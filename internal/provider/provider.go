package provider

import (
	"context"
	"net/url"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type clusterbase struct{}

func New() provider.Provider { return &clusterbase{} }
func (*clusterbase) Metadata(_ context.Context, _ provider.MetadataRequest, r *provider.MetadataResponse) {
	r.TypeName = "clusterbase"
	r.Version = "dev"
}

func (*clusterbase) Schema(_ context.Context, _ provider.SchemaRequest, r *provider.SchemaResponse) {
	r.Schema = schema.Schema{Attributes: map[string]schema.Attribute{
		"endpoint": schema.StringAttribute{Optional: true, Description: "HTTPS origin of the Agents API. Defaults to https://agents.clusterbase.dev."},
		"token":    schema.StringAttribute{Optional: true, Sensitive: true, Description: "Bearer credential. Defaults to CLUSTERBASE_TOKEN."},
	}}
}

func (*clusterbase) Configure(ctx context.Context, q provider.ConfigureRequest, r *provider.ConfigureResponse) {
	var cfg struct {
		Token    types.String `tfsdk:"token"`
		Endpoint types.String `tfsdk:"endpoint"`
	}
	r.Diagnostics.Append(q.Config.Get(ctx, &cfg)...)
	if r.Diagnostics.HasError() {
		return
	}
	if cfg.Token.IsUnknown() || cfg.Endpoint.IsUnknown() {
		r.Diagnostics.AddError("Unknown provider configuration", "Set the token and endpoint before planning agent resources.")
		return
	}
	token := cfg.Token.ValueString()
	if cfg.Token.IsNull() {
		token = os.Getenv("CLUSTERBASE_TOKEN")
	}
	if token == "" {
		r.Diagnostics.AddError("Missing Clusterbase credential", "Set CLUSTERBASE_TOKEN or configure token.")
		return
	}
	origin := cfg.Endpoint.ValueString()
	if cfg.Endpoint.IsNull() {
		origin = "https://agents.clusterbase.dev"
	}
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		r.Diagnostics.AddError("Invalid endpoint", "Use an HTTPS origin with no path, credentials, query, or fragment.")
		return
	}
	api := &client{endpoint: "https://" + u.Host, token: token}
	r.ActionData = api
	r.ResourceData = api
	r.DataSourceData = api
}

func (*clusterbase) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{func() resource.Resource { return &agentResource{} }, func() resource.Resource { return &deploymentResource{} }}
}

func (*clusterbase) DataSources(context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{func() datasource.DataSource { return &agentLookup{} }}
}

func (*clusterbase) Actions(context.Context) []func() action.Action {
	return []func() action.Action{func() action.Action { return &publishAgentAction{} }, func() action.Action { return &runDeploymentAction{} }}
}
