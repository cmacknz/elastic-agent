// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

//go:build managed_integrations

package otelcol

import (
	"go.opentelemetry.io/collector/confmap"
	"go.opentelemetry.io/collector/confmap/provider/envprovider"
	"go.opentelemetry.io/collector/confmap/provider/fileprovider"
	"go.opentelemetry.io/collector/confmap/provider/yamlprovider"

	"github.com/elastic/elastic-agent/internal/edot/otelcol/agentprovider"
)

// configProviderFactories returns the providers that resolve the collector
// configuration in the managed integrations build.
//
// The agent sends the configuration over stdin (stdingob) and overrides
// values with --set, which the collector turns into yaml URIs. There are no
// http or https providers, and the file provider is only used to validate, so
// a ${file:...}, ${http:...} or ${https:...} reference in the configuration
// the collector runs with fails to resolve and the collector does not start.
func configProviderFactories(validate bool) []confmap.ProviderFactory {
	factories := []confmap.ProviderFactory{
		envprovider.NewFactory(),
		yamlprovider.NewFactory(),
		agentprovider.NewFactory(),
	}
	if validate {
		factories = append(factories, fileprovider.NewFactory())
	}
	return factories
}
