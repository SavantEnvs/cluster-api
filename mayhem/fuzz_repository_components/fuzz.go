// Mayhem fuzz harness (go-fuzz style, built with go-fuzz-build -libfuzzer).
package fuzz

import (
	"context"

	clusterctlv1 "sigs.k8s.io/cluster-api/cmd/clusterctl/api/v1alpha3"
	"sigs.k8s.io/cluster-api/cmd/clusterctl/client/config"
	"sigs.k8s.io/cluster-api/cmd/clusterctl/client/repository"
	"sigs.k8s.io/cluster-api/cmd/clusterctl/client/yamlprocessor"
)

// Fuzz treats the input as a provider components YAML fetched from a provider repository and runs it through
// repository.NewComponents (variable substitution, namespace fixing, labelling) with an empty in-memory config.
func Fuzz(data []byte) int {
	cfg, err := config.New(context.Background(), "", config.InjectReader(config.NewMemoryReader()))
	if err != nil {
		return -1
	}
	comps, err := repository.NewComponents(repository.ComponentsInput{
		Provider:     config.NewProvider("fuzz", "", clusterctlv1.InfrastructureProviderType),
		ConfigClient: cfg,
		Processor:    yamlprocessor.NewSimpleProcessor(),
		RawYaml:      data,
		Options:      repository.ComponentsOptions{Version: "v1.0.0", TargetNamespace: "fuzz-system"},
	})
	if err != nil {
		return -1
	}
	_, _ = comps.Yaml()
	return 0
}
