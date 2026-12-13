package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func required(v ...validator.String) schema.StringAttribute {
	return schema.StringAttribute{Required: true, Validators: v}
}

func replacement(v ...validator.String) schema.StringAttribute {
	a := required(v...)
	a.PlanModifiers = []planmodifier.String{stringplanmodifier.RequiresReplace()}
	return a
}

func flag(v bool) schema.BoolAttribute {
	return schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(v)}
}

func (*instanceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	nic := map[string]schema.Attribute{
		"name":         required(pattern("^[A-Za-z0-9_-]{1,32}$", "1 to 32 interface name characters")),
		"network_id":   required(idCheck),
		"mac_address":  required(pattern("^([0-9a-f]{2}:){5}[0-9a-f]{2}$", "six lowercase colon-separated MAC octets")),
		"ip_addresses": schema.SetAttribute{Required: true, ElementType: types.StringType, Validators: []validator.Set{setvalidator.SizeAtLeast(1), setvalidator.ValueStringsAre(ipv4Check)}},
	}
	cloud := map[string]schema.Attribute{
		"username":       required(pattern("^[a-z_][a-z0-9_-]{0,31}$", "a Unix username"), stringCheck{"Supply a non-root username.", func(s string) bool { return s != "root" }}),
		"timezone":       schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("Asia/Tokyo"), Validators: []validator.String{timezoneCheck}},
		"ssh_pwauth":     flag(false),
		"disable_root":   flag(true),
		"sudo_nopasswd":  flag(false),
		"package_update": flag(false),
		"packages":       schema.ListAttribute{Optional: true, Computed: true, ElementType: types.StringType, Default: listdefault.StaticValue(types.ListValueMust(types.StringType, []attr.Value{})), Validators: []validator.List{listvalidator.ValueStringsAre(stringvalidator.LengthAtLeast(1))}},
		"vendor_data":    schema.StringAttribute{Optional: true, Sensitive: true, Validators: []validator.String{stringCheck{"Supply at most 65535 UTF-8 bytes.", func(s string) bool { return len(s) <= 65535 }}}},
	}
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{
		"id":                 replacement(pattern("^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$", "a lowercase UUID")),
		"hostname":           required(pattern("^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$", "a lowercase hostname")),
		"hypervisor_id":      required(idCheck),
		"role":               required(stringvalidator.LengthBetween(1, 63)),
		"environment":        required(stringvalidator.LengthBetween(1, 32)),
		"description":        schema.StringAttribute{Optional: true, Validators: []validator.String{stringvalidator.LengthAtMost(255)}},
		"network_interfaces": schema.ListNestedAttribute{Required: true, NestedObject: schema.NestedAttributeObject{Attributes: nic}, Validators: []validator.List{listvalidator.SizeBetween(1, 1)}},
		"cloud_config":       schema.SingleNestedAttribute{Required: true, Attributes: cloud},
		"ssh_key_ids":        schema.SetAttribute{Required: true, ElementType: types.StringType, Validators: []validator.Set{setvalidator.ValueStringsAre(idCheck)}},
		"metadata_token":     schema.StringAttribute{Required: true, Sensitive: true, Validators: []validator.String{pattern("^[0-9a-fA-F]{64}$", "64 hexadecimal characters")}},
		"seed_url":           schema.StringAttribute{Computed: true, Sensitive: true},
		"smbios_serial":      schema.StringAttribute{Computed: true, Sensitive: true},
	}}
}
