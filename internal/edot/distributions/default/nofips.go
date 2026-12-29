// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

//go:build !requirefips

package defaultdist

import (
	"github.com/spf13/cobra"
	"go.opentelemetry.io/collector/receiver"

	prometheusreceiver "github.com/open-telemetry/opentelemetry-collector-contrib/receiver/prometheusreceiver"

	prometheusscrapereceiver "github.com/elastic/opentelemetry-collector-components/receiver/prometheusscrapereceiver"

	osquerybeat "github.com/elastic/beats/v7/x-pack/osquerybeat/cmd"
	osqreceiver "github.com/elastic/beats/v7/x-pack/osquerybeat/osqreceiver"
	packetbeat "github.com/elastic/beats/v7/x-pack/packetbeat/cmd"
	pbreceiver "github.com/elastic/beats/v7/x-pack/packetbeat/pbreceiver"

	"github.com/elastic/elastic-agent/internal/edot/beats"
	"github.com/elastic/elastic-agent/internal/pkg/agent/application/paths"
)

// nonFIPSReceivers returns the receivers that are not FIPS capable, which
// only non-FIPS builds include.
func nonFIPSReceivers() []receiver.Factory {
	return []receiver.Factory{
		prometheusreceiver.NewFactory(),
		prometheusscrapereceiver.NewFactory(),
		osqreceiver.NewFactoryWithSettings(osqreceiver.Settings{Home: paths.Components(), Data: paths.Data()}),
		pbreceiver.NewFactoryWithSettings(pbreceiver.Settings{Home: paths.Components(), Data: paths.Data()}),
	}
}

// nonFIPSBeatCommands returns the subcommands of the beats that are not FIPS
// capable, which only non-FIPS builds include.
func nonFIPSBeatCommands() []*cobra.Command {
	return []*cobra.Command{
		beats.Command(osquerybeat.RootCmd),
		beats.Command(packetbeat.RootCmd),
	}
}
