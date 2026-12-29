// Mayhem fuzz harness (go-fuzz style, built with go-fuzz-build -libfuzzer).
package fuzz

import (
	"context"

	"sigs.k8s.io/yaml"

	runtimev1 "sigs.k8s.io/cluster-api/api/runtime/v1beta2"
	"sigs.k8s.io/cluster-api/core/webhooks/admission"
)

// Fuzz unmarshals the input (YAML/JSON) into a v1beta2 ExtensionConfig and runs the admission webhook's
// Default, ValidateCreate and ValidateUpdate (the object against itself, then against a defaulted copy).
func Fuzz(data []byte) int {
	e := &runtimev1.ExtensionConfig{}
	if err := yaml.Unmarshal(data, e); err != nil {
		return -1
	}
	ctx := context.Background()
	w := &admission.ExtensionConfig{}
	_, _ = w.ValidateCreate(ctx, e)
	_, _ = w.ValidateUpdate(ctx, e.DeepCopy(), e)
	d := e.DeepCopy()
	if err := w.Default(ctx, d); err == nil {
		_, _ = w.ValidateUpdate(ctx, e, d)
	}
	return 0
}
