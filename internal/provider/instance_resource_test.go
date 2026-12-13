package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/takkiiiiiiiii/homelab-terraform-provider-metadata/internal/client"
)

func TestCreateRecovery(t *testing.T) {
	for _, tc := range []struct {
		name, remoteRole string
		seedStatus       int
		ok               bool
	}{{"same", "dns", 200, true}, {"wrong token", "dns", 404, false}, {"different metadata", "db", 200, false}} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.remoteRole != "dns" || r.Method != "GET" || r.URL.Path != "/nocloud/uuid/token/meta-data" || r.Header.Get("Authorization") != "" {
					t.Error("unexpected seed request")
				}
				w.WriteHeader(tc.seedStatus)
			}))
			defer srv.Close()
			c, e := client.New(srv.URL, srv.URL, "test", time.Second)
			if e != nil {
				t.Fatal(e)
			}
			r := instanceResource{resourceClient{c}}
			s := instanceState{Instance: client.Instance{ID: "uuid", InstanceFields: client.InstanceFields{Role: "dns", SSHKeyIDs: []client.ID{"2", "1"}}}, Token: "token"}
			other := s.Instance
			other.Role = tc.remoteRole
			other.SSHKeyIDs = []client.ID{"1", "2"}
			err := r.recover(context.Background(), &s, other)
			if (err == nil) != tc.ok {
				t.Fatal(err)
			}
			if tc.ok && (s.Token != "token" || s.Serial.ValueString() != "ds=nocloud;s="+s.Seed.ValueString()) {
				t.Fatal("token or serial lost")
			}
		})
	}
}

func TestConfigPrecedence(t *testing.T) {
	t.Setenv("METADATA_API_ENDPOINT", "http://environment")
	if configured(types.StringNull(), "METADATA_API_ENDPOINT") != "http://environment" || configured(types.StringValue("http://explicit"), "METADATA_API_ENDPOINT") != "http://explicit" {
		t.Fatal("configuration precedence")
	}
}
