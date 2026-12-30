// Copyright (c) 2026 Gizzahub
// SPDX-License-Identifier: MIT

package osenv

import (
	"errors"
	"fmt"
	"strings"

	"github.com/gizzahub/gzh-cli-core/cli"
	"github.com/gizzahub/gzh-cli-os-env/pkg/system"
	"github.com/spf13/cobra"
)

func newSystemCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "system",
		Short: "System settings (hosts, locale, timezone)",
	}
	cmd.AddCommand(newSystemHostsCmd(), newSystemLocaleCmd(), newSystemTimezoneCmd())
	cli.DeclareTextOutput(cmd)
	return cmd
}

func newSystemHostsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "hosts",
		Short: "List system hosts file entries (read-only)",
		Long: `List entries from the platform hosts file.

Path: /etc/hosts on Unix; %SystemRoot%\System32\drivers\etc\hosts on Windows.
This command is read-only; adding or removing hosts requires elevated privileges
and is not supported here.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			path := system.DefaultHostsPath()
			entries, err := system.GetHosts(path)
			if err != nil {
				return fmt.Errorf("read hosts %s: %w", path, err)
			}
			w := cmd.OutOrStdout()
			for _, e := range entries {
				if _, err := fmt.Fprintf(w, "%s\t%s\n", e.IP, strings.Join(e.Names, " ")); err != nil {
					return err
				}
			}
			return nil
		},
	}
	cli.DeclareTextOutput(cmd)
	return cmd
}

func newSystemLocaleCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "locale",
		Short: "Show the current locale",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			loc, err := system.GetLocale(cmd.Context())
			if err != nil {
				if errors.Is(err, system.ErrLocaleUnsupported) {
					return fmt.Errorf("locale is not supported on this platform yet")
				}
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), loc)
			return err
		},
	}
	cli.DeclareTextOutput(cmd)
	return cmd
}

func newSystemTimezoneCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "timezone",
		Short: "Show the current timezone",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			tz, err := system.GetTimezone(cmd.Context())
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), tz)
			return err
		},
	}
	cli.DeclareTextOutput(cmd)
	return cmd
}
