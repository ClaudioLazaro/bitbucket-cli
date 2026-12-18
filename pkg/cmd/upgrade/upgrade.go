// Package upgrade implements bk upgrade.
package upgrade

import (
	"fmt"
	"net/http"
	"os"
	"runtime"
	"time"

	"github.com/spf13/cobra"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/build"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/cmdutil"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/update"
)

// NewCmdUpgrade returns the upgrade command.
func NewCmdUpgrade(f *cmdutil.Factory) *cobra.Command {
	var check, force, verifySignature bool
	cmd := &cobra.Command{
		Use:   "upgrade",
		Short: "Upgrade bk to the latest release",
		Long:  "Check GitHub releases for a newer bk, verify the archive checksum, and replace the running binary. Use --check to only report availability.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			current := build.Version
			repo := os.Getenv("BK_RELEASE_REPO")
			if repo == "" {
				repo = update.DefaultRepo
			}
			apiURL := os.Getenv("BK_UPGRADE_API_URL")
			client := &http.Client{Timeout: 5 * time.Minute}
			release, latest, err := update.Check(ctx, client, update.Options{
				Repo:           repo,
				APIURL:         apiURL,
				CurrentVersion: current,
			})
			if err != nil {
				return fmt.Errorf("check for updates: %w", err)
			}
			newer := update.IsNewer(latest, current)
			if check {
				fmt.Fprintf(f.IO.Out, "Current version: %s\n", current)
				fmt.Fprintf(f.IO.Out, "Latest version:  %s\n", latest)
				if newer {
					fmt.Fprintf(f.IO.Out, "A new release is available: %s\n", release.TagName)
				} else {
					fmt.Fprintln(f.IO.Out, "bk is up to date.")
				}
				return nil
			}
			if !newer && !force {
				fmt.Fprintf(f.IO.Out, "bk is already up to date (version %s)\n", current)
				return nil
			}
			target := os.Getenv("BK_UPGRADE_TARGET")
			if target == "" {
				exe, err := os.Executable()
				if err != nil {
					return fmt.Errorf("determine bk executable: %w", err)
				}
				target = exe
			}
			if err := update.Apply(ctx, client, release, update.ApplyOptions{
				TargetPath:      target,
				GOOS:            runtime.GOOS,
				GOARCH:          runtime.GOARCH,
				Repo:            repo,
				VerifySignature: verifySignature,
				LogOut:          f.IO.ErrOut,
			}); err != nil {
				return err
			}
			fmt.Fprintf(f.IO.Out, "Upgraded bk from %s to %s\n", current, latest)
			return nil
		},
	}
	cmd.Flags().BoolVar(&check, "check", false, "Only report whether a newer release exists")
	cmd.Flags().BoolVar(&force, "force", false, "Reinstall even when already up to date")
	cmd.Flags().BoolVar(&verifySignature, "verify-signature", false, "Verify the cosign keyless signature of checksums.txt before installing (requires cosign)")
	return cmd
}
