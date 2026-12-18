package workspace

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/bitbucket"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/cmdutil"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/tableprinter"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/text"
)

func newCmdVariable(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "variable",
		Short: "Manage workspace-level pipeline variables",
	}
	cmd.AddCommand(newCmdVariableList(f), newCmdVariableSet(f), newCmdVariableDelete(f))
	return cmd
}

func newCmdVariableList(f *cmdutil.Factory) *cobra.Command {
	var workspaceFlag string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "list [WORKSPACE]",
		Short: "List workspace pipeline variables",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := f.App()
			if err != nil {
				return err
			}
			explicit := workspaceFlag
			if len(args) == 1 {
				explicit = args[0]
			}
			ws, err := app.ResolveWorkspace(cmd.Context(), explicit)
			if err != nil {
				return err
			}
			variables, err := app.Client.ListWorkspaceVariables(cmd.Context(), ws)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, variables)
			}
			if len(variables) == 0 {
				fmt.Fprintln(app.IO.Out, "No variables found.")
				return nil
			}
			t := tableprinter.New(app.IO).Header("KEY", "VALUE", "SECURED", "UUID")
			for _, variable := range variables {
				value := variable.Value
				if variable.Secured {
					value = "****"
				}
				t.AddRow(variable.Key, text.Truncate(value, 50), strconv.FormatBool(variable.Secured), variable.UUID)
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Variable{})...)
	cmd.Flags().StringVarP(&workspaceFlag, "workspace", "w", "", "Workspace slug")
	_ = cmd.RegisterFlagCompletionFunc("workspace", cmdutil.CompleteWorkspaces(f))
	return cmd
}

func newCmdVariableSet(f *cmdutil.Factory) *cobra.Command {
	var workspaceFlag string
	var secured bool
	cmd := &cobra.Command{
		Use:   "set KEY VALUE",
		Short: "Create or update a workspace pipeline variable",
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
			variable, err := app.Client.SetWorkspaceVariable(cmd.Context(), ws, args[0], args[1], secured)
			if err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Set workspace variable %s (%s)\n", variable.Key, variable.UUID)
			return nil
		},
	}
	cmd.Flags().StringVarP(&workspaceFlag, "workspace", "w", "", "Workspace slug")
	cmd.Flags().BoolVar(&secured, "secured", false, "Mark the variable as secured")
	_ = cmd.RegisterFlagCompletionFunc("workspace", cmdutil.CompleteWorkspaces(f))
	return cmd
}

func newCmdVariableDelete(f *cmdutil.Factory) *cobra.Command {
	var workspaceFlag string
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete KEY_OR_UUID",
		Short: "Delete a workspace pipeline variable",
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
			variableUUID := args[0]
			if !strings.HasPrefix(variableUUID, "{") {
				variables, err := app.Client.ListWorkspaceVariables(cmd.Context(), ws)
				if err != nil {
					return err
				}
				for _, variable := range variables {
					if strings.EqualFold(variable.Key, args[0]) {
						variableUUID = variable.UUID
						break
					}
				}
			}
			if err := app.Confirm(fmt.Sprintf("Delete workspace variable %s?", args[0]), yes); err != nil {
				return err
			}
			if err := app.Client.DeleteWorkspaceVariable(cmd.Context(), ws, variableUUID); err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Deleted workspace variable %s\n", args[0])
			return nil
		},
	}
	cmd.Flags().StringVarP(&workspaceFlag, "workspace", "w", "", "Workspace slug")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Confirm deletion")
	_ = cmd.RegisterFlagCompletionFunc("workspace", cmdutil.CompleteWorkspaces(f))
	return cmd
}
