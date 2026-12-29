// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

// The managed integrations distribution is only built for the
// elastic-agent-service image, which has no FIPS variant. The prometheus
// receiver it needs is not available in FIPS builds, so the distribution is
// not defined with requirefips and such a build fails to compile.

//go:build managed_integrations && !requirefips

package components

import (
	"go.opentelemetry.io/collector/connector"
	"go.opentelemetry.io/collector/exporter"
	"go.opentelemetry.io/collector/extension"
	"go.opentelemetry.io/collector/otelcol"
	"go.opentelemetry.io/collector/processor"
	"go.opentelemetry.io/collector/receiver"

	"github.com/elastic/elastic-agent/internal/pkg/agent/application/paths"

	// Receivers:
	awscloudwatchreceiver "github.com/open-telemetry/opentelemetry-collector-contrib/receiver/awscloudwatchreceiver"
	prometheusreceiver "github.com/open-telemetry/opentelemetry-collector-contrib/receiver/prometheusreceiver"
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

// Distribution is the name of the collector distribution compiled into this binary.
const Distribution = DistributionManagedIntegrations

// Default returns the factory function for the managed integrations
// distribution, which runs in the elastic-agent-service image.
//
// It registers only the components that managed integrations inputs, the
// agent, and agentless-controller put in the collector configuration. Every
// other component is left out so that a configuration injected into a managed
// integrations agent cannot use it: an unknown component type stops the
// collector from starting.
//
// The agent's self-monitoring components (elasticmonitoring receiver,
// processor and connector, and the file exporter) are left out too, because
// agentless-controller turns agent metrics monitoring off.
func Default(extensionFactories ...extension.Factory) func() (otelcol.Factories, error) {
	return func() (otelcol.Factories, error) {
		var err error
		factories := otelcol.Factories{
			Telemetry: internaltelemetry.NewFactory(),
		}

		factories.Receivers, err = otelcol.MakeFactoryMap[receiver.Factory](
			// Filebeat inputs: cel, httpjson, aws-cloudwatch, entity-analytics.
			fbreceiver.NewFactoryWithSettings(fbreceiver.Settings{Home: paths.Components(), Data: paths.Data()}),
			// Metricbeat inputs: aws/metrics, azure/metrics.
			mbreceiver.NewFactoryWithSettings(mbreceiver.Settings{Home: paths.Components(), Data: paths.Data()}),
			// aws_cloudwatch_input_otel.
			awscloudwatchreceiver.NewFactory(),
			// verifier_otel.
			verifierreceiver.NewFactory(),
			// prometheus_input_otel, used by the supabase and temporal packages.
			prometheusreceiver.NewFactory(),
			// agentless-controller's default pipeline and the agent's placeholder
			// for components with no enabled streams.
			nopreceiver.NewFactory(),
		)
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
		extensions = append(extensions, extensionFactories...)
		factories.Extensions, err = otelcol.MakeFactoryMap[extension.Factory](extensions...)
		if err != nil {
			return otelcol.Factories{}, err
		}

		return factories, nil
	}
}
