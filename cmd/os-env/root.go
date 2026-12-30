// Copyright (c) 2026 Gizzahub
// SPDX-License-Identifier: MIT

// Package osenv provides the os-env command tree for managing OS and desktop
// environment settings. NewRootCmd builds the standalone command.
// Parent CLIs use NewEmbeddedCmd.
package osenv

import (
	"github.com/gizzahub/gzh-cli-core/cli"
	"github.com/spf13/cobra"
)

// NewRootCmd creates the root command for OS / desktop environment management.
func NewRootCmd() *cobra.Command {
	cmd := NewEmbeddedCmd()
	var diagnostics cli.GlobalFlags
	cli.AddGlobalV2Flags(cmd, &diagnostics)
	return cmd
}

// NewEmbeddedCmd inherits the host command’s diagnostics.
func NewEmbeddedCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "os-env",
		Short: "Manage OS and desktop environment configurations",
		Long: `Manage desktop environment and OS-level settings across platforms.

Provides unified management of:
- Desktop environments (KDE Plasma, GNOME, macOS, Windows)
- Power & battery
- System settings (hosts, locale, timezone, paths)
- Input devices (keyboard, mouse, touchpad)
- Display settings

Examples:
  # Detect the current desktop environment
  os-env detect`,
		SilenceUsage: true,
	}

	cmd.AddCommand(newDetectCmd())
	cmd.AddCommand(newPowerCmd())
	cmd.AddCommand(newSystemCmd())
	cmd.AddCommand(newDisplayCmd())
	cmd.AddCommand(newShortcutsCmd())
	cmd.AddCommand(newInputCmd())
	cmd.AddCommand(newBackupCmd())
	cmd.AddCommand(newSyncCmd())

	cli.DeclareTextOutput(cmd)
	return cmd
}
