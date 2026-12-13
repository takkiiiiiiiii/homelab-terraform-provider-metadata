package provider

import (
	"context"
	"net/netip"
	"regexp"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/takkiiiiiiiii/homelab-terraform-provider-metadata/internal/client"
	"golang.org/x/crypto/ssh"
)

type stringCheck struct {
	description string
	valid       func(string) bool
}

func (s stringCheck) Description(context.Context) string         { return s.description }
func (s stringCheck) MarkdownDescription(context.Context) string { return s.description }
func (s stringCheck) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	v := req.ConfigValue
	if !v.IsNull() && !v.IsUnknown() && !s.valid(v.ValueString()) {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid attribute value", s.description)
	}
}

var idCheck = stringCheck{"Supply a positive canonical decimal uint64.", func(s string) bool { _, e := client.ParseID(s); return e == nil }}
var ipv4Check = stringCheck{"Supply an IPv4 address.", func(s string) bool { a, e := netip.ParseAddr(s); return e == nil && a.Is4() }}
var keyCheck = stringCheck{"Supply one OpenSSH public key without authorized_keys options.", func(s string) bool {
	if len(s) > 65535 || strings.TrimSpace(s) != s || strings.ContainsAny(s, "\r\n") {
		return false
	}
	key, _, opts, rest, e := ssh.ParseAuthorizedKey([]byte(s))
	return e == nil && len(opts) == 0 && len(rest) == 0 && strings.Fields(s)[0] == key.Type()
}}
var timezoneCheck = stringCheck{"Supply a valid IANA timezone or UTC.", func(s string) bool {
	_, e := time.LoadLocation(s)
	return s != "" && s != "Local" && len(s) <= 64 && e == nil
}}

func pattern(expr, desc string) validator.String {
	return stringCheck{"Expected " + desc + ".", regexp.MustCompile(expr).MatchString}
}
