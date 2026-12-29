// Mayhem fuzz harness (go-fuzz style, built with go-fuzz-build -libfuzzer).
package fuzz

import (
	"context"
	"encoding/json"

	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/yaml"

	clusterv1beta1 "sigs.k8s.io/cluster-api/api/core/v1beta1"
	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	"sigs.k8s.io/cluster-api/core/webhooks/conversion"
)

func init() {
	// The conversion webhook is wired with a getter that resolves a GroupKind to the API version served by the
	// cluster's CRDs; a fixed v1beta2 answer stands in for the CRD lookup.
	conversion.SetAPIVersionGetter(func(_ context.Context, gk schema.GroupKind) (string, error) {
		return gk.Group + "/v1beta2", nil
	})
}

// Fuzz unmarshals the input (YAML/JSON) into a v1beta1 object chosen by its "kind" field (Cluster, ClusterClass,
// MachineDeployment, MachineSet, Machine, MachinePool, MachineHealthCheck) and converts it to the v1beta2 hub
// and back through the conversion webhook's functions. The v1beta1 object may carry the
// "cluster.x-k8s.io/conversion-data" annotation, which conversion restores from with
// util/conversion.UnmarshalData, so the annotation is attacker-controlled input too.
func Fuzz(data []byte) int {
	var tm struct {
		Kind string `json:"kind"`
	}
	if err := yaml.Unmarshal(data, &tm); err != nil {
		return -1
	}
	ctx := context.Background()
	switch tm.Kind {
	case "Cluster":
		src, hub := &clusterv1beta1.Cluster{}, &clusterv1.Cluster{}
		if json.Unmarshal(jsonOf(data), src) != nil {
			return -1
		}
		if conversion.ConvertClusterV1Beta1ToHub(ctx, src, hub) == nil {
			_ = conversion.ConvertClusterHubToV1Beta1(ctx, hub, &clusterv1beta1.Cluster{})
		}
	case "ClusterClass":
		src, hub := &clusterv1beta1.ClusterClass{}, &clusterv1.ClusterClass{}
		if json.Unmarshal(jsonOf(data), src) != nil {
			return -1
		}
		if conversion.ConvertClusterClassV1Beta1ToHub(ctx, src, hub) == nil {
			_ = conversion.ConvertClusterClassHubToV1Beta1(ctx, hub, &clusterv1beta1.ClusterClass{})
		}
	case "MachineDeployment":
		src, hub := &clusterv1beta1.MachineDeployment{}, &clusterv1.MachineDeployment{}
		if json.Unmarshal(jsonOf(data), src) != nil {
			return -1
		}
		if conversion.ConvertMachineDeploymentV1Beta1ToHub(ctx, src, hub) == nil {
			_ = conversion.ConvertMachineDeploymentHubToV1Beta1(ctx, hub, &clusterv1beta1.MachineDeployment{})
		}
	case "MachineSet":
		src, hub := &clusterv1beta1.MachineSet{}, &clusterv1.MachineSet{}
		if json.Unmarshal(jsonOf(data), src) != nil {
			return -1
		}
		if conversion.ConvertMachineSetV1Beta1ToHub(ctx, src, hub) == nil {
			_ = conversion.ConvertMachineSetHubToV1Beta1(ctx, hub, &clusterv1beta1.MachineSet{})
		}
	case "Machine":
		src, hub := &clusterv1beta1.Machine{}, &clusterv1.Machine{}
		if json.Unmarshal(jsonOf(data), src) != nil {
			return -1
		}
		if conversion.ConvertMachineV1Beta1ToHub(ctx, src, hub) == nil {
			_ = conversion.ConvertMachineHubToV1Beta1(ctx, hub, &clusterv1beta1.Machine{})
		}
	case "MachinePool":
		src, hub := &clusterv1beta1.MachinePool{}, &clusterv1.MachinePool{}
		if json.Unmarshal(jsonOf(data), src) != nil {
			return -1
		}
		if conversion.ConvertMachinePoolV1Beta1ToHub(ctx, src, hub) == nil {
			_ = conversion.ConvertMachinePoolHubToV1Beta1(ctx, hub, &clusterv1beta1.MachinePool{})
		}
	case "MachineHealthCheck":
		src, hub := &clusterv1beta1.MachineHealthCheck{}, &clusterv1.MachineHealthCheck{}
		if json.Unmarshal(jsonOf(data), src) != nil {
			return -1
		}
		if conversion.ConvertMachineHealthCheckV1Beta1ToHub(ctx, src, hub) == nil {
			_ = conversion.ConvertMachineHealthCheckHubToV1Beta1(ctx, hub, &clusterv1beta1.MachineHealthCheck{})
		}
	default:
		return -1
	}
	return 0
}

// jsonOf converts the YAML input to JSON; on a conversion error it returns the input unchanged, which then fails
// the caller's json.Unmarshal.
func jsonOf(data []byte) []byte {
	j, err := yaml.YAMLToJSON(data)
	if err != nil {
		return data
	}
	return j
}

