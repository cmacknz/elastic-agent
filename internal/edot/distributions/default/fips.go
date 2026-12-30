// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

//go:build requirefips

package defaultdist

import (
	"github.com/spf13/cobra"
	"go.opentelemetry.io/collector/receiver"
)

// nonFIPSReceivers returns nothing in FIPS builds.
func nonFIPSReceivers() []receiver.Factory { return nil }

// nonFIPSBeatCommands returns nothing in FIPS builds.
func nonFIPSBeatCommands() []*cobra.Command { return nil }
