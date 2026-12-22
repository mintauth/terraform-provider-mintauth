package main

import (
	"context"
	"flag"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/mintauth/terraform-provider-mintauth/internal/provider"
)

// version is set at build time by GoReleaser or the release pipeline.
var version = "dev"

func main() {
	var debug bool
	flag.BoolVar(&debug, "debug", false, "set to true to run the provider with support for debuggers like delve")
	flag.Parse()

	err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address: "registry.terraform.io/mintauth/mintauth",
		Debug:   debug,
	})
	if err != nil {
		log.Fatal(err.Error())
	}
}
