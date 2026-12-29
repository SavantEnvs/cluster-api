// Mayhem fuzz harness (go-fuzz style, built with go-fuzz-build -libfuzzer).
package fuzz

import (
	"bytes"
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

// Fuzz splits the input on a "\n---\n" YAML document separator: document 0 is the Cluster the webhook validates
// (ValidateCreate, then ValidateUpdate of the object against itself); the optional document 1 is a ClusterClass
// that exists in the API server (a fake client), which is what a topology Cluster's webhook looks up.
func Fuzz(data []byte) int {
	docs := bytes.SplitN(data, []byte("\n---\n"), 2)
	cluster := &clusterv1.Cluster{}
	if err := yaml.Unmarshal(docs[0], cluster); err != nil {
		return -1
	}
	b := fake.NewClientBuilder().WithScheme(scheme)
	if len(docs) == 2 {
		cc := &clusterv1.ClusterClass{}
		if err := yaml.Unmarshal(docs[1], cc); err != nil || cc.Name == "" {
			return -1
		}
		b = b.WithObjects(cc)
	}
	// A fresh cache per input keeps results independent of earlier inputs.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w := &admission.Cluster{Client: b.Build(), MHCProgramCache: cache.New[cel.ProgramEntry](ctx, time.Hour)}
	_, _ = w.ValidateCreate(ctx, cluster)
	_, _ = w.ValidateUpdate(ctx, cluster.DeepCopy(), cluster)
	return 0
}
