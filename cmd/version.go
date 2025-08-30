// SPDX-License-Identifier: Apache-2.0
// Copyright 2021 Authors of KubeDig

package cmd

import (
	"github.com/zfz-725/kubedig-client/version"
	"github.com/spf13/cobra"
)

// versionCmd represents the get command
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Display version information",
	Long:  `Display version information`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := version.PrintVersion(k8sClient); err != nil {
			return err
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
