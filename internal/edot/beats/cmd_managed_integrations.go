// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

//go:build managed_integrations

package beats

import (
	"github.com/spf13/cobra"

	filebeat "github.com/elastic/beats/v7/x-pack/filebeat/cmd"
	metricbeat "github.com/elastic/beats/v7/x-pack/metricbeat/cmd"
)

// AddCommands adds only the filebeat and metricbeat subcommands for the
// managed integrations build. They are what the agent falls back to when it
// runs a managed integrations input in the process runtime. The other beats
// run no managed integrations input, so their subcommands are left out.
func AddCommands(cmd *cobra.Command) {
	cmd.AddCommand(
		prepareCommand(filebeat.Filebeat()),
		prepareCommand(metricbeat.Initialize()),
	)
}
