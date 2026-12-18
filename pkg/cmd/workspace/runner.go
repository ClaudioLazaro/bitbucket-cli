package workspace

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/bitbucket"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/cmdutil"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/tableprinter"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/text"
)

func newCmdRunner(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "runner",
		Short: "Manage workspace-level Pipelines runners",
	}
	cmd.AddCommand(newCmdRunnerList(f), newCmdRunnerGet(f), newCmdRunnerCreate(f), newCmdRunnerUpdate(f), newCmdRunnerDelete(f))
	return cmd
}

func newCmdRunnerList(f *cmdutil.Factory) *cobra.Command {
	var workspaceFlag string
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List workspace runners",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := f.App()
			if err != nil {
				return err
			}
			ws, err := app.ResolveWorkspace(cmd.Context(), workspaceFlag)
			if err != nil {
				return err
			}
			runners, err := app.Client.ListRunners(cmd.Context(), ws, "", true, limit)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, runners)
			}
			if len(runners) == 0 {
				fmt.Fprintln(app.IO.Out, "No runners found.")
				return nil
			}
			t := tableprinter.New(app.IO).Header("UUID", "NAME", "STATUS", "LABELS", "UPDATED")
			for _, runner := range runners {
				status := ""
				if runner.State != nil {
					status = runner.State.Status
				}
				t.AddRow(runner.UUID, runner.Name, status, strings.Join(runner.Labels, ","), text.RelativeTime(runner.UpdatedOn))
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.PipelineRunner{})...)
	cmd.Flags().StringVarP(&workspaceFlag, "workspace", "w", "", "Workspace slug")
	cmd.Flags().IntVarP(&limit, "limit", "L", 30, "Maximum number of runners (0 for all)")
	_ = cmd.RegisterFlagCompletionFunc("workspace", cmdutil.CompleteWorkspaces(f))
	return cmd
}

func newCmdRunnerGet(f *cmdutil.Factory) *cobra.Command {
	var workspaceFlag string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "get UUID",
		Short: "Show a workspace runner",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := f.App()
			if err != nil {
				return err
			}
			ws, err := app.ResolveWorkspace(cmd.Context(), workspaceFlag)
			if err != nil {
				return err
			}
			runner, err := app.Client.GetRunner(cmd.Context(), ws, "", args[0], true)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, runner)
			}
			status := ""
			if runner.State != nil {
				status = runner.State.Status
			}
			fmt.Fprintf(app.IO.Out, "%s (%s)\nStatus: %s\nLabels: %s\n", runner.Name, runner.UUID, status, strings.Join(runner.Labels, ", "))
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.PipelineRunner{})...)
	cmd.Flags().StringVarP(&workspaceFlag, "workspace", "w", "", "Workspace slug")
	_ = cmd.RegisterFlagCompletionFunc("workspace", cmdutil.CompleteWorkspaces(f))
	return cmd
}

func newCmdRunnerCreate(f *cmdutil.Factory) *cobra.Command {
	var workspaceFlag, name, runnerUUID string
	var labels []string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a workspace runner",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := f.App()
			if err != nil {
				return err
			}
			ws, err := app.ResolveWorkspace(cmd.Context(), workspaceFlag)
			if err != nil {
				return err
			}
			runner, err := app.Client.CreateRunner(cmd.Context(), ws, "", name, runnerUUID, labels, true)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, runner)
			}
			fmt.Fprintf(app.IO.Out, "Created runner %s (%s)\n", runner.Name, runner.UUID)
			if runner.OAuthClient != nil {
				fmt.Fprintf(app.IO.Out, "OAuth client ID: %s\n", runner.OAuthClient.ID)
				if runner.OAuthClient.Secret != "" {
					fmt.Fprintf(app.IO.Out, "OAuth client secret: %s (shown once)\n", runner.OAuthClient.Secret)
				}
			}
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.PipelineRunner{})...)
	cmd.Flags().StringVarP(&workspaceFlag, "workspace", "w", "", "Workspace slug")
	cmd.Flags().StringVar(&name, "name", "", "Runner name")
	cmd.Flags().StringVar(&runnerUUID, "uuid", "", "Optional runner UUID")
	cmd.Flags().StringArrayVar(&labels, "label", nil, "Runner label (repeatable)")
	_ = cmd.MarkFlagRequired("name")
	_ = cmd.RegisterFlagCompletionFunc("workspace", cmdutil.CompleteWorkspaces(f))
	return cmd
}

func newCmdRunnerUpdate(f *cmdutil.Factory) *cobra.Command {
	var workspaceFlag, name string
	var labels []string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "update UUID",
		Short: "Update a workspace runner",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := f.App()
			if err != nil {
				return err
			}
			ws, err := app.ResolveWorkspace(cmd.Context(), workspaceFlag)
			if err != nil {
				return err
			}
			if name == "" && !cmd.Flags().Changed("label") {
				return fmt.Errorf("nothing to update: pass --name or --label")
			}
			var labelArg []string
			if cmd.Flags().Changed("label") {
				labelArg = labels
				if labelArg == nil {
					labelArg = []string{}
				}
			}
			runner, err := app.Client.UpdateRunner(cmd.Context(), ws, "", args[0], name, labelArg, true)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, runner)
			}
			fmt.Fprintf(app.IO.Out, "Updated runner %s\n", args[0])
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.PipelineRunner{})...)
	cmd.Flags().StringVarP(&workspaceFlag, "workspace", "w", "", "Workspace slug")
	cmd.Flags().StringVar(&name, "name", "", "New runner name")
	cmd.Flags().StringArrayVar(&labels, "label", nil, "Replace labels (repeatable)")
	_ = cmd.RegisterFlagCompletionFunc("workspace", cmdutil.CompleteWorkspaces(f))
	return cmd
}

func newCmdRunnerDelete(f *cmdutil.Factory) *cobra.Command {
	var workspaceFlag string
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete UUID",
		Short: "Delete a workspace runner",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := f.App()
			if err != nil {
				return err
			}
			ws, err := app.ResolveWorkspace(cmd.Context(), workspaceFlag)
			if err != nil {
				return err
			}
			if err := app.Confirm(fmt.Sprintf("Delete runner %s?", args[0]), yes); err != nil {
				return err
			}
			if err := app.Client.DeleteRunner(cmd.Context(), ws, "", args[0], true); err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Deleted runner %s\n", args[0])
			return nil
		},
	}
	cmd.Flags().StringVarP(&workspaceFlag, "workspace", "w", "", "Workspace slug")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Confirm deletion")
	_ = cmd.RegisterFlagCompletionFunc("workspace", cmdutil.CompleteWorkspaces(f))
	return cmd
}
