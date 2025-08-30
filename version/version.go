// SPDX-License-Identifier: Apache-2.0
// Copyright 2021 Authors of KubeDig

// Package version checks the current CLI version and if there's a need to update it
package version

import (
	"context"
	"fmt"
	"runtime"

	"github.com/fatih/color"
	"github.com/zfz-725/kubedig-client/k8s"
	"github.com/zfz-725/kubedig-client/selfupdate"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// PrintVersion handler for kdig version
func PrintVersion(c *k8s.Client) error {
	fmt.Printf("kdig version %s %s/%s BuildDate=%s\n", selfupdate.GitSummary, runtime.GOOS, runtime.GOARCH, selfupdate.BuildDate)
	latest, latestVer := selfupdate.IsLatest(selfupdate.GitSummary)
	if !latest {
		color.HiMagenta("update available version " + latestVer)
		color.HiMagenta("use [kdig selfupdate] to update to latest")
	}
	kubedigVersion, err := getKubeDigVersion(c)
	if err != nil {
		return nil
	}
	if kubedigVersion == "" {
		fmt.Printf("kubedig not running\n")
		return nil
	}
	fmt.Printf("kubedig image (running) version %s\n", kubedigVersion)
	return nil
}

func getKubeDigVersion(c *k8s.Client) (string, error) {
	pods, err := c.K8sClientset.CoreV1().Pods("").List(context.Background(), metav1.ListOptions{LabelSelector: "kubedig-app=kubedig"})
	if err != nil {
		return "", err
	}
	if len(pods.Items) > 0 {
		image := pods.Items[0].Spec.Containers[0].Image
		return image, nil
	}
	return "", nil
}
