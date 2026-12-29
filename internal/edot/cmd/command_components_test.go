// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

package cmd

import (
	"bytes"
	"slices"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/collector/component"
	"gopkg.in/yaml.v3"

	"github.com/elastic/elastic-agent/internal/edot/otelcol"
	"github.com/elastic/elastic-agent/internal/edot/otelcol/components"
)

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

// TestComponentsCommand checks that the components command lists every
// component the distribution registers. The component set of each
// distribution is checked by TestDistributionComponents in the components
// package.
func TestComponentsCommand(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetArgs([]string{"components"})
	b := bytes.NewBufferString("")
	cmd.SetOut(b)
	require.NoError(t, otelcol.Components(cmd, components.Default()))

	var out componentsOutput
	require.NoError(t, yaml.Unmarshal(b.Bytes(), &out))

	factories, err := components.Default()()
	require.NoError(t, err)
	require.Equal(t, typeNames(factories.Receivers), names(out.Receivers), "receivers")
	require.Equal(t, typeNames(factories.Processors), names(out.Processors), "processors")
	require.Equal(t, typeNames(factories.Exporters), names(out.Exporters), "exporters")
	require.Equal(t, typeNames(factories.Connectors), names(out.Connectors), "connectors")
	require.Equal(t, typeNames(factories.Extensions), names(out.Extensions), "extensions")
}

func names(list []componentName) []string {
	out := make([]string, 0, len(list))
	for _, c := range list {
		out = append(out, c.Name)
	}
	slices.Sort(out)
	return out
}

// typeNames returns the type each factory reports. A factory registered under
// an alias as well is listed once per registration, as the command lists it.
func typeNames[F interface{ Type() component.Type }](factories map[component.Type]F) []string {
	out := make([]string, 0, len(factories))
	for _, f := range factories {
		out = append(out, f.Type().String())
	}
	slices.Sort(out)
	return out
}
