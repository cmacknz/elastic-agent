// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

package components

import (
	"flag"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/collector/component"
	"gopkg.in/yaml.v3"
)

var update = flag.Bool("update", false, "rewrite testdata/<distribution>.yml with the components this build registers")

// distributionComponents is the component set of a distribution, by kind.
type distributionComponents struct {
	Receivers  []string `yaml:"receivers"`
	Processors []string `yaml:"processors"`
	Exporters  []string `yaml:"exporters"`
	Connectors []string `yaml:"connectors"`
	Extensions []string `yaml:"extensions"`
}

// TestDistributionComponents checks that the distribution compiled into the
// test binary registers exactly the components in its testdata file. Run it
// once per distribution, with that distribution's build tag; mage
// test:unitEdot does. After an intended change, regenerate the file with
//
//	go test -tags <tags> ./otelcol/components/ -run TestDistributionComponents -update
func TestDistributionComponents(t *testing.T) {
	factories, err := Default()()
	require.NoError(t, err)

	got := distributionComponents{
		Receivers:  sortedTypes(factories.Receivers),
		Processors: sortedTypes(factories.Processors),
		Exporters:  sortedTypes(factories.Exporters),
		Connectors: sortedTypes(factories.Connectors),
		Extensions: sortedTypes(factories.Extensions),
	}

	path := filepath.Join("testdata", testdataName())
	if *update {
		data, err := yaml.Marshal(got)
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(path, data, 0o644))
		return
	}

	data, err := os.ReadFile(path)
	require.NoError(t, err, "no component list for this distribution, create it with -update")
	var want distributionComponents
	require.NoError(t, yaml.Unmarshal(data, &want))
	require.Equal(t, want, got, "the %s distribution registers different components than %s; if intended, rerun with -update", Distribution, path)
}

// testdataName names the component list of the distribution compiled into
// the test binary. The default distribution's components also depend on FIPS
// and on the OS, so the name includes them where they matter.
func testdataName() string {
	name := Distribution
	if fipsBuild {
		name += "-fips"
	}
	if Distribution == DistributionDefault && runtime.GOOS == "linux" {
		// The profiling receiver is only registered on Linux.
		name += "-linux"
	}
	return name + ".yml"
}

func sortedTypes[F interface{ Type() component.Type }](factories map[component.Type]F) []string {
	types := make([]string, 0, len(factories))
	for typ := range factories {
		types = append(types, typ.String())
	}
	slices.Sort(types)
	return types
}
