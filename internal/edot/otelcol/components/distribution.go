// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

// Package components hosts the EDOT collector component registries. It is
// intentionally split out of the otelcol package so that callers (such as the
// manager unit-test binary) can wire up a smaller component set without
// dragging the full set of receivers, processors, exporters, and extensions
// into their build.
//
// # Distributions
//
// The elastic-otel-collector binary is built as one of several distributions.
// A build tag selects the distribution, and each distribution is defined in
// files named after it:
//
//	default.go, default_*.go          no tag: the full component set
//	edr.go, edr_*.go                  edr: the elastic-agent-edr flavor
//	managed_integrations.go           managed_integrations: the elastic-agent-service image
//
// Every distribution defines the Distribution constant and the Default
// function. Selecting two distribution tags therefore fails to compile, and the
// default distribution files are the only ones that need to name the other
// tags in their build constraints. Inside a distribution, files may be split
// further by requirefips or GOOS; those helpers belong to that distribution
// only and are not shared with the others.
//
// The exact component set of each distribution is recorded in
// testdata/<distribution>[-fips].yml and checked by TestDistributionComponents.
// Changing a distribution means updating that file, which keeps additions to
// the smaller distributions visible in review.
package components

// The names of the collector distributions. Each is also the build tag that
// selects it, except DistributionDefault, which is built without a tag.
const (
	DistributionDefault             = "default"
	DistributionEDR                 = "edr"
	DistributionManagedIntegrations = "managed_integrations"
)
