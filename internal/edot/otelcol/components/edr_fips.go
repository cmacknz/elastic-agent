// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

//go:build edr && requirefips

package components

import "go.opentelemetry.io/collector/receiver"

// addEDRNonFipsReceivers adds nothing: the osquerybeat receiver is not
// available in FIPS builds.
func addEDRNonFipsReceivers(receivers []receiver.Factory) []receiver.Factory {
	return receivers
}
