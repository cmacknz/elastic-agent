// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

//go:build !requirefips

package edr

import (
	"go.opentelemetry.io/collector/receiver"

	osqreceiver "github.com/elastic/beats/v7/x-pack/osquerybeat/osqreceiver"

	"github.com/elastic/elastic-agent/internal/pkg/agent/application/paths"
)

// nonFIPSReceivers returns the osquerybeat receiver, which is not FIPS
// capable and only non-FIPS builds include.
func nonFIPSReceivers() []receiver.Factory {
	return []receiver.Factory{
		osqreceiver.NewFactoryWithSettings(osqreceiver.Settings{Home: paths.Components(), Data: paths.Data()}),
	}
}
