// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

package managedintegrations

import (
	"testing"

	"github.com/elastic/elastic-agent/internal/edot/distribution/distributiontest"
)

func TestDistribution(t *testing.T) {
	distributiontest.Check(t, Distribution(), distributiontest.Want{
		ComponentList: distributiontest.Name(Name, false),
		Run:           []string{"env", "stdingob", "yaml"},
		Validate:      []string{"env", "file", "stdingob", "yaml"},
	})
}
