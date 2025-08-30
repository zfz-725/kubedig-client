// SPDX-License-Identifier: Apache-2.0
// Copyright 2021 Authors of KubeDig

package install

import (
	ksp "github.com/zfz-725/KubeDig/pkg/KubeDigController/crd"
	apiextensions "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
)

var kspName = "kubedigpolicies.security.kubedig.com"
var hspName = "kubedighostpolicies.security.kubedig.com"
var cspName = "kubedigclusterpolicies.security.kubedig.com"
var kocName = "kubedigconfigs.operator.kubedig.com"

// CreateCustomResourceDefinition creates the CRD and add it into Kubernetes.
func CreateCustomResourceDefinition(crdName string) apiextensions.CustomResourceDefinition {
	var crd apiextensions.CustomResourceDefinition
	switch crdName {
	case kspName:
		crd = ksp.GetKspCRD()
	case hspName:
		crd = ksp.GetHspCRD()
	}

	return crd
}
