// SPDX-License-Identifier: Apache-2.0
// Copyright 2021 Authors of KubeDig
package cmd

import (
	"fmt"

	"github.com/zfz-725/kubedig-client/install"
	"github.com/zfz-725/kubedig-client/utils"
	"github.com/spf13/cobra"
)

var installOptions install.Options
var vmMode string

var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Install KubeDig",
	Long: `Install KubeDig in either Kubernetes or non‑Kubernetes mode.

This command bootstraps KubeDig in your environment by deploying all necessary components
and configuring them according to the options you specify. It supports two primary modes:

  • Kubernetes mode (default)
    – Deploys the KubeDig Operator, Controller, Relay Server, and DaemonSets
      into the target cluster.
    – Honors flags like --namespace, --image, --tag, --operator-image, --controller-image,
      --relay-image, and visibility/audit/block posture settings.
    – Use --legacy to invoke the legacy installer path for clusters that don’t support
      Operator‑based installation.

  • Non‑Kubernetes mode (--nonk8s)
    – Installs KubeDig as a standalone service on a host or VM.
    – Automatically selects Docker or systemd VM mode based on host capabilities,
      or force a mode with --vm-mode (docker|systemd).
    – Supports secure container monitoring, host‑audit/host‑block posture, and
      telemetry visibility flags just like Kubernetes mode.

Examples:
  # Install with default settings into namespace "kubedig"
  kdig install

  # Use a specific image tag and enable only network telemetry
  kdig install --tag v1.6.0 --viz network

  # Legacy installer for clusters without Operator support
  kdig install --legacy

  # Non‑Krnetes install using Docker mode
  kdig install --nonk8s --vm-mode docker

For more details on each flag, run:
  kdig install --help
`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if !installOptions.NonK8s {
			if installOptions.Legacy {
				if err := installOptions.Env.CheckAndSetValidEnvironmentOption(cmd.Flag("env").Value.String()); err != nil {
					return fmt.Errorf("error in checking environment option: %v", err)
				}
				if err := install.K8sLegacyInstaller(k8sClient, installOptions); err != nil {
					return fmt.Errorf("error installing kubedig in legacy mode: %v", err)
				}
			} else {
				if err := install.K8sInstaller(k8sClient, installOptions); err != nil {
					return fmt.Errorf("error installing kubedig: %v", err)
				}
			}

		} else {
			var cfg install.KubeDigConfig
			_, err := cfg.ValidateEnv()
			installOptions.VmMode = utils.VMMode(vmMode)
			if installOptions.VmMode == "" {
				if err == nil {
					installOptions.VmMode = utils.VMMode_Docker
				} else {
					fmt.Printf("\n⚠️\tWarning: Docker requirements did not match:\n%s.\nFalling back to systemd mode for installation.\n", err.Error())
					installOptions.SecureContainers = false
					installOptions.VmMode = utils.VMMode_Systemd
				}
			} else if installOptions.VmMode == utils.VMMode_Docker && err != nil {
				// docker mode specified explicitly but requirements didn't match
				fmt.Printf("\n⚠️\tFailed to validate environment: %s", err.Error())
				return err
			} else if installOptions.VmMode == utils.VMMode_Systemd && err != nil {
				installOptions.SecureContainers = false
			}
			fmt.Println("ℹ️\tInstalling KubeDig in non-Kubernetes environment")
			config, err := install.SetKAConfig(&installOptions)
			if err != nil {
				return fmt.Errorf("\n⚠️\terror setting KubeDig config: %v", err)
			}
			switch installOptions.VmMode {
			case utils.VMMode_Docker:
				err = config.DeployKAdocker()
				if err != nil {
					return fmt.Errorf("\n⚠️\terror installing KubeDig in docker: %v", err)
				}

			case utils.VMMode_Systemd:
				err = config.DeployKASystemd()
				if err != nil {
					return fmt.Errorf("\n⚠️\terror installing KubeDig in systemd: %v", err)
				}

			}
		}

		return nil
	},
}

func markDeprecated(cmd *cobra.Command, flag, message string) {
	if err := cmd.Flags().MarkDeprecated(flag, message); err != nil {
		fmt.Printf("Error marking '%s' as deprecated: %v\n", flag, err)
	}
}

func init() {
	rootCmd.AddCommand(installCmd)
	//these flags should only be availabe only for mode k8s
	installCmd.Flags().StringVarP(&installOptions.Namespace, "namespace", "n", "kubedig", "Namespace for resources")
	// Leaving defaults empty here because the KubeDig systemd installation uses the 'kubedig/kubedig-systemd' repo,
	// whereas the regular (Docker/K8s) installation uses the 'kubedig/kubedig' repo.
	installCmd.Flags().StringVarP(&installOptions.KubedigImage, "image", "i", "", "Kubedig daemonset image to use")
	installCmd.Flags().StringVarP(&installOptions.InitImage, "init-image", "", "", "Kubedig daemonset init container image to use")
	installCmd.Flags().StringVarP(&installOptions.OperatorImage, "operator-image", "", "kubedig/kubedig-operator:stable", "Kubedig operator container image to use")
	installCmd.Flags().StringVarP(&installOptions.ControllerImage, "controller-image", "", "kubedig/kubedig-controller:stable", "Kubedig controller image to use")
	installCmd.Flags().StringVarP(&installOptions.RelayImage, "relay-image", "", "kubedig/kubedig-relay-server:stable", "Kubedig relay image to use")
	installCmd.Flags().StringVarP(&installOptions.KubeDigTag, "tag", "t", "", "Change image tag/version for default kubedig images (This will overwrite the tags provided in --image/--init-image)")
	installCmd.Flags().StringVarP(&installOptions.KubeDigRelayTag, "relay-tag", "", "", "Change image tag/version for default kubedig-relay image (This will overwrite the tag provided in --relay-image)")
	installCmd.Flags().StringVarP(&installOptions.KubeDigControllerTag, "controller-tag", "", "", "Change image tag/version for default kubedig-controller image (This will overwrite the tag provided in --controller-image)")
	installCmd.Flags().StringVarP(&installOptions.KubeDigOperatorTag, "operator-tag", "", "", "Change image tag/version for default kubedig-operator image (This will overwrite the tag provided in --operator-image)")
	installCmd.Flags().StringVarP(&installOptions.Audit, "audit", "a", "", "Kubedig Audit Posture Context [all,file,network,capabilities]")
	installCmd.Flags().StringVarP(&installOptions.Block, "block", "b", "", "Kubedig Block Posture Context [all,file,network,capabilities]")
	installCmd.Flags().StringVar(&installOptions.HostAudit, "host-audit", "", "Kubedig Host Audit Posture Context [all,file,network,capabilities]")
	installCmd.Flags().StringVar(&installOptions.HostBlock, "host-block", "", "Kubedig Host block Posture Context [all,file,network,capabilities]")
	installCmd.Flags().StringVarP(&installOptions.Visibility, "viz", "", "", "Kubedig Telemetry Visibility [process,file,network,none]")
	installCmd.Flags().StringVar(&installOptions.HostVisibility, "host-viz", "", "Kubedig Host Telemetry Visibility [process,file,network,none]")
	installCmd.Flags().BoolVar(&installOptions.Save, "save", false, "Save KubeDig Manifest ")
	installCmd.Flags().BoolVar(&installOptions.Verify, "verify", true, "Verify whether all KubeDig resources are created, running and also probes whether KubeDig has armored the cluster or not")
	installCmd.Flags().BoolVar(&installOptions.Local, "local", false, "Use Local KubeDig Images (sets ImagePullPolicy to 'IfNotPresent') ")
	installCmd.Flags().StringVarP(&installOptions.ImageRegistry, "registry", "r", "", "Image registry to use to pull the images")
	installCmd.Flags().BoolVar(&installOptions.Legacy, "legacy", false, "Installs kubedig in legacy mode if set to true")
	installCmd.Flags().BoolVar(&installOptions.SkipDeploy, "skip-deploy", false, "Saves kubedig operator CR manifest rather than deploying it")
	installCmd.Flags().BoolVar(&installOptions.PreserveUpstream, "preserve-upstream", true, "Do not override the image registry when using -r flag, prefix only")
	installCmd.Flags().StringVarP(&installOptions.Env.Environment, "env", "e", "", "Supported KubeDig Environment [k0s,k3s,microK8s,minikube,gke,bottlerocket,eks,docker,oke,generic]")

	installCmd.MarkFlagsMutuallyExclusive("verify", "save")

	installCmd.Flags().BoolVar(&installOptions.AlertThrottling, "alertThrottling", true, "Enable/Disable Alert Throttling, by default it's enabled")
	installCmd.Flags().IntVar(&installOptions.MaxAlertPerSec, "maxAlertPerSec", 10, "Maximum number of alerts required to trigger alert throttling")
	installCmd.Flags().IntVar(&installOptions.ThrottleSec, "throttleSec", 30, "Time window(in sec) for which there will be no alerts genrated after alert throttling is triggered")
	installCmd.Flags().BoolVar(&installOptions.AnnotateExisting, "annotateExisting", false, "when true kubedig-controller restarts and annotates existing resources, with required annotations")

	// ============ Flags for non-k8s mode ==============
	installCmd.Flags().BoolVar(&installOptions.NonK8s, "nonk8s", false, "Set it to true to install kubedig on unorchesrated environment")
	installCmd.Flags().StringVar(&vmMode, "vm-mode", "", "docker or systmed")
	installCmd.Flags().StringVar(&installOptions.ImagePullPolicy, "image-pull-policy", "always", "image pull policy to use. Either of: missing | never | always")
	installCmd.Flags().BoolVar(&installOptions.SecureContainers, "secure-containers", true, "to monitor containers")
	markDeprecated(installCmd, "env", "Only relevant when using legacy")
	markDeprecated(installCmd, "legacy", "KubeDig now utilizes operator-based installation. This command may not set up KubeDig in the intended way.")

}
