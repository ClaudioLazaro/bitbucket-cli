package repo

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/cmdutil"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/tableprinter"
)

func newCmdPermission(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "permission",
		Short: "Manage explicit repository permissions",
	}
	cmd.AddCommand(newCmdPermissionList(f), newCmdPermissionSet(f), newCmdPermissionRemove(f))
	return cmd
}

func newCmdPermissionList(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var limit int
	var group bool
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List explicit repository permissions",
		Args:  cobra.NoArgs,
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
			if group {
				permissions, err := app.Client.ListGroupPermissions(ctx, ref.Owner, ref.Slug, limit)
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
			permissions, err := app.Client.ListUserPermissions(ctx, ref.Owner, ref.Slug, limit)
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
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().IntVarP(&limit, "limit", "L", 100, "Maximum number of permissions (0 for all)")
	cmd.Flags().BoolVar(&group, "group", false, "List group permissions instead of user permissions")
	return cmd
}

func newCmdPermissionSet(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, permission string
	var group bool
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "set USER_OR_GROUP",
		Short: "Set an explicit repository permission",
		Long:  "Set a user or group permission: read, write, or admin. Use --group for a group slug.",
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
			value := strings.ToLower(strings.TrimSpace(permission))
			switch value {
			case "read", "write", "admin":
			default:
				return fmt.Errorf("invalid --permission %q: use read, write, or admin", permission)
			}
			if group {
				result, err := app.Client.SetGroupPermission(ctx, ref.Owner, ref.Slug, args[0], value)
				if err != nil {
					return err
				}
				if out.IsJSON() {
					return out.Print(app.IO.Out, result)
				}
			} else {
				result, err := app.Client.SetUserPermission(ctx, ref.Owner, ref.Slug, args[0], value)
				if err != nil {
					return err
				}
				if out.IsJSON() {
					return out.Print(app.IO.Out, result)
				}
			}
			fmt.Fprintf(app.IO.Out, "Set permission %s for %s\n", value, args[0])
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVar(&permission, "permission", "", "Permission: read, write, or admin")
	cmd.Flags().BoolVar(&group, "group", false, "Treat the argument as a group slug")
	_ = cmd.MarkFlagRequired("permission")
	return cmd
}

func newCmdPermissionRemove(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var group, yes bool
	cmd := &cobra.Command{
		Use:   "remove USER_OR_GROUP",
		Short: "Remove an explicit repository permission",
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
			if err := app.Confirm(fmt.Sprintf("Remove explicit permission for %s?", args[0]), yes); err != nil {
				return err
			}
			if group {
				if err := app.Client.DeleteGroupPermission(ctx, ref.Owner, ref.Slug, args[0]); err != nil {
					return err
				}
			} else {
				if err := app.Client.DeleteUserPermission(ctx, ref.Owner, ref.Slug, args[0]); err != nil {
					return err
				}
			}
			fmt.Fprintf(app.IO.Out, "Removed permission for %s\n", args[0])
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().BoolVar(&group, "group", false, "Treat the argument as a group slug")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Confirm removal")
	return cmd
}
