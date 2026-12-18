package repo

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/cmdutil"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/tableprinter"
)

func newCmdDefaultReviewer(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "default-reviewer",
		Aliases: []string{"reviewer"},
		Short:   "Manage repository default reviewers",
	}
	cmd.AddCommand(newCmdDefaultReviewerList(f), newCmdDefaultReviewerAdd(f), newCmdDefaultReviewerRemove(f))
	return cmd
}

func newCmdDefaultReviewerList(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var limit int
	var effective bool
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List default reviewers",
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
			if effective {
				reviewers, err := app.Client.ListEffectiveDefaultReviewers(ctx, ref.Owner, ref.Slug, limit)
				if err != nil {
					return err
				}
				if out.IsJSON() {
					return out.Print(app.IO.Out, reviewers)
				}
				if len(reviewers) == 0 {
					fmt.Fprintln(app.IO.Out, "No default reviewers found.")
					return nil
				}
				t := tableprinter.New(app.IO).Header("NAME", "USERNAME", "TYPE")
				for _, reviewer := range reviewers {
					name, username := "", ""
					if reviewer.User != nil {
						name = reviewer.User.Label()
						username = reviewer.User.Username
						if username == "" {
							username = reviewer.User.Nickname
						}
					}
					t.AddRow(name, username, reviewer.ReviewerType)
				}
				return t.Render()
			}
			reviewers, err := app.Client.ListDefaultReviewers(ctx, ref.Owner, ref.Slug, limit)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, reviewers)
			}
			if len(reviewers) == 0 {
				fmt.Fprintln(app.IO.Out, "No default reviewers found.")
				return nil
			}
			t := tableprinter.New(app.IO).Header("NAME", "USERNAME", "UUID")
			for _, reviewer := range reviewers {
				username := reviewer.Username
				if username == "" {
					username = reviewer.Nickname
				}
				t.AddRow(reviewer.Label(), username, reviewer.UUID)
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().IntVarP(&limit, "limit", "L", 100, "Maximum number of reviewers (0 for all)")
	cmd.Flags().BoolVar(&effective, "effective", false, "Include project-level and effective reviewers with types")
	return cmd
}

func newCmdDefaultReviewerAdd(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "add USERNAME",
		Short: "Add a default reviewer",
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
			account, err := app.Client.AddDefaultReviewer(ctx, ref.Owner, ref.Slug, args[0])
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, account)
			}
			fmt.Fprintf(app.IO.Out, "Added default reviewer %s\n", args[0])
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	return cmd
}

func newCmdDefaultReviewerRemove(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var yes bool
	cmd := &cobra.Command{
		Use:   "remove USERNAME",
		Short: "Remove a default reviewer",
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
			if err := app.Confirm(fmt.Sprintf("Remove default reviewer %s?", args[0]), yes); err != nil {
				return err
			}
			if err := app.Client.RemoveDefaultReviewer(ctx, ref.Owner, ref.Slug, args[0]); err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Removed default reviewer %s\n", args[0])
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Confirm removal")
	return cmd
}
