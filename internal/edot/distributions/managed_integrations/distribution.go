// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

// Package managedintegrations is the managed integrations distribution of the
// elastic-otel-collector binary.
package managedintegrations

import (
	"github.com/spf13/cobra"
	"go.opentelemetry.io/collector/confmap"
	"go.opentelemetry.io/collector/confmap/provider/envprovider"
	"go.opentelemetry.io/collector/confmap/provider/fileprovider"
	"go.opentelemetry.io/collector/confmap/provider/yamlprovider"
	"go.opentelemetry.io/collector/connector"
	"go.opentelemetry.io/collector/exporter"
	"go.opentelemetry.io/collector/extension"
	"go.opentelemetry.io/collector/otelcol"
	"go.opentelemetry.io/collector/processor"
	"go.opentelemetry.io/collector/receiver"

	"github.com/elastic/elastic-agent/internal/edot/beats"
	"github.com/elastic/elastic-agent/internal/edot/distribution"
	"github.com/elastic/elastic-agent/internal/edot/otelcol/agentprovider"
	"github.com/elastic/elastic-agent/internal/pkg/agent/application/paths"

	filebeat "github.com/elastic/beats/v7/x-pack/filebeat/cmd"
	metricbeat "github.com/elastic/beats/v7/x-pack/metricbeat/cmd"

	// Receivers:
	awscloudwatchreceiver "github.com/open-telemetry/opentelemetry-collector-contrib/receiver/awscloudwatchreceiver"
	nopreceiver "go.opentelemetry.io/collector/receiver/nopreceiver"

	fbreceiver "github.com/elastic/beats/v7/x-pack/filebeat/fbreceiver"
	mbreceiver "github.com/elastic/beats/v7/x-pack/metricbeat/mbreceiver"
	verifierreceiver "github.com/elastic/elastic-agent/internal/edot/receivers/verifierreceiver"

	// Processors:
	"github.com/open-telemetry/opentelemetry-collector-contrib/processor/resourcedetectionprocessor"
	transformprocessor "github.com/open-telemetry/opentelemetry-collector-contrib/processor/transformprocessor"

	"github.com/elastic/beats/v7/x-pack/otel/processor/beatprocessor"
	"github.com/elastic/opentelemetry-collector-components/processor/ratelimitprocessor"

	// Exporters:
	"github.com/open-telemetry/opentelemetry-collector-contrib/exporter/elasticsearchexporter"
	nopexporter "go.opentelemetry.io/collector/exporter/nopexporter"

	// Extensions:
	headersetterextension "github.com/open-telemetry/opentelemetry-collector-contrib/extension/headerssetterextension"
	healthcheckv2extension "github.com/open-telemetry/opentelemetry-collector-contrib/extension/healthcheckv2extension"

	"github.com/elastic/beats/v7/x-pack/otel/extension/beatsauthextension"
	"github.com/elastic/beats/v7/x-pack/otel/extension/elasticsearchauth"
	elasticsearchstorage "github.com/elastic/beats/v7/x-pack/otel/extension/elasticsearchstorage"
	"github.com/elastic/elastic-agent/internal/edot/extensions/awsidentityfederationextension"
	"github.com/elastic/elastic-agent/internal/edot/extensions/meterlifecycle"
	elasticdiagnostics "github.com/elastic/elastic-agent/internal/pkg/otel/extension/elasticdiagnostics"
	"github.com/elastic/opentelemetry-collector-components/extension/awscredentialsproviderextension"

	// Connectors:
	forwardconnector "go.opentelemetry.io/collector/connector/forwardconnector"

	// Telemetry:
	internaltelemetry "github.com/elastic/elastic-agent/internal/edot/internaltelemetry"
)

// Name is the name of the managed integrations distribution.
const Name = "managed_integrations"

// Distribution returns the managed integrations distribution, the collector
// of the elastic-agent-service and elastic-agent-service-fips images.
func Distribution() distribution.Distribution {
	return distribution.Distribution{
		Name:            Name,
		Components:      components,
		ConfigProviders: configProviders,
		BeatCommands:    beatCommands,
	}
}

// configProviders returns the env, yaml and elasticagent config providers.
// The http and https providers are left out, so that a configuration cannot
// load more configuration from the network, and the file provider is only
// there for the validate command, which reads the configuration files it is
// given; the running collector receives its configuration from the agent.
func configProviders(validate bool) []confmap.ProviderFactory {
	factories := []confmap.ProviderFactory{
		envprovider.NewFactory(),
		yamlprovider.NewFactory(),
		agentprovider.NewFactory(),
	}
	if validate {
		factories = append(factories, fileprovider.NewFactory())
	}
	return factories
}

// beatCommands returns only the filebeat and metricbeat subcommands. They are
// what the agent falls back to when it runs a managed integrations input in
// the process runtime. The other beats run no managed integrations input, so
// their subcommands are left out.
func beatCommands() []*cobra.Command {
	return []*cobra.Command{
		beats.Command(filebeat.Filebeat()),
		beats.Command(metricbeat.Initialize()),
	}
}

// components registers only the components that managed integrations inputs,
// the agent, and agentless-controller put in the collector configuration. Every
// other component is left out so that a configuration injected into a managed
// integrations agent cannot use it: an unknown component type stops the
// collector from starting.
//
// The agent's self-monitoring components (elasticmonitoring receiver,
// processor and connector, and the file exporter) are left out too, because
// agentless-controller turns agent metrics monitoring off.
func components() (otelcol.Factories, error) {
	var err error
	factories := otelcol.Factories{
		Telemetry: internaltelemetry.NewFactory(),
	}

	receivers := []receiver.Factory{
		// Filebeat inputs: cel, httpjson, aws-cloudwatch, entity-analytics.
		fbreceiver.NewFactoryWithSettings(fbreceiver.Settings{Home: paths.Components(), Data: paths.Data()}),
		// Metricbeat inputs: aws/metrics, azure/metrics.
		mbreceiver.NewFactoryWithSettings(mbreceiver.Settings{Home: paths.Components(), Data: paths.Data()}),
		// aws_cloudwatch_input_otel.
		awscloudwatchreceiver.NewFactory(),
		// verifier_otel.
		verifierreceiver.NewFactory(),
		// agentless-controller's default pipeline and the agent's placeholder
		// for components with no enabled streams.
		nopreceiver.NewFactory(),
	}
	receivers = append(receivers, nonFIPSReceivers()...)
	factories.Receivers, err = otelcol.MakeFactoryMap[receiver.Factory](receivers...)
	if err != nil {
		return otelcol.Factories{}, err
	}

	factories.Processors, err = otelcol.MakeFactoryMap[processor.Factory](
		beatprocessor.NewFactory(),
		transformprocessor.NewFactory(),
		resourcedetectionprocessor.NewFactory(),
		// ratelimit/agentless, set by agentless-controller.
		ratelimitprocessor.NewFactory(),
	)
	if err != nil {
		return otelcol.Factories{}, err
	}

	factories.Exporters, err = otelcol.MakeFactoryMap[exporter.Factory](
		elasticsearchexporter.NewFactory(),
		nopexporter.NewFactory(),
	)
	if err != nil {
		return otelcol.Factories{}, err
	}

	factories.Connectors, err = otelcol.MakeFactoryMap[connector.Factory](
		forwardconnector.NewFactory(),
	)
	if err != nil {
		return otelcol.Factories{}, err
	}

	extensions := []extension.Factory{
		// Injected by the agent.
		healthcheckv2extension.NewFactory(),
		elasticdiagnostics.NewFactory(),
		meterlifecycle.NewFactory(),
		beatsauthextension.NewFactory(),
		// Injected by the agent and agentless-controller.
		headersetterextension.NewFactory(),
		// The Filebeat Elasticsearch state store and its authenticator.
		elasticsearchstorage.NewFactory(),
		elasticsearchauth.NewFactory(),
		// aws_cloudwatch_input_otel, with and without AWS cloud connectors.
		awscredentialsproviderextension.NewFactory(),
		awsidentityfederationextension.NewFactory(),
	}
	factories.Extensions, err = otelcol.MakeFactoryMap[extension.Factory](extensions...)
	if err != nil {
		return otelcol.Factories{}, err
	}

	return factories, nil
}
