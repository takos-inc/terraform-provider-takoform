package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/takos-inc/terraform-provider-takoform/internal/provider"
)

// version is overridden at release time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	var (
		debug       bool
		showVersion bool
	)

	flag.BoolVar(&debug, "debug", false, "run the provider with support for debuggers like delve")
	flag.BoolVar(&showVersion, "version", false, "print provider version and exit")
	flag.Parse()

	if showVersion {
		fmt.Fprintf(os.Stdout, "terraform-provider-takoform %s\n", version)
		return
	}

	opts := providerserver.ServeOpts{
		Address: "registry.terraform.io/takos-inc/takoform",
		Debug:   debug,
	}

	if err := providerserver.Serve(context.Background(), provider.New(version), opts); err != nil {
		log.Fatal(err.Error())
	}
}
