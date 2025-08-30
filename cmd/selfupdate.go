// SPDX-License-Identifier: Apache-2.0
// Copyright 2022 Authors of KubeDig

package cmd

import (
	"github.com/zfz-725/kubedig-client/selfupdate"
	"github.com/spf13/cobra"
)

// selfUpdateCmd represents the get command
var selfUpdateCmd = &cobra.Command{
	Use:   "selfupdate",
	Short: "selfupdate this cli tool",
	Long:  `selfupdate this cli tool for checking the latest release on the github`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := selfupdate.SelfUpdate(k8sClient); err != nil {
			return err
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(selfUpdateCmd)
}
