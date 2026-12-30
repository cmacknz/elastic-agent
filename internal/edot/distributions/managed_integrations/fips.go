// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

//go:build requirefips

package managedintegrations

import "go.opentelemetry.io/collector/receiver"

// nonFIPSReceivers returns nothing in FIPS builds: the prometheus receiver is
// not FIPS capable, so prometheus_input_otel integrations cannot run in the
// elastic-agent-service-fips image.
func nonFIPSReceivers() []receiver.Factory {
	return nil
}
