// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License 2.0;
// you may not use this file except in compliance with the Elastic License 2.0.

//go:build integration

package k8s

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/e2e-framework/klient/k8s"

	"github.com/elastic/elastic-agent-client/v7/pkg/client"
	atesting "github.com/elastic/elastic-agent/pkg/testing"
	"github.com/elastic/elastic-agent/pkg/testing/define"
)

const (
	serviceAgentLabelSelector = "app=elastic-agent-standalone"
	serviceAgentContainer     = "elastic-agent-standalone"
	// serviceComponentsDir is the components directory of the agent in the service image.
	serviceComponentsDir = "/usr/share/elastic-agent/data/elastic-agent-*/components"
)

// serviceInputComponents are the components of managed_integrations.agent.yml, one per input type a
// managed integrations policy can run, keyed by component ID. inProcess components run in the
// collector, the others as their own process.
var serviceInputComponents = []struct {
	id        string
	inProcess bool
}{
	{id: "cel-default", inProcess: true},
	{id: "httpjson-default", inProcess: true},
	{id: "aws-cloudwatch-default", inProcess: true},
	{id: "entity-analytics-default", inProcess: true},
	{id: "aws/metrics-default", inProcess: true},
	{id: "azure/metrics-default", inProcess: true},
	// cloudbeat runs a component per input, so the input ID is part of the component ID.
	{id: "cloudbeat/cis_aws-default-managed-integrations-cloudbeat"},
	{id: "connectors-py-default"},
}

// serviceOTelPipelines are the collector pipelines of managed_integrations.agent.yml, with the
// components each one must start: the OTel inputs of the otelcol packages managed integrations run.
var serviceOTelPipelines = map[string][]string{
	"pipeline:logs/managed-integrations-test": {
		"receiver:awscloudwatch/managed-integrations-test",
		"receiver:verifier/managed-integrations-test",
		"processor:transform/managed-integrations-test",
		"processor:resourcedetection/managed-integrations-test",
		"processor:ratelimit/managed-integrations-test",
	},
	"pipeline:metrics/managed-integrations-test": {
		"receiver:prometheus/managed-integrations-test",
		"processor:resourcedetection/managed-integrations-test",
	},
}

// TestKubernetesAgentServiceManagedIntegrations checks the elastic-agent-service image that runs
// managed integrations: every input type a managed integrations policy can run starts in it, it
// ships only the components managed integrations use, and its collector is the managed
// integrations distribution.
func TestKubernetesAgentServiceManagedIntegrations(t *testing.T) {
	info := define.Require(t, define.Requirements{
		Stack: &define.Stack{},
		Local: false,
		Sudo:  false,
		OS: []define.OS{
			{Type: define.Kubernetes, DockerVariant: "service"},
		},
		Group: define.Kubernetes,
	})

	policy, err := os.ReadFile(filepath.Join("testdata", "managed_integrations.agent.yml"))
	require.NoError(t, err, "failed to read the managed integrations agent config")

	ctx := context.Background() //nolint:forbidigo // ctx is captured by t.Cleanup in step functions; must outlive the test
	kCtx := k8sGetContext(t, info)

	schedulableNodeCount, err := k8sSchedulableNodeCount(ctx, kCtx)
	require.NoError(t, err, "error at getting schedulable node count")
	require.NotZero(t, schedulableNodeCount, "no schedulable Kubernetes nodes found")

	testSteps := []k8sTestStep{
		k8sStepCreateNamespace(),
		k8sStepDeployKustomize("elastic-agent-standalone", k8sKustomizeOverrides{}, func(obj k8s.Object) {
			if cm, ok := obj.(*corev1.ConfigMap); ok {
				if _, ok := cm.Data["agent.yml"]; ok {
					cm.Data["agent.yml"] = string(policy)
				}
			}
		}),
		k8sStepCheckServiceInputsStarted(),
		k8sStepCheckServiceComponentFiles(),
		k8sStepCheckServiceCollector(),
	}

	testNamespace := kCtx.getNamespace(t)
	for _, step := range testSteps {
		step(t, ctx, kCtx, testNamespace)
	}
}

// k8sStepCheckServiceInputsStarted waits until every input of managed_integrations.agent.yml has
// started. The inputs have placeholder credentials and unreachable targets, so started means:
//   - a collector input is HEALTHY or DEGRADED, as is each of its units. A collector that does not
//     have a component the input needs, or does not register the input itself, reports FAILED.
//   - a process input has checked in with the agent, which reports its version. Its state depends on
//     the credentials and is not checked.
//   - every component of the OTel pipelines is HEALTHY or DEGRADED.
func k8sStepCheckServiceInputsStarted() k8sTestStep {
	return func(t *testing.T, ctx context.Context, kCtx k8sContext, namespace string) {
		for _, pod := range k8sListPods(t, ctx, kCtx, namespace, serviceAgentLabelSelector) {
			var stdout, stderr bytes.Buffer
			require.EventuallyWithTf(t, func(c *assert.CollectT) {
				status, err := k8sGetAgentStatus(ctx, kCtx.client, &stdout, &stderr, namespace, pod.Name, serviceAgentContainer)
				require.NoError(c, err)
				assert.NoError(c, serviceInputsStarted(status))
			}, 5*time.Minute, 5*time.Second, "managed integrations inputs did not start in pod %s", pod.Name)
		}
	}
}

// serviceInputsStarted returns why the inputs of managed_integrations.agent.yml have not all started
// yet, or nil when they have.
func serviceInputsStarted(status atesting.AgentStatusOutput) error {
	started := func(state int) bool {
		return state == int(client.UnitStateHealthy) || state == int(client.UnitStateDegraded)
	}

	var errs []error
	for _, want := range serviceInputComponents {
		idx := -1
		for i, c := range status.Components {
			if c.ID == want.id {
				idx = i
			}
		}
		if idx < 0 {
			errs = append(errs, fmt.Errorf("component %s not found", want.id))
			continue
		}
		comp := status.Components[idx]
		if !want.inProcess {
			if comp.VersionInfo.Name == "" {
				errs = append(errs, fmt.Errorf("component %s has not checked in: state %d: %s", want.id, comp.State, comp.Message))
			}
			continue
		}
		if !started(comp.State) {
			errs = append(errs, fmt.Errorf("component %s: state %d: %s", want.id, comp.State, comp.Message))
		}
		for _, unit := range comp.Units {
			if !started(unit.State) {
				errs = append(errs, fmt.Errorf("component %s unit %s: state %d: %s", want.id, unit.UnitID, unit.State, unit.Message))
			}
		}
	}

	if status.Collector == nil {
		return errors.Join(append(errs, errors.New("no collector status"))...)
	}
	for pipelineID, componentIDs := range serviceOTelPipelines {
		pipeline, ok := status.Collector.ComponentStatusMap[pipelineID]
		if !ok {
			errs = append(errs, fmt.Errorf("collector %s not found", pipelineID))
			continue
		}
		for _, id := range componentIDs {
			comp, ok := pipeline.ComponentStatusMap[id]
			switch {
			case !ok:
				errs = append(errs, fmt.Errorf("collector %s: %s not found", pipelineID, id))
			case !started(comp.Status):
				errs = append(errs, fmt.Errorf("collector %s: %s: state %d: %s", pipelineID, id, comp.Status, comp.Error))
			}
		}
	}
	return errors.Join(errs...)
}

// k8sStepCheckServiceComponentFiles checks that the service image ships the components managed
// integrations use and none of the others.
func k8sStepCheckServiceComponentFiles() k8sTestStep {
	return func(t *testing.T, ctx context.Context, kCtx k8sContext, namespace string) {
		for _, pod := range k8sListPods(t, ctx, kCtx, namespace, serviceAgentLabelSelector) {
			out := k8sExecShell(t, ctx, kCtx, namespace, pod.Name, "ls -1 "+serviceComponentsDir)
			files := strings.Fields(out)
			for _, want := range []string{"elastic-otel-collector", "cloudbeat", "cloudbeat.spec.yml", "connectors", "connectors.spec.yml"} {
				assert.Containsf(t, files, want, "service image in pod %s is missing %s", pod.Name, want)
			}
			for _, unwanted := range []string{
				"apm-server", "fleet-server", "endpoint-security", "endpoint-security-resources.zip",
				"pf-host-agent", "pf-elastic-collector", "pf-elastic-symbolizer", "cloud-defend",
			} {
				assert.NotContainsf(t, files, unwanted, "service image in pod %s ships %s", pod.Name, unwanted)
			}
		}
	}
}

// k8sStepCheckServiceCollector checks that the collector in the service image is the managed
// integrations distribution: it registers exactly the components in the distribution's testdata
// file, refuses other components, and cannot read configuration from files or over HTTP.
func k8sStepCheckServiceCollector() k8sTestStep {
	return func(t *testing.T, ctx context.Context, kCtx k8sContext, namespace string) {
		want := loadDistributionComponents(t, "managed_integrations")
		collector := serviceComponentsDir + "/elastic-otel-collector"

		for _, pod := range k8sListPods(t, ctx, kCtx, namespace, serviceAgentLabelSelector) {
			out := k8sExecShell(t, ctx, kCtx, namespace, pod.Name, collector+" components")
			var got collectorComponents
			require.NoError(t, yaml.Unmarshal([]byte(out), &got), "failed to parse the collector components in pod %s", pod.Name)
			assertComponentsMatch(t, want.Receivers, got.names(got.Receivers), "receivers in pod %s", pod.Name)
			assertComponentsMatch(t, want.Processors, got.names(got.Processors), "processors in pod %s", pod.Name)
			assertComponentsMatch(t, want.Exporters, got.names(got.Exporters), "exporters in pod %s", pod.Name)
			assertComponentsMatch(t, want.Connectors, got.names(got.Connectors), "connectors in pod %s", pod.Name)
			assertComponentsMatch(t, want.Extensions, got.names(got.Extensions), "extensions in pod %s", pod.Name)

			// A component outside the distribution, such as the filelog receiver used to read files in
			// the pod, is unknown to the collector.
			filelog := `yaml:{"receivers":{"filelog":{"include":["/etc/hostname"]}},"exporters":{"nop":{}},` +
				`"service":{"pipelines":{"logs":{"receivers":["filelog"],"exporters":["nop"]}}}}`
			_, stderr, err := k8sExec(ctx, kCtx, namespace, pod.Name, collector+" validate --config='"+filelog+"'")
			require.Errorf(t, err, "the collector in pod %s accepted a filelog receiver", pod.Name)
			assert.Containsf(t, stderr, `unknown type: "filelog"`, "pod %s", pod.Name)

			// The collector the agent runs resolves no ${file:...} or ${http:...} references.
			for scheme, ref := range map[string]string{"file": "${file:/etc/hostname}", "http": "${http://127.0.0.1:1/}"} {
				// Internal telemetry is off so that, should the reference resolve, this collector does not
				// bind the port of the agent's collector.
				config := `yaml:{"receivers":{"nop":{}},"exporters":{"nop":{"x":"` + ref + `"}},` +
					`"service":{"telemetry":{"metrics":{"level":"none"}},"pipelines":{"logs":{"receivers":["nop"],"exporters":["nop"]}}}}`
				_, stderr, err := k8sExec(ctx, kCtx, namespace, pod.Name, collector+" --config='"+config+"'")
				require.Errorf(t, err, "the collector in pod %s resolved a %s reference", pod.Name, scheme)
				assert.Containsf(t, stderr, fmt.Sprintf("scheme %q is not supported", scheme), "pod %s", pod.Name)
			}
		}
	}
}

// collectorComponents is the output of the collector's components command.
type collectorComponents struct {
	Receivers  []struct{ Name string } `yaml:"receivers"`
	Processors []struct{ Name string } `yaml:"processors"`
	Exporters  []struct{ Name string } `yaml:"exporters"`
	Connectors []struct{ Name string } `yaml:"connectors"`
	Extensions []struct{ Name string } `yaml:"extensions"`
}

func (collectorComponents) names(list []struct{ Name string }) []string {
	out := make([]string, 0, len(list))
	for _, c := range list {
		out = append(out, c.Name)
	}
	return out
}

// distributionComponents is a collector distribution's component list from
// the testdata of its package under internal/edot/distributions.
type distributionComponents struct {
	Receivers  []string `yaml:"receivers"`
	Processors []string `yaml:"processors"`
	Exporters  []string `yaml:"exporters"`
	Connectors []string `yaml:"connectors"`
	Extensions []string `yaml:"extensions"`
}

// loadDistributionComponents loads the component list of the named collector distribution.
func loadDistributionComponents(t *testing.T, name string) distributionComponents {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "internal", "edot", "distributions", name, "testdata", name+".yml"))
	require.NoError(t, err)
	var list distributionComponents
	require.NoError(t, yaml.Unmarshal(data, &list))
	return list
}

// assertComponentsMatch checks the components the collector prints against a distribution's
// component list. The list has every type a component is registered under, aliases included,
// while the collector prints each registration with the factory's own type. So they match when
// they have as many entries and every printed type is in the list.
func assertComponentsMatch(t *testing.T, want, got []string, msgAndArgs ...any) {
	t.Helper()
	assert.Len(t, got, len(want), msgAndArgs...)
	assert.Subset(t, want, got, msgAndArgs...)
}

func k8sListPods(t *testing.T, ctx context.Context, kCtx k8sContext, namespace, selector string) []corev1.Pod {
	t.Helper()
	pods := &corev1.PodList{}
	err := kCtx.client.Resources(namespace).List(ctx, pods, func(opt *metav1.ListOptions) {
		opt.LabelSelector = selector
	})
	require.NoError(t, err, "failed to list pods with selector %s", selector)
	require.NotEmpty(t, pods.Items, "no pods found with selector %s", selector)
	return pods.Items
}

// k8sExec runs a shell command in the agent container of the pod.
func k8sExec(ctx context.Context, kCtx k8sContext, namespace, pod, command string) (string, string, error) {
	var stdout, stderr bytes.Buffer
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	err := kCtx.client.Resources().ExecInPod(ctx, namespace, pod, serviceAgentContainer, []string{"sh", "-c", command}, &stdout, &stderr)
	return stdout.String(), stderr.String(), err
}

// k8sExecShell runs a shell command in the agent container of the pod and returns its output.
func k8sExecShell(t *testing.T, ctx context.Context, kCtx k8sContext, namespace, pod, command string) string {
	t.Helper()
	stdout, stderr, err := k8sExec(ctx, kCtx, namespace, pod, command)
	require.NoErrorf(t, err, "running %q in pod %s: %s", command, pod, stderr)
	return stdout
}
