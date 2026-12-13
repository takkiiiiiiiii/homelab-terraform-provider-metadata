package provider

import (
	"context"
	"os"
	"strconv"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/takkiiiiiiiii/homelab-terraform-provider-metadata/internal/client"
)

const Address = "homelab.internal/takkiiiiiiiii/metadata"

type metadataProvider struct{}

func New() provider.Provider { return &metadataProvider{} }
func (*metadataProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "metadata"
	resp.Version = "0.1.0"
}

func (*metadataProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{
		"endpoint":      schema.StringAttribute{Optional: true},
		"seed_endpoint": schema.StringAttribute{Optional: true},
		"token":         schema.StringAttribute{Optional: true, Sensitive: true},
		"timeout":       schema.Int64Attribute{Optional: true},
	}}
}

type settings struct {
	Endpoint types.String `tfsdk:"endpoint"`
	Seed     types.String `tfsdk:"seed_endpoint"`
	Token    types.String `tfsdk:"token"`
	Timeout  types.Int64  `tfsdk:"timeout"`
}

func configured(v types.String, env string) string {
	if v.IsNull() {
		return os.Getenv(env)
	}
	return v.ValueString()
}

func (*metadataProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var s settings
	resp.Diagnostics.Append(req.Config.Get(ctx, &s)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if s.Endpoint.IsUnknown() || s.Seed.IsUnknown() || s.Token.IsUnknown() || s.Timeout.IsUnknown() {
		resp.Diagnostics.AddError("Unknown provider configuration", "Resolve endpoint, seed_endpoint, token and timeout before using the provider.")
		return
	}
	seconds := s.Timeout.ValueInt64()
	if s.Timeout.IsNull() {
		seconds = 30
		if v, ok := os.LookupEnv("METADATA_API_TIMEOUT"); ok {
			var e error
			seconds, e = strconv.ParseInt(v, 10, 64)
			if e != nil {
				seconds = 0
			}
		}
	}
	if seconds <= 0 || seconds > int64((1<<63-1)/time.Second) {
		resp.Diagnostics.AddError("Invalid timeout", "Supply a positive timeout in seconds.")
		return
	}
	c, err := client.New(configured(s.Endpoint, "METADATA_API_ENDPOINT"), configured(s.Seed, "METADATA_SEED_ENDPOINT"), configured(s.Token, "METADATA_API_TOKEN"), time.Duration(seconds)*time.Second)
	if report(&resp.Diagnostics, err) {
		return
	}
	resp.ResourceData = c
	resp.DataSourceData = c
}

func (*metadataProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{func() resource.Resource { return &instanceResource{} }, func() resource.Resource { return &sshKeyResource{} }}
}

func (*metadataProvider) DataSources(context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{hypervisorSource, networkSource, keySource, func() datasource.DataSource { return &ipSource{} }}
}

func report(d *diag.Diagnostics, err error) bool {
	if err == nil {
		return false
	}
	d.AddError("Metadata operation failed", err.Error())
	return true
}

type resourceClient struct{ api *client.Client }

func (r *resourceClient) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.api = req.ProviderData.(*client.Client)
	}
}

type sourceClient struct{ api *client.Client }

func (s *sourceClient) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData != nil {
		s.api = req.ProviderData.(*client.Client)
	}
}
