// Mayhem fuzz harness (go-fuzz style, built with go-fuzz-build -libfuzzer).
package fuzz

import (
	"context"
	"time"

	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/yaml"

	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	"sigs.k8s.io/cluster-api/core/reconcilers/machinehealthcheck/cel"
	"sigs.k8s.io/cluster-api/core/webhooks/admission"
	"sigs.k8s.io/cluster-api/util/cache"
)

// scheme is built once and only read afterwards.
var scheme = func() *runtime.Scheme {
	s := runtime.NewScheme()
	_ = clusterv1.AddToScheme(s)
	return s
}()

// Fuzz unmarshals the input (YAML/JSON) into a v1beta2 ClusterClass and runs the admission webhook's
// ValidateCreate and ValidateUpdate (the object against itself) against an API server with no Clusters.
func Fuzz(data []byte) int {
	cc := &clusterv1.ClusterClass{}
	if err := yaml.Unmarshal(data, cc); err != nil {
		return -1
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w := &admission.ClusterClass{
		Client:          fake.NewClientBuilder().WithScheme(scheme).Build(),
		MHCProgramCache: cache.New[cel.ProgramEntry](ctx, time.Hour),
	}
	_, _ = w.ValidateCreate(ctx, cc)
	_, _ = w.ValidateUpdate(ctx, cc.DeepCopy(), cc)
	return 0
}
