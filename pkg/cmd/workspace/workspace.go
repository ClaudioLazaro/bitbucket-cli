// Package workspace implements bk workspace commands.
package workspace

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/bitbucket"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/cmdutil"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/tableprinter"
)

// NewCmdWorkspace returns the workspace command group.
func NewCmdWorkspace(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "workspace",
		Short: "Work with Bitbucket workspaces",
		Long:  "List workspaces, view one workspace, inspect its members, and list its projects.",
	}
	cmd.AddCommand(newCmdList(f), newCmdView(f), newCmdMembers(f), newCmdProject(f), newCmdVariable(f), newCmdOIDC(f), newCmdRunner(f))
	return cmd
}

func newCmdList(f *cmdutil.Factory) *cobra.Command {
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List workspaces",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := f.App()
			if err != nil {
				return err
			}
			workspaces, err := app.Client.ListWorkspaces(cmd.Context(), limit)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, workspaces)
			}
			if len(workspaces) == 0 {
				fmt.Fprintln(app.IO.Out, "No workspaces found.")
				return nil
			}
			t := tableprinter.New(app.IO).Header("SLUG", "NAME", "PRIVATE", "PERSONAL")
			for _, workspace := range workspaces {
				t.AddRow(workspace.Slug, workspace.Name, strconv.FormatBool(workspace.IsPrivate), strconv.FormatBool(workspace.IsPersonal))
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Workspace{})...)
	cmd.Flags().IntVarP(&limit, "limit", "L", 30, "Maximum number of workspaces (0 for all)")
	return cmd
}

func newCmdView(f *cmdutil.Factory) *cobra.Command {
	var workspace, workspaceFlag string
	var web bool
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:               "view [SLUG]",
		Short:             "View a workspace",
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: cmdutil.CompleteWorkspaces(f),
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := f.App()
			if err != nil {
				return err
			}
			if len(args) > 0 {
				workspace = args[0]
			}
			if workspace == "" {
				workspace = workspaceFlag
			}
			slug, err := app.ResolveWorkspace(cmd.Context(), workspace)
			if err != nil {
				return err
			}
			ws, err := app.Client.GetWorkspace(cmd.Context(), slug)
			if err != nil {
				return err
			}
			if web {
				return app.OpenBrowser(fmt.Sprintf("https://bitbucket.org/%s/", ws.Slug))
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, ws)
			}
			cs := app.IO.ColorScheme()
			fmt.Fprintln(app.IO.Out, cs.Bold(ws.Name))
			fmt.Fprintf(app.IO.Out, "Slug:    %s\n", ws.Slug)
			fmt.Fprintf(app.IO.Out, "UUID:    %s\n", ws.UUID)
			fmt.Fprintf(app.IO.Out, "Private: %t\n", ws.IsPrivate)
			fmt.Fprintf(app.IO.Out, "URL:     https://bitbucket.org/%s/\n", ws.Slug)
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Workspace{})...)
	cmd.Flags().StringVar(&workspaceFlag, "workspace", "", "Workspace slug")
	_ = cmd.RegisterFlagCompletionFunc("workspace", cmdutil.CompleteWorkspaces(f))
	cmd.Flags().BoolVarP(&web, "web", "w", false, "Open the workspace in a browser")
	return cmd
}

func newCmdMembers(f *cmdutil.Factory) *cobra.Command {
	var workspace, workspaceFlag string
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:               "members [SLUG]",
		Short:             "List workspace members",
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: cmdutil.CompleteWorkspaces(f),
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := f.App()
			if err != nil {
				return err
			}
			if len(args) > 0 {
				workspace = args[0]
			}
			if workspace == "" {
				workspace = workspaceFlag
			}
			slug, err := app.ResolveWorkspace(cmd.Context(), workspace)
			if err != nil {
				return err
			}
			members, err := app.Client.ListWorkspaceMembers(cmd.Context(), slug, limit)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, members)
			}
			if len(members) == 0 {
				fmt.Fprintln(app.IO.Out, "No members found.")
				return nil
			}
			t := tableprinter.New(app.IO).Header("NAME", "UUID")
			for _, member := range members {
				t.AddRow(member.User.Label(), member.User.UUID)
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.WorkspaceMember{})...)
	cmd.Flags().StringVarP(&workspaceFlag, "workspace", "w", "", "Workspace slug")
	_ = cmd.RegisterFlagCompletionFunc("workspace", cmdutil.CompleteWorkspaces(f))
	cmd.Flags().IntVarP(&limit, "limit", "L", 100, "Maximum number of members (0 for all)")
	return cmd
}

func newCmdProject(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "project",
		Short: "Work with workspace projects",
	}
	cmd.AddCommand(
		newCmdProjectList(f),
		newCmdProjectView(f),
		newCmdProjectCreate(f),
		newCmdProjectEdit(f),
		newCmdProjectDelete(f),
		newCmdProjectPermission(f),
	)
	return cmd
}

func newCmdProjectList(f *cmdutil.Factory) *cobra.Command {
	var workspace, workspaceFlag string
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:               "list [WORKSPACE]",
		Short:             "List projects in a workspace",
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: cmdutil.CompleteWorkspaces(f),
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := f.App()
			if err != nil {
				return err
			}
			if err := app.RequireCloud("workspace projects"); err != nil {
				return err
			}
			if len(args) > 0 {
				workspace = args[0]
			}
			if workspaceFlag != "" {
				workspace = workspaceFlag
			}
			slug, err := app.ResolveWorkspace(cmd.Context(), workspace)
			if err != nil {
				return err
			}
			projects, err := app.Client.ListProjects(cmd.Context(), slug, limit)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, projects)
			}
			if len(projects) == 0 {
				fmt.Fprintln(app.IO.Out, "No projects found.")
				return nil
			}
			t := tableprinter.New(app.IO).Header("KEY", "NAME", "PRIVATE", "DESCRIPTION")
			for _, project := range projects {
				t.AddRow(project.Key, project.Name, strconv.FormatBool(project.IsPrivate), project.Description)
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Project{})...)
	cmd.Flags().StringVarP(&workspaceFlag, "workspace", "w", "", "Workspace slug")
	_ = cmd.RegisterFlagCompletionFunc("workspace", cmdutil.CompleteWorkspaces(f))
	cmd.Flags().IntVarP(&limit, "limit", "L", 30, "Maximum number of projects (0 for all)")
	return cmd
}
