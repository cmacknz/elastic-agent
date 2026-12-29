// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

package otelcol

import (
	"context"
	"os"

	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/confmap"

	"go.opentelemetry.io/collector/otelcol"

	"github.com/elastic/elastic-agent/internal/edot/distribution"
)

const buildDescription = "Elastic opentelemetry-collector distribution"

func Run(ctx context.Context, stop chan bool, settings *otelcol.CollectorSettings) error {
	svc, err := otelcol.NewCollector(*settings)
	if err != nil {
		return err
	}

	// cancel context on stop from event manager
	cancelCtx, cancel := context.WithCancel(ctx)
	go func() {
		<-stop
		cancel()
	}()
	defer cancel()

	return svc.Run(cancelCtx)
}

type options struct {
	resolverConfigProviders    []confmap.ProviderFactory
	resolverConverterFactories []confmap.ConverterFactory
	distribution               distribution.Distribution
	validate                   bool
}

type SettingOpt func(o *options)

func WithConfigProviderFactory(provider confmap.ProviderFactory) SettingOpt {
	return func(o *options) {
		o.resolverConfigProviders = append(o.resolverConfigProviders, provider)
	}
}

func WithConfigConvertorFactory(converter confmap.ConverterFactory) SettingOpt {
	return func(o *options) {
		o.resolverConverterFactories = append(o.resolverConverterFactories, converter)
	}
}

// WithDistribution sets the collector distribution, whose components and
// config providers the collector uses. Callers must provide one: the otelcol
// package has no built-in default, so that consumers (e.g. the manager
// unit-test binary) can avoid pulling in the full set of EDOT receivers,
// processors, exporters, and extensions.
func WithDistribution(d distribution.Distribution) SettingOpt {
	return func(o *options) {
		o.distribution = d
	}
}

// forValidation selects the config providers of the validate command, which
// may differ from the ones the collector runs with.
func forValidation() SettingOpt {
	return func(o *options) {
		o.validate = true
	}
}

func NewSettings(version string, configPaths []string, opts ...SettingOpt) *otelcol.CollectorSettings {
	buildInfo := component.BuildInfo{
		Command:     os.Args[0],
		Description: buildDescription,
		Version:     version,
	}

	var o options
	for _, opt := range opts {
		opt(&o)
	}

	var providerFactories []confmap.ProviderFactory
	if o.distribution.ConfigProviders != nil {
		providerFactories = o.distribution.ConfigProviders(o.validate)
	}
	providerFactories = append(providerFactories, o.resolverConfigProviders...)
	var converterFactories []confmap.ConverterFactory
	converterFactories = append(converterFactories, o.resolverConverterFactories...)
	configProviderSettings := otelcol.ConfigProviderSettings{
		ResolverSettings: confmap.ResolverSettings{
			URIs:               configPaths,
			ProviderFactories:  providerFactories,
			DefaultScheme:      "env",
			ConverterFactories: converterFactories,
		},
	}

	return &otelcol.CollectorSettings{
		Factories:              o.distribution.Components,
		BuildInfo:              buildInfo,
		ConfigProviderSettings: configProviderSettings,
		// we're handling DisableGracefulShutdown via the cancelCtx being passed
		// to the collector's Run method in the Run function
		DisableGracefulShutdown: true,
	}
}
