// SPDX-License-Identifier: Apache-2.0
// Copyright 2021 Authors of KubeDig

package cmd

import (
	"github.com/spf13/cobra"
)

// vmCmd represents the vm command
var vmCmd = &cobra.Command{
	Use:   "vm",
	Short: "VM commands for non kubernetes/bare metal KubeDig",
	Long:  `VM commands for non kubernetes/bare metal KubeDig`,
}

// ========== //
// == Init == //
// ========== //

func init() {
	rootCmd.AddCommand(vmCmd)
}
