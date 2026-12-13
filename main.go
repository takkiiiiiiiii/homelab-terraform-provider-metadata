package main

import (
	"context"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/takkiiiiiiiii/homelab-terraform-provider-metadata/internal/provider"
)

func main() {
	if err := providerserver.Serve(context.Background(), provider.New, providerserver.ServeOpts{Address: provider.Address, ProtocolVersion: 6}); err != nil {
		log.Fatal(err)
	}
}
