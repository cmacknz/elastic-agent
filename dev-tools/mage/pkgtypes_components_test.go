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

func TestComponentFilesNotInSpec(t *testing.T) {
	all, err := packaging.Components()
	require.NoError(t, err)
	var cloudbeat packaging.BinarySpec
	for _, c := range all {
		if c.BinaryName == "cloudbeat" {
			cloudbeat = c
		}
	}

	excluded, err := componentFilesNotInSpec([]packaging.BinarySpec{cloudbeat}, "../../specs")
	require.NoError(t, err)

	// Components that are not listed, with the component_files of their specs.
	assert.Subset(t, excluded, []string{
		"apm-server", "apm-server.spec.yml", "java-attarcher.jar",
		"endpoint-security", "endpoint-security.spec.yml", "endpoint-security-resources.zip",
		"fleet-server", "fleet-server.spec.yml",
		"pf-host-agent", "pf-elastic-collector", "pf-elastic-symbolizer",
		"cloud-defend", "connectors",
		"LICENSE.apm-server.txt", "NOTICE.apm-server.txt", "NOTICE.pf-host-agent.txt",
	})
	// The listed component and the agent itself.
	assert.NotContains(t, excluded, "cloudbeat")
	assert.NotContains(t, excluded, "cloudbeat.spec.yml")
	assert.NotContains(t, excluded, "bundle.tar.gz")
	assert.NotContains(t, excluded, "NOTICE.cloudbeat.txt")
	assert.NotContains(t, excluded, "elastic-agent")
}

func TestExcludedComponentFilesFn(t *testing.T) {
	cfg := &Settings{ElasticBeatsDir: "../.."}
	newBuilder := func(components []packaging.BinarySpec) *dockerBuilder {
		return &dockerBuilder{PackageSpec: PackageSpec{Components: components, cfg: cfg}}
	}

	// No components key: everything in the drop path goes into the image.
	skip, err := newBuilder(nil).excludedComponentFilesFn()
	require.NoError(t, err)
	assert.Nil(t, skip)

	// components: [] keeps every component's files out, the agent's stay.
	skip, err = newBuilder([]packaging.BinarySpec{}).excludedComponentFilesFn()
	require.NoError(t, err)
	require.NotNil(t, skip)
	for _, f := range []string{"cloudbeat", "connectors.spec.yml", "fleet-server", "NOTICE.apm-server.txt", "endpoint-security-resources.zip"} {
		assert.True(t, skip("data/elastic-agent-abc/components/"+f), f)
	}
	for _, f := range []string{"elastic-otel-collector", "elastic-otel-collector.spec.yml", "module"} {
		assert.False(t, skip("data/elastic-agent-abc/components/"+f), f)
	}
}
