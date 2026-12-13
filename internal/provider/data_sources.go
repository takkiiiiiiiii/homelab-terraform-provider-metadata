package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/takkiiiiiiiii/homelab-terraform-provider-metadata/internal/client"
)

type namedSource[T any] struct {
	sourceClient
	suffix, collection string
	attributes         map[string]schema.Attribute
	name               func(T) string
}

func computedStrings(names ...string) map[string]schema.Attribute {
	a := map[string]schema.Attribute{}
	for _, n := range names {
		a[n] = schema.StringAttribute{Computed: true}
	}
	return a
}

func hypervisorSource() datasource.DataSource {
	return &namedSource[client.Hypervisor]{suffix: "hypervisor", collection: "hypervisors", attributes: computedStrings("management_ip", "description"), name: func(h client.Hypervisor) string { return h.Name }}
}

func networkSource() datasource.DataSource {
	a := computedStrings("cidr", "gateway", "dhcp_start", "dhcp_end", "description")
	a["nameservers"] = schema.ListAttribute{Computed: true, ElementType: types.StringType}
	return &namedSource[client.Network]{suffix: "network", collection: "networks", attributes: a, name: func(n client.Network) string { return n.Name }}
}

func keySource() datasource.DataSource {
	return &namedSource[client.SSHKey]{suffix: "ssh_key", collection: "ssh-keys", attributes: computedStrings("public_key"), name: keyName}
}

func (s *namedSource[T]) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + s.suffix
}

func (s *namedSource[T]) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	a := map[string]schema.Attribute{
		"id":   schema.StringAttribute{Optional: true, Computed: true, Validators: []validator.String{idCheck, stringvalidator.ExactlyOneOf(path.MatchRoot("name"))}},
		"name": schema.StringAttribute{Optional: true, Computed: true, Validators: []validator.String{stringvalidator.LengthAtLeast(1)}},
	}
	for k, v := range s.attributes {
		a[k] = v
	}
	resp.Schema = schema.Schema{Attributes: a}
}

func (s *namedSource[T]) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var id, name types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("id"), &id)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("name"), &name)...)
	if resp.Diagnostics.HasError() {
		return
	}
	v, err := client.Lookup(ctx, s.api, s.collection, client.ID(id.ValueString()), name.ValueString(), s.name)
	if !report(&resp.Diagnostics, err) {
		resp.Diagnostics.Append(resp.State.Set(ctx, &v)...)
	}
}

type ipSource struct{ sourceClient }

func (*ipSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ip_addresses"
}

func (*ipSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{"network_id": schema.StringAttribute{Required: true, Validators: []validator.String{idCheck}},
		"addresses": schema.ListNestedAttribute{Computed: true, NestedObject: schema.NestedAttributeObject{Attributes: computedStrings("id", "network_id", "interface_id", "ip_address", "description")}},
	}}
}

func (s *ipSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state struct {
		NetworkID client.ID   `tfsdk:"network_id"`
		Addresses []client.IP `tfsdk:"addresses"`
	}
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("network_id"), &state.NetworkID)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := s.api.Do(ctx, "GET", "networks/"+string(state.NetworkID)+"/ip-addresses", nil, &state.Addresses)
	if !report(&resp.Diagnostics, err) {
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	}
}
