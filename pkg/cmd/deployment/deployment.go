// Package deployment implements bk deployment commands (Bitbucket Cloud).
package deployment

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

// NewCmdDeployment returns the deployment command group.
func NewCmdDeployment(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "deployment",
		Short: "Work with Bitbucket Deployments",
		Long:  "List deployments, manage deployment environments, and manage environment variables (Bitbucket Cloud).",
	}
	cmd.AddCommand(
		newCmdList(f),
		newCmdView(f),
		newCmdEnvironment(f),
		newCmdVariable(f),
	)
	return cmd
}

func newCmdList(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List deployments",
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
			deployments, err := app.Client.ListDeployments(ctx, ref.Owner, ref.Slug, limit)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, deployments)
			}
			if len(deployments) == 0 {
				fmt.Fprintln(app.IO.Out, "No deployments found.")
				return nil
			}
			t := tableprinter.New(app.IO).Header("UUID", "ENVIRONMENT", "STATUS", "RELEASE", "CREATED")
			for _, deployment := range deployments {
				env := ""
				if deployment.Environment != nil {
					env = deployment.Environment.Name
				}
				release := ""
				created := text.Date(deployment.StartDateOrZero())
				if deployment.Release != nil {
					release = deployment.Release.Name
					if created == "" {
						created = text.Date(deployment.Release.CreatedOn)
					}
				}
				t.AddRow(deployment.UUID, env, deployment.Status(), text.Truncate(release, 40), created)
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Deployment{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().IntVarP(&limit, "limit", "L", 30, "Maximum number of deployments (0 for all)")
	return cmd
}

func newCmdView(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "view UUID",
		Short: "View a deployment",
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
			deployment, err := app.Client.GetDeployment(ctx, ref.Owner, ref.Slug, args[0])
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, deployment)
			}
			cs := app.IO.ColorScheme()
			fmt.Fprintln(app.IO.Out, cs.Bold("deployment "+deployment.UUID))
			if deployment.Environment != nil {
				fmt.Fprintf(app.IO.Out, "Environment: %s (%s)\n", deployment.Environment.Name, deployment.Environment.UUID)
			}
			fmt.Fprintf(app.IO.Out, "Status:      %s\n", deployment.Status())
			if deployment.Release != nil {
				fmt.Fprintf(app.IO.Out, "Release:     %s\n", deployment.Release.Name)
				if deployment.Release.Commit != nil {
					fmt.Fprintf(app.IO.Out, "Commit:      %s\n", deployment.Release.Commit.Hash)
				}
			}
			if deployment.State != nil {
				if deployment.State.URL != "" {
					fmt.Fprintf(app.IO.Out, "URL:         %s\n", deployment.State.URL)
				}
				if deployment.State.StartDate != nil {
					fmt.Fprintf(app.IO.Out, "Started:     %s\n", text.Date(*deployment.State.StartDate))
				}
				if deployment.State.CompletionDate != nil {
					fmt.Fprintf(app.IO.Out, "Completed:   %s\n", text.Date(*deployment.State.CompletionDate))
				}
			}
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Deployment{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	return cmd
}

func newCmdEnvironment(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "environment",
		Short: "Manage deployment environments",
	}
	cmd.AddCommand(newCmdEnvironmentList(f), newCmdEnvironmentCreate(f), newCmdEnvironmentDelete(f))
	return cmd
}

func newCmdEnvironmentList(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List deployment environments",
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
			environments, err := app.Client.ListEnvironments(ctx, ref.Owner, ref.Slug, limit)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, environments)
			}
			if len(environments) == 0 {
				fmt.Fprintln(app.IO.Out, "No environments found.")
				return nil
			}
			t := tableprinter.New(app.IO).Header("UUID", "NAME")
			for _, env := range environments {
				t.AddRow(env.UUID, env.Name)
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.DeploymentEnvironment{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().IntVarP(&limit, "limit", "L", 30, "Maximum number of environments (0 for all)")
	return cmd
}

func newCmdEnvironmentCreate(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "create NAME",
		Short: "Create a deployment environment",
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
			env, err := app.Client.CreateEnvironment(ctx, ref.Owner, ref.Slug, args[0])
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, env)
			}
			fmt.Fprintf(app.IO.Out, "Created environment %s (%s)\n", env.Name, env.UUID)
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.DeploymentEnvironment{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	return cmd
}

func newCmdEnvironmentDelete(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete UUID",
		Short: "Delete a deployment environment",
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
			if err := app.Confirm(fmt.Sprintf("Delete environment %s?", args[0]), yes); err != nil {
				return err
			}
			if err := app.Client.DeleteEnvironment(ctx, ref.Owner, ref.Slug, args[0]); err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Deleted environment %s\n", args[0])
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Confirm deletion")
	return cmd
}

func newCmdVariable(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "variable",
		Short: "Manage deployment environment variables",
	}
	cmd.AddCommand(newCmdVariableList(f), newCmdVariableSet(f), newCmdVariableDelete(f))
	return cmd
}

func newCmdVariableList(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, environment string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List variables for an environment",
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
			variables, err := app.Client.ListEnvironmentVariables(ctx, ref.Owner, ref.Slug, environment)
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
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.DeploymentVariable{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVarP(&environment, "environment", "e", "", "Environment UUID")
	_ = cmd.MarkFlagRequired("environment")
	return cmd
}

func newCmdVariableSet(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, environment string
	var secured bool
	cmd := &cobra.Command{
		Use:   "set KEY VALUE",
		Short: "Create or update an environment variable",
		Args:  cobra.ExactArgs(2),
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
			variable, err := app.Client.SetEnvironmentVariable(ctx, ref.Owner, ref.Slug, environment, args[0], args[1], secured)
			if err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Set environment variable %s (%s)\n", variable.Key, variable.UUID)
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVarP(&environment, "environment", "e", "", "Environment UUID")
	cmd.Flags().BoolVar(&secured, "secured", false, "Mark the variable as secured")
	_ = cmd.MarkFlagRequired("environment")
	return cmd
}

func newCmdVariableDelete(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, environment string
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete KEY_OR_UUID",
		Short: "Delete an environment variable",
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
			variableUUID := args[0]
			if !strings.HasPrefix(variableUUID, "{") {
				variables, err := app.Client.ListEnvironmentVariables(ctx, ref.Owner, ref.Slug, environment)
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
			if err := app.Confirm(fmt.Sprintf("Delete environment variable %s?", args[0]), yes); err != nil {
				return err
			}
			if err := app.Client.DeleteEnvironmentVariable(ctx, ref.Owner, ref.Slug, environment, variableUUID); err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Deleted environment variable %s\n", args[0])
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVarP(&environment, "environment", "e", "", "Environment UUID")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Confirm deletion")
	_ = cmd.MarkFlagRequired("environment")
	return cmd
}
