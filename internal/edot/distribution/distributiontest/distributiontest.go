// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

// Package distributiontest checks what a collector distribution contains. The
// test of every package under internal/edot/distributions calls Check.
package distributiontest

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/confmap"
	"gopkg.in/yaml.v3"

	"github.com/elastic/elastic-agent/internal/edot/distribution"
	"github.com/elastic/elastic-agent/internal/edot/otelcol"
)

var update = flag.Bool("update", false, "rewrite the distribution's component list in testdata with the components it registers")

// Want is what a distribution must contain.
type Want struct {
	// ComponentList names the file in the package's testdata directory that
	// lists the component types of the distribution, as Name returns it.
	ComponentList string
	// Run and Validate are the sorted config provider schemes of the running
	// collector and of the validate command.
	Run, Validate []string
}

// Name returns the name of a distribution's component list: the distribution
// name, with -fips in FIPS builds and -<GOOS> when the distribution
// registers OS specific components.
func Name(distributionName string, osSpecific bool) string {
	name := distributionName
	if FIPS {
		name += "-fips"
	}
	if osSpecific {
		name += "-" + runtime.GOOS
	}
	return name + ".yml"
}

// Check checks that d registers exactly the components in its component
// list, that the components command lists all of them, and that it has the
// wanted config providers. After an intended change to the components,
// regenerate the list with
//
//	go test ./distributions/<name>/ -update
//
// and again with the requirefips tag (and GOFIPS140) for the FIPS list, and
// on each OS whose list differs.
func Check(t *testing.T, d distribution.Distribution, want Want) {
	t.Helper()
	t.Run("components", func(t *testing.T) { checkComponents(t, d, want.ComponentList) })
	t.Run("components command", func(t *testing.T) { checkComponentsCommand(t, d) })
	t.Run("config providers", func(t *testing.T) {
		require.Equal(t, want.Run, providerSchemes(d.ConfigProviders(false)), "run")
		require.Equal(t, want.Validate, providerSchemes(d.ConfigProviders(true)), "validate")
	})
}

// componentList is the component set of a distribution, by kind.
type componentList struct {
	Receivers  []string `yaml:"receivers"`
	Processors []string `yaml:"processors"`
	Exporters  []string `yaml:"exporters"`
	Connectors []string `yaml:"connectors"`
	Extensions []string `yaml:"extensions"`
}

func checkComponents(t *testing.T, d distribution.Distribution, file string) {
	factories, err := d.Components()
	require.NoError(t, err)
	got := componentList{
		Receivers:  sortedKeys(factories.Receivers),
		Processors: sortedKeys(factories.Processors),
		Exporters:  sortedKeys(factories.Exporters),
		Connectors: sortedKeys(factories.Connectors),
		Extensions: sortedKeys(factories.Extensions),
	}

	path := filepath.Join("testdata", file)
	if *update {
		data, err := yaml.Marshal(got)
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(path, data, 0o644))
		return
	}
	data, err := os.ReadFile(path)
	require.NoError(t, err, "no component list for this build of the %s distribution, create it with -update", d.Name)
	var want componentList
	require.NoError(t, yaml.Unmarshal(data, &want))
	require.Equal(t, want, got, "the %s distribution registers different components than %s; if intended, rerun with -update", d.Name, path)
}

type componentsOutput struct {
	Receivers  []componentName `yaml:"receivers"`
	Processors []componentName `yaml:"processors"`
	Exporters  []componentName `yaml:"exporters"`
	Connectors []componentName `yaml:"connectors"`
	Extensions []componentName `yaml:"extensions"`
}

type componentName struct {
	Name string `yaml:"name"`
}

// checkComponentsCommand checks that the components command, which
// integration tests and users read, lists every component d registers.
func checkComponentsCommand(t *testing.T, d distribution.Distribution) {
	cmd := &cobra.Command{}
	b := bytes.NewBufferString("")
	cmd.SetOut(b)
	require.NoError(t, otelcol.Components(cmd, d.Components))

	var out componentsOutput
	require.NoError(t, yaml.Unmarshal(b.Bytes(), &out))
	factories, err := d.Components()
	require.NoError(t, err)
	require.Equal(t, factoryTypes(factories.Receivers), names(out.Receivers), "receivers")
	require.Equal(t, factoryTypes(factories.Processors), names(out.Processors), "processors")
	require.Equal(t, factoryTypes(factories.Exporters), names(out.Exporters), "exporters")
	require.Equal(t, factoryTypes(factories.Connectors), names(out.Connectors), "connectors")
	require.Equal(t, factoryTypes(factories.Extensions), names(out.Extensions), "extensions")
}

func providerSchemes(factories []confmap.ProviderFactory) []string {
	schemes := make([]string, 0, len(factories))
	for _, f := range factories {
		schemes = append(schemes, f.Create(confmap.ProviderSettings{}).Scheme())
	}
	slices.Sort(schemes)
	return schemes
}

// sortedKeys returns the types the factories are registered under, aliases
// included.
func sortedKeys[F any](factories map[component.Type]F) []string {
	out := make([]string, 0, len(factories))
	for typ := range factories {
		out = append(out, typ.String())
	}
	slices.Sort(out)
	return out
}

// factoryTypes returns the type each factory reports. A factory registered
// under an alias as well is listed once per registration, as the components
// command lists it.
func factoryTypes[F interface{ Type() component.Type }](factories map[component.Type]F) []string {
	out := make([]string, 0, len(factories))
	for _, f := range factories {
		out = append(out, f.Type().String())
	}
	slices.Sort(out)
	return out
}

func names(list []componentName) []string {
	out := make([]string, 0, len(list))
	for _, c := range list {
		out = append(out, c.Name)
	}
	slices.Sort(out)
	return out
}
