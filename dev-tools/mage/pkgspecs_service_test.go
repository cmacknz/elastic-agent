// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

package mage

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/elastic/elastic-agent/dev-tools/packaging"
)

const collectorFile = "data/{{.BeatName}}-{{ core_commit_short }}/components/elastic-otel-collector{{.BinaryExt}}"

// TestServiceDockerVariantSpec checks the service Docker variant, the
// elastic-agent-service image that runs managed integrations: it has only the
// components managed integrations use and the managed integrations collector
// distribution, while the cloud variant it is based on keeps its own.
func TestServiceDockerVariantSpec(t *testing.T) {
	pkgs, err := LoadSpecs("../packaging/packages.yml")
	require.NoError(t, err)

	var service, cloud []OSPackageArgs
	for _, pkg := range pkgs["elastic_agent_packaging"] {
		switch pkg.Spec.DockerVariant {
		case Service:
			service = append(service, pkg)
		case Cloud:
			cloud = append(cloud, pkg)
		}
	}
	require.Len(t, service, 2, "expected a service image for linux/amd64 and linux/arm64")
	require.NotEmpty(t, cloud)

	for _, pkg := range service {
		assert.ElementsMatch(t, []string{"cloudbeat", "connectors"}, binaryNames(pkg.Spec.Components), "service components for %s", pkg.Arch)
		require.Contains(t, pkg.Spec.Files, collectorFile)
		assert.Contains(t, pkg.Spec.Files[collectorFile].Source, "/components/distributions/managed_integrations/elastic-otel-collector", "service collector for %s", pkg.Arch)
	}
	for _, pkg := range cloud {
		assert.Contains(t, binaryNames(pkg.Spec.Components), "apm-server", "cloud components for %s", pkg.Arch)
		require.Contains(t, pkg.Spec.Files, collectorFile)
		assert.NotContains(t, pkg.Spec.Files[collectorFile].Source, "distributions", "cloud collector for %s", pkg.Arch)
	}

	// The service images take the managed integrations collector from the linux core packages.
	var linuxCore int
	for _, pkg := range pkgs["elastic_agent_core"] {
		if pkg.OS != "linux" || pkg.Spec.FIPS {
			continue
		}
		linuxCore++
		assert.Contains(t, pkg.Spec.Files, "components/distributions/managed_integrations/elastic-otel-collector{{.BinaryExt}}")
	}
	assert.Equal(t, 1, linuxCore)
}

func binaryNames(components []packaging.BinarySpec) []string {
	names := make([]string, 0, len(components))
	for _, c := range components {
		names = append(names, c.BinaryName)
	}
	return names
}
