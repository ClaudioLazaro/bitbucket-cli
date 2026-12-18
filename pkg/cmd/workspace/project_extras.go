package workspace

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/bitbucket"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/cmdutil"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/tableprinter"
)

func newCmdProjectView(f *cmdutil.Factory) *cobra.Command {
	var workspaceFlag string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "view KEY",
		Short: "View a project",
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
			project, err := app.Client.GetProject(cmd.Context(), ws, args[0])
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, project)
			}
			cs := app.IO.ColorScheme()
			fmt.Fprintln(app.IO.Out, cs.Bold(project.Name), "("+project.Key+")")
			if project.Description != "" {
				fmt.Fprintln(app.IO.Out, project.Description)
			}
			fmt.Fprintf(app.IO.Out, "Private: %t\n", project.IsPrivate)
			fmt.Fprintf(app.IO.Out, "UUID:    %s\n", project.UUID)
			if project.Links.HTML.Href != "" {
				fmt.Fprintf(app.IO.Out, "URL:     %s\n", project.Links.HTML.Href)
			}
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Project{})...)
	cmd.Flags().StringVarP(&workspaceFlag, "workspace", "w", "", "Workspace slug")
	_ = cmd.RegisterFlagCompletionFunc("workspace", cmdutil.CompleteWorkspaces(f))
	return cmd
}

func newCmdProjectCreate(f *cmdutil.Factory) *cobra.Command {
	var workspaceFlag, key, name, description string
	var public bool
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "create [KEY]",
		Short: "Create a project",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := f.App()
			if err != nil {
				return err
			}
			ws, err := app.ResolveWorkspace(cmd.Context(), workspaceFlag)
			if err != nil {
				return err
			}
			projectKey := key
			if len(args) == 1 {
				projectKey = args[0]
			}
			if projectKey == "" {
				return fmt.Errorf("project key is required: pass KEY or --key")
			}
			if name == "" {
				name = projectKey
			}
			project, err := app.Client.CreateProject(cmd.Context(), ws, bitbucket.CreateProjectInput{
				Key:         projectKey,
				Name:        name,
				Description: description,
				IsPrivate:   !public,
			})
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, project)
			}
			fmt.Fprintf(app.IO.Out, "Created project %s (%s)\n", project.Key, project.Name)
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Project{})...)
	cmd.Flags().StringVarP(&workspaceFlag, "workspace", "w", "", "Workspace slug")
	cmd.Flags().StringVar(&key, "key", "", "Project key (alternative to positional KEY)")
	cmd.Flags().StringVar(&name, "name", "", "Project name (default: key)")
	cmd.Flags().StringVarP(&description, "description", "d", "", "Project description")
	cmd.Flags().BoolVar(&public, "public", false, "Create a public project")
	_ = cmd.RegisterFlagCompletionFunc("workspace", cmdutil.CompleteWorkspaces(f))
	return cmd
}

func newCmdProjectEdit(f *cmdutil.Factory) *cobra.Command {
	var workspaceFlag, name, description string
	var public, private bool
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "edit KEY",
		Short: "Edit a project",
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
			if public && private {
				return fmt.Errorf("--public and --private are mutually exclusive")
			}
			body := map[string]any{}
			if cmd.Flags().Changed("name") {
				body["name"] = name
			}
			if cmd.Flags().Changed("description") {
				body["description"] = description
			}
			if public {
				body["is_private"] = false
			}
			if private {
				body["is_private"] = true
			}
			if len(body) == 0 {
				return fmt.Errorf("nothing to update: pass --name, --description, --public, or --private")
			}
			project, err := app.Client.UpdateProject(cmd.Context(), ws, args[0], body)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, project)
			}
			fmt.Fprintf(app.IO.Out, "Updated project %s\n", args[0])
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Project{})...)
	cmd.Flags().StringVarP(&workspaceFlag, "workspace", "w", "", "Workspace slug")
	cmd.Flags().StringVar(&name, "name", "", "New project name")
	cmd.Flags().StringVarP(&description, "description", "d", "", "New description")
	cmd.Flags().BoolVar(&public, "public", false, "Make the project public")
	cmd.Flags().BoolVar(&private, "private", false, "Make the project private")
	_ = cmd.RegisterFlagCompletionFunc("workspace", cmdutil.CompleteWorkspaces(f))
	return cmd
}

func newCmdProjectDelete(f *cmdutil.Factory) *cobra.Command {
	var workspaceFlag string
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete KEY",
		Short: "Delete a project",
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
			if err := app.Confirm(fmt.Sprintf("Delete project %s in %s?", args[0], ws), yes); err != nil {
				return err
			}
			if err := app.Client.DeleteProject(cmd.Context(), ws, args[0]); err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Deleted project %s\n", args[0])
			return nil
		},
	}
	cmd.Flags().StringVarP(&workspaceFlag, "workspace", "w", "", "Workspace slug")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Confirm deletion")
	_ = cmd.RegisterFlagCompletionFunc("workspace", cmdutil.CompleteWorkspaces(f))
	return cmd
}

func newCmdProjectPermission(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "permission",
		Short: "Manage explicit project permissions",
	}
	cmd.AddCommand(newCmdProjectPermissionList(f), newCmdProjectPermissionSet(f), newCmdProjectPermissionRemove(f))
	return cmd
}

func newCmdProjectPermissionList(f *cmdutil.Factory) *cobra.Command {
	var workspaceFlag string
	var group bool
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "list KEY",
		Short: "List explicit project permissions",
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
			if group {
				permissions, err := app.Client.ListProjectGroupPermissions(cmd.Context(), ws, args[0], limit)
				if err != nil {
					return err
				}
				if out.IsJSON() {
					return out.Print(app.IO.Out, permissions)
				}
				if len(permissions) == 0 {
					fmt.Fprintln(app.IO.Out, "No group permissions found.")
					return nil
				}
				t := tableprinter.New(app.IO).Header("GROUP", "PERMISSION")
				for _, permission := range permissions {
					slug := ""
					if permission.Group != nil {
						slug = permission.Group.Slug
						if slug == "" {
							slug = permission.Group.Name
						}
					}
					t.AddRow(slug, permission.Permission)
				}
				return t.Render()
			}
			permissions, err := app.Client.ListProjectUserPermissions(cmd.Context(), ws, args[0], limit)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, permissions)
			}
			if len(permissions) == 0 {
				fmt.Fprintln(app.IO.Out, "No user permissions found.")
				return nil
			}
			t := tableprinter.New(app.IO).Header("USER", "USERNAME", "PERMISSION")
			for _, permission := range permissions {
				name, username := "", ""
				if permission.User != nil {
					name = permission.User.Label()
					username = permission.User.Username
					if username == "" {
						username = permission.User.Nickname
					}
				}
				t.AddRow(name, username, permission.Permission)
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd)
	cmd.Flags().StringVarP(&workspaceFlag, "workspace", "w", "", "Workspace slug")
	cmd.Flags().BoolVar(&group, "group", false, "List group permissions")
	cmd.Flags().IntVarP(&limit, "limit", "L", 100, "Maximum number of permissions (0 for all)")
	_ = cmd.RegisterFlagCompletionFunc("workspace", cmdutil.CompleteWorkspaces(f))
	return cmd
}

func newCmdProjectPermissionSet(f *cmdutil.Factory) *cobra.Command {
	var workspaceFlag, permission string
	var group bool
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "set KEY USER_OR_GROUP",
		Short: "Set an explicit project permission",
		Long:  "Permission values: read, write, create-repo, admin. Use --group for a group slug.",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := f.App()
			if err != nil {
				return err
			}
			ws, err := app.ResolveWorkspace(cmd.Context(), workspaceFlag)
			if err != nil {
				return err
			}
			value := strings.ToLower(strings.TrimSpace(permission))
			switch value {
			case "read", "write", "create-repo", "admin":
			default:
				return fmt.Errorf("invalid --permission %q: use read, write, create-repo, or admin", permission)
			}
			if group {
				result, err := app.Client.SetProjectGroupPermission(cmd.Context(), ws, args[0], args[1], value)
				if err != nil {
					return err
				}
				if out.IsJSON() {
					return out.Print(app.IO.Out, result)
				}
			} else {
				result, err := app.Client.SetProjectUserPermission(cmd.Context(), ws, args[0], args[1], value)
				if err != nil {
					return err
				}
				if out.IsJSON() {
					return out.Print(app.IO.Out, result)
				}
			}
			fmt.Fprintf(app.IO.Out, "Set permission %s for %s on project %s\n", value, args[1], args[0])
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd)
	cmd.Flags().StringVarP(&workspaceFlag, "workspace", "w", "", "Workspace slug")
	cmd.Flags().StringVar(&permission, "permission", "", "Permission: read, write, create-repo, or admin")
	cmd.Flags().BoolVar(&group, "group", false, "Treat the second argument as a group slug")
	_ = cmd.MarkFlagRequired("permission")
	_ = cmd.RegisterFlagCompletionFunc("workspace", cmdutil.CompleteWorkspaces(f))
	return cmd
}

func newCmdProjectPermissionRemove(f *cmdutil.Factory) *cobra.Command {
	var workspaceFlag string
	var group, yes bool
	cmd := &cobra.Command{
		Use:   "remove KEY USER_OR_GROUP",
		Short: "Remove an explicit project permission",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := f.App()
			if err != nil {
				return err
			}
			ws, err := app.ResolveWorkspace(cmd.Context(), workspaceFlag)
			if err != nil {
				return err
			}
			if err := app.Confirm(fmt.Sprintf("Remove explicit permission for %s on project %s?", args[1], args[0]), yes); err != nil {
				return err
			}
			if group {
				if err := app.Client.DeleteProjectGroupPermission(cmd.Context(), ws, args[0], args[1]); err != nil {
					return err
				}
			} else {
				if err := app.Client.DeleteProjectUserPermission(cmd.Context(), ws, args[0], args[1]); err != nil {
					return err
				}
			}
			fmt.Fprintf(app.IO.Out, "Removed permission for %s on project %s\n", args[1], args[0])
			return nil
		},
	}
	cmd.Flags().StringVarP(&workspaceFlag, "workspace", "w", "", "Workspace slug")
	cmd.Flags().BoolVar(&group, "group", false, "Treat the second argument as a group slug")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Confirm removal")
	_ = cmd.RegisterFlagCompletionFunc("workspace", cmdutil.CompleteWorkspaces(f))
	return cmd
}

func newCmdOIDC(f *cmdutil.Factory) *cobra.Command {
	var workspaceFlag string
	var keys bool
	cmd := &cobra.Command{
		Use:   "oidc",
		Short: "Show the workspace Pipelines OIDC configuration",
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
			var raw []byte
			if keys {
				raw, err = app.Client.GetWorkspaceOIDCKeys(cmd.Context(), ws)
			} else {
				raw, err = app.Client.GetWorkspaceOIDCConfig(cmd.Context(), ws)
			}
			if err != nil {
				return err
			}
			var buf bytes.Buffer
			if err := json.Indent(&buf, raw, "", "  "); err != nil {
				_, writeErr := app.IO.Out.Write(raw)
				return writeErr
			}
			fmt.Fprintln(app.IO.Out, buf.String())
			return nil
		},
	}
	cmd.Flags().StringVarP(&workspaceFlag, "workspace", "w", "", "Workspace slug")
	cmd.Flags().BoolVar(&keys, "keys", false, "Show the JWKS keys document instead of discovery")
	_ = cmd.RegisterFlagCompletionFunc("workspace", cmdutil.CompleteWorkspaces(f))
	return cmd
}
