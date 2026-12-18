package pr

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/bitbucket"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/cmdutil"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/tableprinter"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/text"
)

func newCmdQueue(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "queue",
		Short: "Work with merge queues",
	}
	cmd.AddCommand(newCmdQueueList(f), newCmdQueueItems(f), newCmdQueueRemove(f))
	return cmd
}

func newCmdQueueList(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, branch string
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List merge queues",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			app, err := f.App()
			if err != nil {
				return err
			}
			if err := app.RequireCloud("merge queues"); err != nil {
				return err
			}
			ref, err := app.ResolveRepo(ctx, repoFlag)
			if err != nil {
				return err
			}
			queues, err := app.Client.ListMergeQueues(ctx, ref.Owner, ref.Slug, branch, limit)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, queues)
			}
			if len(queues) == 0 {
				fmt.Fprintln(app.IO.Out, "No merge queues found.")
				return nil
			}
			t := tableprinter.New(app.IO).Header("UUID", "NAME", "STATE")
			for _, queue := range queues {
				t.AddRow(queue.UUID, queue.Name, queue.State)
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.MergeQueue{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVarP(&branch, "branch", "b", "", "Filter by destination branch")
	cmd.Flags().IntVarP(&limit, "limit", "L", 30, "Maximum number of queues (0 for all)")
	return cmd
}

func newCmdQueueItems(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:     "items QUEUE_UUID",
		Aliases: []string{"entries"},
		Short:   "List pull requests in a merge queue",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			app, err := f.App()
			if err != nil {
				return err
			}
			if err := app.RequireCloud("merge queues"); err != nil {
				return err
			}
			ref, err := app.ResolveRepo(ctx, repoFlag)
			if err != nil {
				return err
			}
			items, err := app.Client.ListMergeQueuePullRequests(ctx, ref.Owner, ref.Slug, args[0], limit)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, items)
			}
			if len(items) == 0 {
				fmt.Fprintln(app.IO.Out, "The merge queue is empty.")
				return nil
			}
			t := tableprinter.New(app.IO).Header("RANK", "STATUS", "PR", "TITLE", "BRANCH", "UPDATED")
			for _, item := range items {
				prID, title, branch, updated := "", "", "", ""
				if item.PullRequest != nil {
					prID = strconv.Itoa(item.PullRequest.ID)
					title = text.Truncate(item.PullRequest.Title, 50)
					branch = text.Truncate(item.PullRequest.SourceBranch(), 25)
					updated = text.RelativeTime(item.PullRequest.UpdatedOn)
				}
				t.AddRow(strconv.Itoa(item.Rank), item.Status, prID, title, branch, updated)
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.MergeQueuePullRequest{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().IntVarP(&limit, "limit", "L", 100, "Maximum number of pull requests (0 for all)")
	return cmd
}

func newCmdQueueRemove(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var yes bool
	cmd := &cobra.Command{
		Use:   "remove QUEUE_UUID PR_ID",
		Short: "Remove a pull request from a merge queue",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			app, err := f.App()
			if err != nil {
				return err
			}
			if err := app.RequireCloud("merge queues"); err != nil {
				return err
			}
			ref, err := app.ResolveRepo(ctx, repoFlag)
			if err != nil {
				return err
			}
			prID, err := strconv.Atoi(args[1])
			if err != nil || prID <= 0 {
				return fmt.Errorf("invalid pull request ID %q", args[1])
			}
			if err := app.Confirm(fmt.Sprintf("Remove pull request #%d from merge queue %s?", prID, args[0]), yes); err != nil {
				return err
			}
			if err := app.Client.RemoveMergeQueuePullRequest(ctx, ref.Owner, ref.Slug, args[0], prID); err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Removed pull request #%d from merge queue %s\n", prID, args[0])
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Confirm removal")
	return cmd
}
