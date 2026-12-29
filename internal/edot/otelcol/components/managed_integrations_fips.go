// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

//go:build managed_integrations && requirefips

package components

import "go.opentelemetry.io/collector/receiver"

// addManagedIntegrationsNonFipsReceivers adds nothing in FIPS builds: the
// prometheus receiver is not FIPS capable, so prometheus_input_otel
// integrations cannot run in the elastic-agent-service-fips image.
func addManagedIntegrationsNonFipsReceivers(receivers []receiver.Factory) []receiver.Factory {
	return receivers
}
