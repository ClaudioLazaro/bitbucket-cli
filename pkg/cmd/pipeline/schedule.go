package pipeline

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/bitbucket"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/cmdutil"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/git"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/tableprinter"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/text"
)

func newCmdSchedule(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "schedule",
		Short: "Manage pipeline schedules",
	}
	cmd.AddCommand(newCmdScheduleList(f), newCmdScheduleCreate(f), newCmdScheduleSetEnabled(f, true), newCmdScheduleSetEnabled(f, false), newCmdScheduleDelete(f))
	return cmd
}

func newCmdScheduleList(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List pipeline schedules",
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
			schedules, err := app.Client.ListSchedules(ctx, ref.Owner, ref.Slug, limit)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, schedules)
			}
			if len(schedules) == 0 {
				fmt.Fprintln(app.IO.Out, "No schedules found.")
				return nil
			}
			t := tableprinter.New(app.IO).Header("UUID", "ENABLED", "BRANCH", "CRON", "UPDATED")
			for _, schedule := range schedules {
				branch := ""
				if schedule.Target != nil {
					branch = schedule.Target.RefName
				}
				t.AddRow(schedule.UUID, strconv.FormatBool(schedule.Enabled), branch, schedule.CronPattern, text.Date(schedule.UpdatedOn))
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.PipelineSchedule{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().IntVarP(&limit, "limit", "L", 30, "Maximum number of schedules (0 for all)")
	return cmd
}

func newCmdScheduleCreate(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, branch, pattern, cron string
	var disabled bool
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a pipeline schedule",
		Long:  "Create a scheduled pipeline. The cron expression uses seven fields (second precision), for example `0 0 12 * * ? *`.",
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
			if branch == "" {
				branch, err = git.CurrentBranch(ctx)
				if err != nil {
					return fmt.Errorf("could not determine the current branch: pass --branch")
				}
			}
			schedule, err := app.Client.CreateSchedule(ctx, ref.Owner, ref.Slug, branch, pattern, cron, !disabled)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, schedule)
			}
			fmt.Fprintf(app.IO.Out, "Created schedule %s for branch %s\n", schedule.UUID, branch)
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.PipelineSchedule{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVarP(&branch, "branch", "b", "", "Branch to schedule (default current branch)")
	cmd.Flags().StringVar(&pattern, "pattern", "", "Pipeline selector pattern (default branch name)")
	cmd.Flags().StringVar(&cron, "cron", "", "Cron expression with second precision (7 fields)")
	cmd.Flags().BoolVar(&disabled, "disabled", false, "Create the schedule disabled")
	_ = cmd.MarkFlagRequired("cron")
	return cmd
}

func newCmdScheduleSetEnabled(f *cmdutil.Factory, enabled bool) *cobra.Command {
	var repoFlag string
	var out *cmdutil.OutputFlags
	use, short := "enable UUID", "Enable a pipeline schedule"
	if !enabled {
		use, short = "disable UUID", "Disable a pipeline schedule"
	}
	cmd := &cobra.Command{
		Use:   use,
		Short: short,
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
			schedule, err := app.Client.SetScheduleEnabled(ctx, ref.Owner, ref.Slug, args[0], enabled)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, schedule)
			}
			state := "disabled"
			if enabled {
				state = "enabled"
			}
			fmt.Fprintf(app.IO.Out, "Schedule %s %s\n", args[0], state)
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.PipelineSchedule{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	return cmd
}

func newCmdScheduleDelete(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete UUID",
		Short: "Delete a pipeline schedule",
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
			if err := app.Confirm(fmt.Sprintf("Delete schedule %s?", args[0]), yes); err != nil {
				return err
			}
			if err := app.Client.DeleteSchedule(ctx, ref.Owner, ref.Slug, args[0]); err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Deleted schedule %s\n", args[0])
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Confirm deletion")
	return cmd
}
