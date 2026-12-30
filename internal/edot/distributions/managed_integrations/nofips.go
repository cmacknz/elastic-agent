// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

//go:build !requirefips

package managedintegrations

import (
	prometheusreceiver "github.com/open-telemetry/opentelemetry-collector-contrib/receiver/prometheusreceiver"
	"go.opentelemetry.io/collector/receiver"
)

// nonFIPSReceivers returns the prometheus receiver, which is not FIPS capable
// and only non-FIPS builds include.
func nonFIPSReceivers() []receiver.Factory {
	return []receiver.Factory{
		// prometheus_input_otel, used by the supabase and temporal packages.
		prometheusreceiver.NewFactory(),
	}
}
