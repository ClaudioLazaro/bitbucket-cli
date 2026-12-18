// Package commit implements commit-related commands such as build statuses.
package commit

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/bitbucket"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/cmdutil"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/tableprinter"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/text"
)

// NewCmdCommit returns the commit command group.
func NewCmdCommit(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "commit",
		Short: "Work with commits and commit statuses",
	}
	cmd.AddCommand(
		newCmdList(f),
		newCmdView(f),
		newCmdStatus(f),
		newCmdReport(f),
		newCmdAnnotation(f),
		newCmdComment(f),
	)
	return cmd
}

func newCmdStatus(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Manage build statuses for a commit",
	}
	cmd.AddCommand(newCmdStatusList(f), newCmdStatusCreate(f))
	return cmd
}

func newCmdStatusList(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "list COMMIT",
		Short: "List build statuses for a commit",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			app, err := f.App()
			if err != nil {
				return err
			}
			ref, err := app.ResolveRepo(ctx, repoFlag)
			if err != nil {
				return err
			}
			statuses, err := app.Client.ListCommitStatuses(ctx, ref.Owner, ref.Slug, args[0], limit)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, statuses)
			}
			if len(statuses) == 0 {
				fmt.Fprintln(app.IO.Out, "No statuses reported.")
				return nil
			}
			t := tableprinter.New(app.IO).Header("KEY", "STATE", "NAME", "DESCRIPTION", "URL")
			for _, status := range statuses {
				t.AddRow(status.Key, status.State, status.Name, text.Truncate(status.Description, 40), status.URL)
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Status{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().IntVarP(&limit, "limit", "L", 100, "Maximum number of statuses (0 for all)")
	return cmd
}

func newCmdStatusCreate(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, key, state, targetURL, name, description string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "create COMMIT",
		Short: "Create a build status for a commit",
		Long:  "Report a build status for a commit. Valid states: SUCCESSFUL, FAILED, INPROGRESS, STOPPED.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			app, err := f.App()
			if err != nil {
				return err
			}
			ref, err := app.ResolveRepo(ctx, repoFlag)
			if err != nil {
				return err
			}
			normalizedState := strings.ToUpper(strings.TrimSpace(state))
			switch normalizedState {
			case "SUCCESSFUL", "FAILED", "INPROGRESS", "STOPPED":
			default:
				return fmt.Errorf("invalid --state %q: use SUCCESSFUL, FAILED, INPROGRESS, or STOPPED", state)
			}
			status, err := app.Client.CreateCommitStatus(ctx, ref.Owner, ref.Slug, args[0], bitbucket.CreateCommitStatusInput{
				Key:         key,
				State:       normalizedState,
				URL:         targetURL,
				Name:        name,
				Description: description,
			})
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, status)
			}
			fmt.Fprintf(app.IO.Out, "Reported status %s (%s)\n", status.Key, status.State)
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Status{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVar(&key, "key", "", "Unique status key")
	cmd.Flags().StringVar(&state, "state", "", "Status state: SUCCESSFUL, FAILED, INPROGRESS, STOPPED")
	cmd.Flags().StringVar(&targetURL, "url", "", "URL with details")
	cmd.Flags().StringVar(&name, "name", "", "Status name")
	cmd.Flags().StringVar(&description, "description", "", "Status description")
	_ = cmd.MarkFlagRequired("key")
	_ = cmd.MarkFlagRequired("state")
	return cmd
}
