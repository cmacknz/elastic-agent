// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

// Command elastic-otel-collector is the EDR distribution of the EDOT collector.
//
// It must be built with the beats edr build tag, which trims the inputs the
// filebeat and metricbeat receivers register. The mage table in
// dev-tools/mage/edot.go passes it; a binary built without it refuses to run.
package main

import (
	"fmt"
	"os"

	edotcmd "github.com/elastic/elastic-agent/internal/edot/cmd"
	"github.com/elastic/elastic-agent/internal/edot/distributions/edr"
)

func main() {
	if !builtWithEDRTag {
		fmt.Fprintln(os.Stderr, "this EDR collector was built without the edr build tag, so its beats inputs are not trimmed; build it with mage otel:crossBuildEDR")
		os.Exit(1)
	}
	edotcmd.Main(edr.Distribution())
}
