package provider

import (
	"context"
	"errors"
	"reflect"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/takkiiiiiiiii/homelab-terraform-provider-metadata/internal/client"
)

type instanceResource struct{ resourceClient }
type instanceState struct {
	client.Instance
	Token  string       `tfsdk:"metadata_token"`
	Seed   types.String `tfsdk:"seed_url"`
	Serial types.String `tfsdk:"smbios_serial"`
}

func (*instanceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_instance"
}

func (s *instanceState) path() string { return "instances/" + s.ID }
func (s *instanceState) refresh(c *client.Client, result client.Instance) error {
	if result.ID != s.ID {
		return errors.New("instance response contains an unexpected UUID")
	}
	s.Instance = result
	seed := c.SeedURL(s.ID, s.Token)
	s.Seed = types.StringValue(seed)
	s.Serial = types.StringValue("ds=nocloud;s=" + seed)
	return nil
}

func (r *instanceResource) put(ctx context.Context, s *instanceState) error {
	var result client.Instance
	err := r.api.Do(ctx, "PUT", s.path(), client.PutInstance{InstanceFields: s.InstanceFields, MetadataToken: s.Token}, &result)
	if err != nil {
		return err
	}
	return s.refresh(r.api, result)
}

// Compare set-valued API fields without changing package or interface ordering.
func canonical(i client.Instance) client.Instance {
	i.SSHKeyIDs = slices.Sorted(slices.Values(i.SSHKeyIDs))
	i.NetworkInterfaces = slices.Clone(i.NetworkInterfaces)
	for n := range i.NetworkInterfaces {
		i.NetworkInterfaces[n].IPAddresses = slices.Sorted(slices.Values(i.NetworkInterfaces[n].IPAddresses))
	}
	return i
}

func (r *instanceResource) recover(ctx context.Context, s *instanceState, existing client.Instance) error {
	if !reflect.DeepEqual(canonical(existing), canonical(s.Instance)) {
		return errors.New("UUID already exists with different metadata; check its ownership")
	}
	if err := r.api.VerifySeed(ctx, s.ID, s.Token); err != nil {
		return errors.New("could not authenticate the existing seed; check UUID ownership and seed connectivity")
	}
	return s.refresh(r.api, existing)
}

func (r *instanceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var s instanceState
	resp.Diagnostics.Append(req.Plan.Get(ctx, &s)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var current client.Instance
	err := r.api.Do(ctx, "GET", s.path(), nil, &current)
	switch {
	case err == nil:
		err = r.recover(ctx, &s, current)
	case client.Missing(err):
		err = r.put(ctx, &s)
		if client.Uncertain(err) && ctx.Err() == nil {
			var found client.Instance
			if readErr := r.api.Do(ctx, "GET", s.path(), nil, &found); readErr == nil {
				err = r.recover(ctx, &s, found)
			}
		}
	}
	if !report(&resp.Diagnostics, err) {
		resp.Diagnostics.Append(resp.State.Set(ctx, &s)...)
	}
}

func (r *instanceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var s instanceState
	resp.Diagnostics.Append(req.State.Get(ctx, &s)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result client.Instance
	err := r.api.Do(ctx, "GET", s.path(), nil, &result)
	if client.Missing(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if report(&resp.Diagnostics, err) || report(&resp.Diagnostics, s.refresh(r.api, result)) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &s)...)
}

func (r *instanceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var s instanceState
	resp.Diagnostics.Append(req.Plan.Get(ctx, &s)...)
	if resp.Diagnostics.HasError() || report(&resp.Diagnostics, r.put(ctx, &s)) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &s)...)
}

func (r *instanceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var s instanceState
	resp.Diagnostics.Append(req.State.Get(ctx, &s)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.api.Do(ctx, "DELETE", s.path(), nil, nil)
	if !client.Missing(err) {
		report(&resp.Diagnostics, err)
	}
}
