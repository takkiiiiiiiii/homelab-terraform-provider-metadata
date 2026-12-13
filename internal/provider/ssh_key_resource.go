package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/takkiiiiiiiii/homelab-terraform-provider-metadata/internal/client"
)

type sshKeyResource struct{ resourceClient }

func (*sshKeyResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ssh_key"
}

func (*sshKeyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{
		"id":         schema.StringAttribute{Computed: true},
		"name":       replacement(stringvalidator.LengthBetween(1, 100)),
		"public_key": replacement(keyCheck),
	}}
}

func (r *sshKeyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var input client.KeyInput
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("name"), &input.Name)...)
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("public_key"), &input.PublicKey)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var key client.SSHKey
	err := r.api.Do(ctx, "POST", "ssh-keys", input, &key)
	if client.Uncertain(err) {
		found, lookupErr := client.Lookup(ctx, r.api, "ssh-keys", "", input.Name, keyName)
		if lookupErr == nil && found.PublicKey == input.PublicKey {
			resp.Diagnostics.AddError("SSH key creation outcome uncertain", fmt.Sprintf("A matching key exists with ID %s. Verify ownership and import this ID before retrying.", found.ID))
			return
		}
	}
	if report(&resp.Diagnostics, err) {
		return
	}
	if _, err := client.ParseID(string(key.ID)); report(&resp.Diagnostics, err) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &key)...)
}

func keyName(key client.SSHKey) string { return key.Name }
func (r *sshKeyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var id client.ID
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("id"), &id)...)
	if resp.Diagnostics.HasError() {
		return
	}
	key, err := client.Lookup(ctx, r.api, "ssh-keys", id, "", keyName)
	if client.Missing(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if !report(&resp.Diagnostics, err) {
		resp.Diagnostics.Append(resp.State.Set(ctx, &key)...)
	}
}

func (*sshKeyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("SSH key replacement required", "Replace the key to change its name or public key.")
}

func (r *sshKeyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var id client.ID
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("id"), &id)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.api.Do(ctx, "DELETE", "ssh-keys/"+string(id), nil, nil)
	if !client.Missing(err) {
		report(&resp.Diagnostics, err)
	}
}

func (*sshKeyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if _, err := client.ParseID(req.ID); report(&resp.Diagnostics, err) {
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
