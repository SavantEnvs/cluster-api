// Mayhem fuzz harness (go-fuzz style, built with go-fuzz-build -libfuzzer).
package fuzz

import (
	"sigs.k8s.io/cluster-api/cmd/clusterctl/client/yamlprocessor"
)

// Fuzz feeds a clusterctl template (${VAR:=default} syntax) to the SimpleProcessor.
func Fuzz(data []byte) int {
	p := yamlprocessor.NewSimpleProcessor()
	vars, err := p.GetVariables(data)
	if err != nil {
		return -1
	}
	_, _ = p.GetVariableMap(data)
	values := map[string]string{}
	for _, v := range vars {
		values[v] = "x"
	}
	_, _ = p.Process(data, func(s string) (string, error) { return values[s], nil })
	return 0
}
