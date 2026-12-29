// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

package otelcol

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/collector/confmap"

	"github.com/elastic/elastic-agent/internal/edot/otelcol/components"
)

// TestDistributionConfigProviders checks the config provider schemes of the
// distribution compiled into the test binary, to run and to validate.
func TestDistributionConfigProviders(t *testing.T) {
	all := []string{"env", "file", "http", "https", "stdingob", "yaml"}
	want := map[string]struct{ run, validate []string }{
		components.DistributionDefault: {run: all, validate: all},
		components.DistributionEDR:     {run: all, validate: all},
		components.DistributionManagedIntegrations: {
			run:      []string{"env", "stdingob", "yaml"},
			validate: []string{"env", "file", "stdingob", "yaml"},
		},
	}

	expected, ok := want[components.Distribution]
	require.True(t, ok, "no expected config providers for the %s distribution", components.Distribution)
	require.Equal(t, expected.run, providerSchemes(NewSettings("test", nil).ConfigProviderSettings.ResolverSettings.ProviderFactories), "run")
	require.Equal(t, expected.validate, providerSchemes(NewSettings("test", nil, forValidation()).ConfigProviderSettings.ResolverSettings.ProviderFactories), "validate")
}

func providerSchemes(factories []confmap.ProviderFactory) []string {
	var schemes []string
	for _, f := range factories {
		schemes = append(schemes, f.Create(confmap.ProviderSettings{}).Scheme())
	}
	slices.Sort(schemes)
	return schemes
}
