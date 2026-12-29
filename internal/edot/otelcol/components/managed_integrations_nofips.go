// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

//go:build managed_integrations && !requirefips

package components

import (
	prometheusreceiver "github.com/open-telemetry/opentelemetry-collector-contrib/receiver/prometheusreceiver"
	"go.opentelemetry.io/collector/receiver"
)

func addManagedIntegrationsNonFipsReceivers(receivers []receiver.Factory) []receiver.Factory {
	return append(receivers,
		// prometheus_input_otel, used by the supabase and temporal packages.
		prometheusreceiver.NewFactory(),
	)
}
