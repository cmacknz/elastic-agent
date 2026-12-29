// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

//go:build edr && !requirefips

package components

import (
	"github.com/elastic/elastic-agent/internal/pkg/agent/application/paths"

	osqreceiver "github.com/elastic/beats/v7/x-pack/osquerybeat/osqreceiver"

	"go.opentelemetry.io/collector/receiver"
)

// addEDRNonFipsReceivers adds the osquerybeat receiver, which is not available
// in FIPS builds. Kafka, Prometheus, and packetbeat receivers are intentionally
// excluded from the EDR distribution.
func addEDRNonFipsReceivers(receivers []receiver.Factory) []receiver.Factory {
	return append(receivers,
		osqreceiver.NewFactoryWithSettings(osqreceiver.Settings{Home: paths.Components(), Data: paths.Data()}),
	)
}
