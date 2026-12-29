// Mayhem fuzz harness (go-fuzz style, built with go-fuzz-build -libfuzzer).
package fuzz

import (
	"context"

	"sigs.k8s.io/cluster-api/cmd/clusterctl/client/config"
	"sigs.k8s.io/cluster-api/cmd/clusterctl/client/repository"
	"sigs.k8s.io/cluster-api/cmd/clusterctl/client/yamlprocessor"
)

// Fuzz treats the input as a cluster template (`clusterctl generate cluster`) and runs it through
// repository.NewTemplate with a config whose variables are all set, so substitution proceeds.
func Fuzz(data []byte) int {
	reader := config.NewMemoryReader()
	cfg, err := config.New(context.Background(), "", config.InjectReader(reader))
	if err != nil {
		return -1
	}
	proc := yamlprocessor.NewSimpleProcessor()
	vars, err := proc.GetVariables(data)
	if err != nil {
		return -1
	}
	// Read-only per input: a fresh reader is built for every input; values are fixed and independent of the input.
	for _, v := range vars {
		reader.Set(v, "value")
	}
	tpl, err := repository.NewTemplate(repository.TemplateInput{
		RawArtifact:           data,
		ConfigVariablesClient: cfg.Variables(),
		Processor:             proc,
		TargetNamespace:       "fuzz-ns",
	})
	if err != nil {
		return -1
	}
	_, _ = tpl.Yaml()
	return 0
}
