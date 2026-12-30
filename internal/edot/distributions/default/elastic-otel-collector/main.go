// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

// Command elastic-otel-collector is the default distribution of the EDOT collector.
package main

import (
	edotcmd "github.com/elastic/elastic-agent/internal/edot/cmd"
	defaultdist "github.com/elastic/elastic-agent/internal/edot/distributions/default"
)

func main() {
	edotcmd.Main(defaultdist.Distribution())
}
