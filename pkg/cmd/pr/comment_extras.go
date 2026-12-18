package pr

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/cmdutil"
)

func parseTwoIDs(args []string) (int, int, error) {
	first, err := strconv.Atoi(args[0])
	if err != nil || first <= 0 {
		return 0, 0, fmt.Errorf("invalid pull request ID %q", args[0])
	}
	second, err := strconv.Atoi(args[1])
	if err != nil || second <= 0 {
		return 0, 0, fmt.Errorf("invalid comment ID %q", args[1])
	}
	return first, second, nil
}

func newCmdCommentEdit(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, body, bodyFile string
	cmd := &cobra.Command{
		Use:   "edit PR_ID COMMENT_ID",
		Short: "Edit a pull request comment",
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
			prID, commentID, err := parseTwoIDs(args)
			if err != nil {
				return err
			}
			if bodyFile != "" {
				body, err = readBody(bodyFile, app.IO.In)
				if err != nil {
					return err
				}
			}
			if strings.TrimSpace(body) == "" {
				return fmt.Errorf("comment body is required: pass --body or --body-file")
			}
			if _, err := app.Client.UpdatePullRequestComment(ctx, ref.Owner, ref.Slug, prID, commentID, body); err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Updated comment %d on pull request #%d\n", commentID, prID)
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVarP(&body, "body", "b", "", "Comment body")
	cmd.Flags().StringVarP(&bodyFile, "body-file", "F", "", "Read the comment from a file (- for stdin)")
	return cmd
}

func newCmdCommentDelete(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete PR_ID COMMENT_ID",
		Short: "Delete a pull request comment",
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
			prID, commentID, err := parseTwoIDs(args)
			if err != nil {
				return err
			}
			if err := app.Confirm(fmt.Sprintf("Delete comment %d on pull request #%d?", commentID, prID), yes); err != nil {
				return err
			}
			if err := app.Client.DeletePullRequestComment(ctx, ref.Owner, ref.Slug, prID, commentID); err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Deleted comment %d on pull request #%d\n", commentID, prID)
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Confirm deletion")
	return cmd
}

func newCmdCommentResolve(f *cmdutil.Factory, resolve bool) *cobra.Command {
	var repoFlag string
	use, short := "resolve PR_ID COMMENT_ID", "Resolve a pull request comment thread"
	if !resolve {
		use, short = "unresolve PR_ID COMMENT_ID", "Reopen a resolved pull request comment thread"
	}
	cmd := &cobra.Command{
		Use:   use,
		Short: short,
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
			prID, commentID, err := parseTwoIDs(args)
			if err != nil {
				return err
			}
			if err := app.Client.SetPullRequestCommentResolved(ctx, ref.Owner, ref.Slug, prID, commentID, resolve); err != nil {
				return err
			}
			if resolve {
				fmt.Fprintf(app.IO.Out, "Resolved comment %d on pull request #%d\n", commentID, prID)
			} else {
				fmt.Fprintf(app.IO.Out, "Reopened comment %d on pull request #%d\n", commentID, prID)
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	return cmd
}
