// Mayhem fuzz harness (go-fuzz style, built with go-fuzz-build -libfuzzer).
package fuzz

import (
	"context"
	"time"

	"sigs.k8s.io/yaml"

	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	"sigs.k8s.io/cluster-api/core/reconcilers/machinehealthcheck/cel"
	"sigs.k8s.io/cluster-api/core/webhooks/admission"
	"sigs.k8s.io/cluster-api/util/cache"
)

// Fuzz unmarshals the input (YAML/JSON) into a v1beta2 MachineHealthCheck and runs the admission webhook's
// ValidateCreate and ValidateUpdate (the object against itself).
func Fuzz(data []byte) int {
	m := &clusterv1.MachineHealthCheck{}
	if err := yaml.Unmarshal(data, m); err != nil {
		return -1
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w := &admission.MachineHealthCheck{ProgramCache: cache.New[cel.ProgramEntry](ctx, time.Hour)}
	_, _ = w.ValidateCreate(ctx, m)
	_, _ = w.ValidateUpdate(ctx, m.DeepCopy(), m)
	return 0
}
