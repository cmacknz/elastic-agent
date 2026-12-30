// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

// Package edr is the EDR distribution of the elastic-otel-collector binary.
// Its binary must be built with the beats edr build tag, which trims the beats
// inputs; see the elastic-otel-collector main package.
package edr

import (
	"go.opentelemetry.io/collector/connector"
	"go.opentelemetry.io/collector/exporter"
	"go.opentelemetry.io/collector/extension"
	"go.opentelemetry.io/collector/otelcol"
	"go.opentelemetry.io/collector/processor"
	"go.opentelemetry.io/collector/receiver"
	"go.opentelemetry.io/collector/service/telemetry/otelconftelemetry"

	"github.com/elastic/elastic-agent/internal/edot/distribution"
	"github.com/elastic/elastic-agent/internal/pkg/agent/application/paths"

	// Receivers:
	nopreceiver "go.opentelemetry.io/collector/receiver/nopreceiver"

	abreceiver "github.com/elastic/beats/v7/x-pack/auditbeat/abreceiver"
	fbreceiver "github.com/elastic/beats/v7/x-pack/filebeat/fbreceiver"
	mbreceiver "github.com/elastic/beats/v7/x-pack/metricbeat/mbreceiver"

	// Processors:
	transformprocessor "github.com/open-telemetry/opentelemetry-collector-contrib/processor/transformprocessor"

	"github.com/elastic/beats/v7/x-pack/otel/processor/beatprocessor"
	elasticmonitoringprocessor "github.com/elastic/elastic-agent/internal/edot/processors/elasticmonitoring"

	// Exporters:
	"github.com/open-telemetry/opentelemetry-collector-contrib/exporter/elasticsearchexporter"
	fileexporter "github.com/open-telemetry/opentelemetry-collector-contrib/exporter/fileexporter"
	kafkaexporter "github.com/open-telemetry/opentelemetry-collector-contrib/exporter/kafkaexporter"

	"github.com/elastic/beats/v7/x-pack/otel/exporter/logstashexporter"

	// Extensions:
	"github.com/open-telemetry/opentelemetry-collector-contrib/extension/bearertokenauthextension"
	headersetterextension "github.com/open-telemetry/opentelemetry-collector-contrib/extension/headerssetterextension"
	healthcheckv2extension "github.com/open-telemetry/opentelemetry-collector-contrib/extension/healthcheckv2extension"
	"github.com/open-telemetry/opentelemetry-collector-contrib/extension/oauth2clientauthextension"

	"github.com/elastic/beats/v7/x-pack/otel/extension/beatsauthextension"
	kafkapartitionerextension "github.com/elastic/beats/v7/x-pack/otel/extension/kafkapartitionerextension"
	"github.com/elastic/elastic-agent/internal/edot/extensions/meterlifecycle"
	elasticdiagnostics "github.com/elastic/elastic-agent/internal/pkg/otel/extension/elasticdiagnostics"

	// Connectors:
	forwardconnector "go.opentelemetry.io/collector/connector/forwardconnector"

	elasticmonitoringconnector "github.com/elastic/elastic-agent/internal/edot/connectors/elasticmonitoring"

	// Telemetry:
	internaltelemetry "github.com/elastic/elastic-agent/internal/edot/internaltelemetry"
	elasticmonitoringreceiver "github.com/elastic/elastic-agent/internal/edot/receivers/elasticmonitoring"
)

// Name is the name of the EDR distribution.
const Name = "edr"

// Distribution returns the EDR distribution, the collector of the
// elastic-agent-edr packages. It has no beat subcommands: they are the only way
// the collector can run a beat in the process runtime, so leaving them out
// makes the process runtime impossible at the binary level.
func Distribution() distribution.Distribution {
	return distribution.Distribution{
		Name:            Name,
		Components:      components,
		ConfigProviders: distribution.StandardConfigProviders,
	}
}

// components returns the EDR collector component set: a minimal registry
// containing only the components required for the EDR flavor and agent
// self-monitoring.
func components() (otelcol.Factories, error) {
	var err error
	factories := otelcol.Factories{
		Telemetry: otelconftelemetry.NewFactory(),
	}

	// Internal telemetry monitoring
	factories.Telemetry = internaltelemetry.NewFactory()

	// Receivers
	receivers := []receiver.Factory{
		elasticmonitoringreceiver.NewFactory(),
		fbreceiver.NewFactoryWithSettings(fbreceiver.Settings{Home: paths.Components(), Data: paths.Data()}),
		mbreceiver.NewFactoryWithSettings(mbreceiver.Settings{Home: paths.Components(), Data: paths.Data()}),
		// Auditd Manager and File Integrity Monitoring. The heartbeat receiver is
		// intentionally excluded.
		abreceiver.NewFactoryWithSettings(abreceiver.Settings{Home: paths.Components(), Data: paths.Data()}),
		nopreceiver.NewFactory(),
	}

	// The osquerybeat receiver is not FIPS capable. The packetbeat, kafka and
	// prometheus receivers are left out of the EDR distribution.
	receivers = append(receivers, nonFIPSReceivers()...)

	factories.Receivers, err = otelcol.MakeFactoryMap(receivers...)
	if err != nil {
		return otelcol.Factories{}, err
	}

	// Processors — the beat processor used by beats receiver pipelines, the processor of the
	// internal telemetry monitoring pipeline and the transform processor that the Kafka output uses
	factories.Processors, err = otelcol.MakeFactoryMap[processor.Factory](
		beatprocessor.NewFactory(),
		elasticmonitoringprocessor.NewFactory(),
		transformprocessor.NewFactory(),
	)
	if err != nil {
		return otelcol.Factories{}, err
	}

	// Exporters
	exporters := []exporter.Factory{
		elasticsearchexporter.NewFactory(),
		fileexporter.NewFactory(),
		kafkaexporter.NewFactory(),
		logstashexporter.NewFactory(),
	}
	factories.Exporters, err = otelcol.MakeFactoryMap(exporters...)
	if err != nil {
		return otelcol.Factories{}, err
	}

	factories.Connectors, err = otelcol.MakeFactoryMap[connector.Factory](
		forwardconnector.NewFactory(),
		elasticmonitoringconnector.NewFactory(),
	)
	if err != nil {
		return otelcol.Factories{}, err
	}

	extensions := []extension.Factory{
		bearertokenauthextension.NewFactory(),
		oauth2clientauthextension.NewFactory(),
		headersetterextension.NewFactory(),
		healthcheckv2extension.NewFactory(),
		meterlifecycle.NewFactory(),
		beatsauthextension.NewFactory(),
		elasticdiagnostics.NewFactory(),
		kafkapartitionerextension.NewFactory(),
	}
	factories.Extensions, err = otelcol.MakeFactoryMap[extension.Factory](extensions...)
	if err != nil {
		return otelcol.Factories{}, err
	}

	return factories, err
}
