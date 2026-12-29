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
// Each distribution is a package of internal/edot/distributions, named after
// the distribution, with the main package of its binary in the package's
// elastic-otel-collector directory. The binary contains what that package
// imports; no build tag selects the distribution. See the package
// documentation of internal/edot/distribution.
//
// Everything that builds the collector per distribution reads
// EdotDistributions. Adding a distribution means adding its package and a
// row here.
type EdotDistribution struct {
	// Name is the distribution name, which is also the name of its package
	// directory under internal/edot/distributions.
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
	// BeatsTags are build tags that beats needs for the distribution. They
	// change which inputs beats registers, not which collector components the
	// distribution has.
	BeatsTags []string
}

// The names of the collector distributions, matching the Name constants of
// their packages.
const (
	EdotDistributionDefault             = "default"
	EdotDistributionEDR                 = "edr"
	EdotDistributionManagedIntegrations = "managed_integrations"
)

// EdotDistributions are the collector distributions built from this
// repository.
var EdotDistributions = []EdotDistribution{
	{Name: EdotDistributionDefault, FIPS: true, Packetbeat: true},
	// beats trims the filebeat and metricbeat inputs of EDR builds with the edr tag.
	{Name: EdotDistributionEDR, FIPS: true, BeatsTags: []string{"edr"}},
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
	return append([]string{"agentbeat", "grpcnotrace"}, d.BeatsTags...)
}

// Package returns the main package of the distribution's binary, relative to
// the internal/edot module.
func (d EdotDistribution) Package() string {
	return "./distributions/" + d.Name + "/elastic-otel-collector"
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
