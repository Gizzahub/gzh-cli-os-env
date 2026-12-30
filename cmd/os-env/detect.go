// Copyright (c) 2026 Gizzahub
// SPDX-License-Identifier: MIT

package osenv

import (
	"fmt"

	"github.com/gizzahub/gzh-cli-core/cli"
	"github.com/gizzahub/gzh-cli-os-env/pkg/detector"
	"github.com/spf13/cobra"
)

func newDetectCmd() *cobra.Command {
	var output cli.OutputV2Flags
	cmd := &cobra.Command{
		Use:   "detect",
		Short: "Detect the current OS and desktop environment",
		Long: `Detect and print the current operating system and desktop environment
(KDE Plasma, GNOME, macOS, or Windows).`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			options, err := output.Resolve()
			if err != nil {
				return err
			}
			info, err := detector.Detect()
			if err != nil {
				return err
			}
			if options.Format != "text" {
				return cli.NewOutput().SetWriter(cmd.OutOrStdout()).SetOptions(options).Print(map[string]any{"os": info.OS, "desktop": info.Desktop})
			}
			if _, err := fmt.Fprintf(cmd.OutOrStdout(), "OS:       %s\n", info.OS); err != nil {
				return err
			}
			if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Desktop:  %s\n", info.Desktop); err != nil {
				return err
			}
			return nil
		},
	}
	cli.AddOutputV2Flags(cmd, &output)
	return cmd
}
