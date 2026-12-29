// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

// Command elastic-otel-collector is the managed integrations distribution of
// the EDOT collector, for the elastic-agent-service images.
package main

import (
	edotcmd "github.com/elastic/elastic-agent/internal/edot/cmd"
	managedintegrations "github.com/elastic/elastic-agent/internal/edot/distributions/managed_integrations"
)

func main() {
	edotcmd.Main(managedintegrations.Distribution())
}
