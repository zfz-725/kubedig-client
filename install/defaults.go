// SPDX-License-Identifier: Apache-2.0
// Copyright 2021 Authors of KubeDig

package install

var kubedig = "kubedig"

var serviceAccountName = kubedig
var operatorServiceAccountName = "kubedig-operator"
var KubeDigOperatorClusterRoleName = "kubedig-operator-clusterrole"
var KubeDigOperatorManageClusterRoleName = "kubedig-operator-manage-kubedig-clusterrole"
var KubeDigOperatorManageControllerClusterRoleName = "kubedig-operator-manage-controller-clusterrole"
var KubeDigClusterRoleName = "kubedig-clusterrole"
var RelayClusterRoleName = "kubedig-relay-clusterrole"
var KubeDigControllerClusterRoleName = "kubedig-controller-clusterrole"
var KubeDigSnitchClusterRoleName = "kubedig-snitch"
var KubeDigControllerProxyClusterRoleName = "kubedig-controller-proxy-role"

var KubeDigSnitchClusterroleBindingName = "kubedig-snitch-binding"
var RelayClusterRoleBindingName = "kubedig-relay-clusterrolebinding"
var KubeDigControllerProxyClusterRoleBindingName = "kubedig-controller-proxy-rolebinding"
var KubeDigControllerClusterRoleBindingName = "kubedig-controller-clusterrolebinding"
var KubeDigClusterRoleBindingName = "kubedig-clusterrolebinding"
var KubeDigOperatorManageControllerClusterRoleBindingName = "kubedig-operator-manage-controller-clusterrole-binding"
var KubeDigOperatorManageClusterRoleBindingName = "kubedig-operator-manage-kubedig-clusterrole-binding"
var KubeDigOperatorClusterRoleBindingName = "kubedig-operator-clusterrole-binding"

var relayServiceName = kubedig
var relayDeploymentName = "kubedig-relay"
var policyManagerServiceName = "kubedig-policy-manager-metrics-service"
var policyManagerDeploymentName = "kubedig-policy-manager"
var hostPolicyManagerServiceName = "kubedig-host-policy-manager-metrics-service"
var hostPolicyManagerDeploymentName = "kubedig-host-policy-manager"
