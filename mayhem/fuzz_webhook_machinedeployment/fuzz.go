// Mayhem fuzz harness (go-fuzz style, built with go-fuzz-build -libfuzzer).
package fuzz

import (
	"context"

	"sigs.k8s.io/yaml"

	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	"sigs.k8s.io/cluster-api/core/webhooks/admission"
)

// Fuzz unmarshals the input (YAML/JSON) into a v1beta2 MachineDeployment and runs the admission webhook's
// ValidateCreate and ValidateUpdate (the object against itself) on it.
func Fuzz(data []byte) int {
	md := &clusterv1.MachineDeployment{}
	if err := yaml.Unmarshal(data, md); err != nil {
		return -1
	}
	w := &admission.MachineDeployment{}
	_, _ = w.ValidateCreate(context.Background(), md)
	_, _ = w.ValidateUpdate(context.Background(), md.DeepCopy(), md)
	return 0
}
