// Mayhem fuzz harness (go-fuzz style, built with go-fuzz-build -libfuzzer).
package fuzz

import (
	"bytes"

	bootstrapv1 "sigs.k8s.io/cluster-api/api/bootstrap/kubeadm/v1beta2"
	"sigs.k8s.io/cluster-api/bootstrap/kubeadm/pkg/cloudinit"
	"sigs.k8s.io/cluster-api/bootstrap/kubeadm/pkg/ignition"
)

// Fuzz splits the input on NUL into exactly 8 fields and renders the control-plane init and join user data, as
// cloud-init and as Ignition: 0 ClusterConfiguration, 1 InitConfiguration, 2 JoinConfiguration, 3 bootstrap
// token, 4 pre-kubeadm command, 5 post-kubeadm command, 6/7 path and content of a user file. All eight are
// required (the kubeadm bootstrap controller always supplies the configurations and the token; the rest may be
// empty). The certificate bundle is empty, as for an externally provided PKI.
func Fuzz(data []byte) int {
	f := bytes.Split(data, []byte{0})
	if len(f) != 8 {
		return -1
	}
	base := func() cloudinit.BaseUserData {
		return cloudinit.BaseUserData{
			PreKubeadmCommands:  []string{string(f[4])},
			PostKubeadmCommands: []string{string(f[5])},
			WriteFiles:          []bootstrapv1.File{{Path: string(f[6]), Content: string(f[7]), Owner: "root:root", Permissions: "0644"}},
		}
	}
	initIn := func() *cloudinit.ControlPlaneInput {
		return &cloudinit.ControlPlaneInput{BaseUserData: base(), ClusterConfiguration: string(f[0]), InitConfiguration: string(f[1])}
	}
	joinIn := func() *cloudinit.ControlPlaneJoinInput {
		return &cloudinit.ControlPlaneJoinInput{BaseUserData: base(), JoinConfiguration: string(f[2]), BootstrapToken: string(f[3])}
	}
	_, e1 := cloudinit.NewInitControlPlane(initIn())
	_, e2 := cloudinit.NewJoinControlPlane(joinIn())
	_, _, e3 := ignition.NewInitControlPlane(&ignition.ControlPlaneInput{ControlPlaneInput: initIn()})
	_, _, e4 := ignition.NewJoinControlPlane(&ignition.ControlPlaneJoinInput{ControlPlaneJoinInput: joinIn()})
	if e1 != nil && e2 != nil && e3 != nil && e4 != nil {
		return -1
	}
	return 0
}
