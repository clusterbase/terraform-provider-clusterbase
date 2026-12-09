package main

import (
	"context"
	"log"

	"github.com/clusterbase/terraform-provider-clusterbase/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

func main() {
	err := providerserver.Serve(context.Background(), provider.New, providerserver.ServeOpts{Address: "registry.terraform.io/clusterbase/clusterbase"})
	if err != nil {
		log.Fatal(err)
	}
}
