// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

package mage

import (
	"fmt"
	"strings"
)

// EdotDistributionEnvVar names the collector distribution that the
// otel:golangCrossBuild target builds inside the golang-crossbuild container.
const EdotDistributionEnvVar = "EDOT_DISTRIBUTION"

// EdotDistribution describes one build of the elastic-otel-collector binary.
// The component registry of each distribution is defined in
// internal/edot/otelcol/components, selected by the distribution's build tag.
//
// Everything that builds or tests the collector per distribution reads
// EdotDistributions: the cross-build targets, test:unitEdot and the lint
// build tag sets. Adding a distribution means adding it here and adding its
// component registry and testdata file.
type EdotDistribution struct {
	// Name is the distribution name. It is also the build tag that selects the
	// distribution, except for the default distribution, which has no tag.
	Name string
	// Platforms is a platform filter expression (see BuildPlatformList.Filter)
	// for the platforms the distribution is built for. Empty builds for every
	// selected platform.
	Platforms string
	// FIPS reports whether the distribution is built when FIPS=true.
	FIPS bool
	// Packetbeat reports whether the distribution embeds packetbeat, which
	// needs the npcap installer and extra cgo flags.
	Packetbeat bool
}

// The names of the collector distributions, matching the Distribution
// constants in internal/edot/otelcol/components.
const (
	EdotDistributionDefault             = "default"
	EdotDistributionEDR                 = "edr"
	EdotDistributionManagedIntegrations = "managed_integrations"
)

// EdotDistributions are the collector distributions built from this
// repository.
var EdotDistributions = []EdotDistribution{
	{Name: EdotDistributionDefault, FIPS: true, Packetbeat: true},
	{Name: EdotDistributionEDR, FIPS: true},
	// Only for the elastic-agent-service and elastic-agent-service-fips Docker images.
	{Name: EdotDistributionManagedIntegrations, Platforms: "linux/amd64 linux/arm64", FIPS: true},
}

// EdotDistributionByName returns the distribution called name. An empty name
// is the default distribution.
func EdotDistributionByName(name string) (EdotDistribution, error) {
	if name == "" {
		name = EdotDistributionDefault
	}
	for _, d := range EdotDistributions {
		if d.Name == name {
			return d, nil
		}
	}
	names := make([]string, 0, len(EdotDistributions))
	for _, d := range EdotDistributions {
		names = append(names, d.Name)
	}
	return EdotDistribution{}, fmt.Errorf("unknown elastic-otel-collector distribution %q, known distributions are %s", name, strings.Join(names, ", "))
}

// IsDefault reports whether d is the default distribution.
func (d EdotDistribution) IsDefault() bool {
	return d.Name == EdotDistributionDefault
}

// Tags returns the build tags of the distribution, without the FIPS tags,
// which the build adds from the FIPS setting.
func (d EdotDistribution) Tags() []string {
	tags := []string{"agentbeat", "grpcnotrace"}
	if !d.IsDefault() {
		tags = append(tags, d.Name)
	}
	return tags
}

// BinaryName returns the name of the binary that cross-builds of the
// distribution write to build/golang-crossbuild, before the -<os>-<arch>
// suffix.
func (d EdotDistribution) BinaryName() string {
	if d.IsDefault() {
		return "elastic-otel-collector"
	}
	return "elastic-otel-collector-" + d.Name
}
