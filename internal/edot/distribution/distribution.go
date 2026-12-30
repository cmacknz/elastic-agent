// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

// Package distribution defines what a build of the elastic-otel-collector
// binary contains.
//
// A distribution is a package that returns a Distribution, with a main
// package of its own. A binary contains only what its distribution's package
// imports, so distributions sit side by side in one module, every go build,
// go vet, go test and lint run over the module covers all of them, and no
// build tag selects one. The only build tags a distribution uses are the
// ones every Go program may need: requirefips, to keep components that are
// not FIPS capable out of FIPS builds, and GOOS file suffixes for platform
// specific components.
//
// The EDR distribution is a package under internal/edot/distributions, with
// its main package in its elastic-otel-collector directory. The default
// distribution is still defined in internal/edot/otelcol/components, and its
// main package is internal/edot.
//
// The mage table in dev-tools/mage/edot.go lists the distributions, the
// package each is built from, and the build tags beats needs for it.
package distribution

import (
	"github.com/spf13/cobra"
	"go.opentelemetry.io/collector/confmap"
	"go.opentelemetry.io/collector/confmap/provider/envprovider"
	"go.opentelemetry.io/collector/confmap/provider/fileprovider"
	"go.opentelemetry.io/collector/confmap/provider/httpprovider"
	"go.opentelemetry.io/collector/confmap/provider/httpsprovider"
	"go.opentelemetry.io/collector/confmap/provider/yamlprovider"
	"go.opentelemetry.io/collector/otelcol"

	"github.com/elastic/elastic-agent/internal/edot/otelcol/agentprovider"
)

// Distribution is one build of the elastic-otel-collector binary.
type Distribution struct {
	// Name is the distribution name, as the mage table and the testdata of
	// the distribution's package know it.
	Name string
	// Components returns the factories of the components the collector can
	// run. A configuration that uses any other component type is rejected.
	Components func() (otelcol.Factories, error)
	// ConfigProviders returns the providers that resolve the collector
	// configuration.
	ConfigProviders func() []confmap.ProviderFactory
	// BeatCommands returns the hidden beat subcommands of the binary, through
	// which the agent runs beats inputs in the process runtime. Nil adds none.
	BeatCommands func() []*cobra.Command
}

// StandardConfigProviders returns every config provider a collector
// configuration can use: file, env, yaml, http, https and the agent's
// elasticagent provider.
func StandardConfigProviders() []confmap.ProviderFactory {
	return []confmap.ProviderFactory{
		fileprovider.NewFactory(),
		envprovider.NewFactory(),
		yamlprovider.NewFactory(),
		httpprovider.NewFactory(),
		httpsprovider.NewFactory(),
		agentprovider.NewFactory(),
	}
}
