package provider

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/takkiiiiiiiii/homelab-terraform-provider-metadata/internal/client"
	"golang.org/x/crypto/ssh"
)

// The caller supplies the disposable API seeded by the CI workflow.
func TestAccMetadata(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("requires Terraform and a dedicated test API")
	}
	endpoint := os.Getenv("METADATA_TEST_ENDPOINT")
	apiToken := os.Getenv("METADATA_TEST_TOKEN")
	if endpoint == "" || apiToken == "" {
		t.Fatal("set METADATA_TEST_ENDPOINT and METADATA_TEST_TOKEN for the disposable API")
	}
	c, err := client.New(endpoint, endpoint, apiToken, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	upstream, err := url.Parse(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(upstream)
	// Simulate a dropped connection after each of the initial PUTs commits.
	var lostReplies atomic.Int32
	proxy.ModifyResponse = func(response *http.Response) error {
		if response.Request.Method == "PUT" && lostReplies.Add(1) <= 3 {
			response.Body.Close()
			panic(http.ErrAbortHandler)
		}
		return nil
	}
	var offline atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if offline.Load() {
			w.WriteHeader(503)
			return
		}
		proxy.ServeHTTP(w, r)
	}))
	defer server.Close()
	t.Setenv("METADATA_API_ENDPOINT", server.URL)
	t.Setenv("METADATA_SEED_ENDPOINT", endpoint)
	t.Setenv("METADATA_API_TOKEN", apiToken)
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pk, err := ssh.NewPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	var entropy [32]byte
	rand.Read(entropy[:])
	token := hex.EncodeToString(entropy[:])
	var uuid [16]byte
	rand.Read(uuid[:])
	uuid[6] = uuid[6]&0x0f | 0x40
	uuid[8] = uuid[8]&0x3f | 0x80
	id := fmt.Sprintf("%x-%x-%x-%x-%x", uuid[:4], uuid[4:6], uuid[6:8], uuid[8:10], uuid[10:])
	cfg := fmt.Sprintf(`
 provider "metadata" {}
 data "metadata_network" "lan" { name = "home-lan" }
 data "metadata_hypervisor" "host" { id = "1" }
 resource "metadata_ssh_key" "test" {
   name = "provider-%x"
   public_key = %q
 }
 data "metadata_ssh_key" "test" { id = metadata_ssh_key.test.id }
 data "metadata_ip_addresses" "lan" { network_id = data.metadata_network.lan.id }
 resource "metadata_instance" "vm" {
   id = %q
   metadata_token = %q
   hostname = "test-vm"
   role = "test"
   environment = "ci"
   hypervisor_id = data.metadata_hypervisor.host.id
   ssh_key_ids = [data.metadata_ssh_key.test.id]
   network_interfaces = [{name="nic0", network_id=data.metadata_network.lan.id, mac_address="52:54:00:ab:cd:01", ip_addresses=["192.168.100.35","192.168.100.36"]}]
   cloud_config = {username="operator"}
 }
 `, entropy[:4], strings.TrimSpace(string(ssh.MarshalAuthorizedKey(pk))), id, token)
	ctx := context.Background()
	path := "instances/" + id
	updated := strings.Replace(cfg, `role = "test"`, `role = "changed"`, 1)
	const vm = "metadata_instance.vm"
	check := resource.ComposeAggregateTestCheckFunc(resource.TestCheckResourceAttr(vm, "cloud_config.timezone", "Asia/Tokyo"), resource.TestCheckResourceAttr(vm, "cloud_config.packages.#", "0"), resource.TestCheckResourceAttr(vm, "seed_url", c.SeedURL(id, token)), resource.TestCheckResourceAttr("data.metadata_hypervisor.host", "name", "vm-host"), resource.TestCheckResourceAttr("data.metadata_network.lan", "gateway", "192.168.100.1"), resource.TestCheckResourceAttrSet("data.metadata_ip_addresses.lan", "addresses.0.id"))
	resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){"metadata": providerserver.NewProtocol6WithError(New())}, Steps: []resource.TestStep{
		{Config: strings.Replace(cfg, "52:54:00:ab:cd:01", "not-a-mac", 1), PlanOnly: true, ExpectError: regexp.MustCompile("colon-separated")},
		{Config: strings.Replace(cfg, "192.168.100.35", "::1", 1), PlanOnly: true, ExpectError: regexp.MustCompile("IPv4")},
		{Config: strings.Replace(cfg, id, "bad-uuid", 1), PlanOnly: true, ExpectError: regexp.MustCompile("UUID")},
		{Config: cfg, Check: check}, {Config: cfg, PlanOnly: true},
		{Config: strings.Replace(cfg, "192.168.100.35", "192.168.100.10", 1), ExpectError: regexp.MustCompile("409")},
		{Config: cfg, PlanOnly: true},
		{Config: updated, Check: resource.TestCheckResourceAttr(vm, "role", "changed")},
		{PreConfig: func() { offline.Store(true) }, Config: updated, PlanOnly: true, ExpectError: regexp.MustCompile("503")},
		{PreConfig: func() { offline.Store(false) }, Config: updated, PlanOnly: true},
		{PreConfig: func() {
			var vm client.Instance
			if err := c.Do(ctx, "GET", path, nil, &vm); err != nil {
				t.Fatal(err)
			}
			vm.Role = "drift"
			if err := c.Do(ctx, "PUT", path, client.PutInstance{InstanceFields: vm.InstanceFields, MetadataToken: token}, &vm); err != nil {
				t.Fatal(err)
			}
		}, Config: updated, PlanOnly: true, ExpectNonEmptyPlan: true},
		{Config: updated, Check: resource.TestCheckResourceAttr(vm, "role", "changed")},
		{PreConfig: func() {
			if err := c.Do(ctx, "DELETE", path, nil, nil); err != nil {
				t.Fatal(err)
			}
		}, Config: updated, Check: check},
		{ResourceName: "metadata_ssh_key.test", ImportState: true, ImportStateVerify: true},
	}, CheckDestroy: func(s *terraform.State) error {
		var vm client.Instance
		if err := c.Do(ctx, "GET", path, nil, &vm); !client.Missing(err) {
			return fmt.Errorf("instance deletion unconfirmed: %v", err)
		}
		return nil
	}})
}
