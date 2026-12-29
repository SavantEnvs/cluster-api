// Mayhem fuzz harness (go-fuzz style, built with go-fuzz-build -libfuzzer).
package fuzz

import (
	utilyaml "sigs.k8s.io/cluster-api/util/yaml"
)

// Fuzz parses multi-document YAML into unstructured objects and serializes them back.
func Fuzz(data []byte) int {
	objs, err := utilyaml.ToUnstructured(data)
	if err != nil {
		return -1
	}
	_, _ = utilyaml.FromUnstructured(objs)
	return 0
}
