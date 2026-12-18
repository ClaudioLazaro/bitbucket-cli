// Package pr implements bk pr commands.
package pr

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/bitbucket"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/cmdutil"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/git"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/tableprinter"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/text"
)

// NewCmdPR returns the pr command group.
func NewCmdPR(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "pr",
		Short: "Work with pull requests",
		Long:  "List, view, create, edit, review, merge, decline, and inspect pull requests.",
	}
	cmd.AddCommand(
		newCmdList(f),
		newCmdView(f),
		newCmdStatus(f),
		newCmdCreate(f),
		newCmdEdit(f),
		newCmdReady(f),
		newCmdCheckout(f),
		newCmdMerge(f),
		newCmdDecline(f),
		newCmdReopen(f),
		newCmdApprove(f, true),
		newCmdApprove(f, false),
		newCmdRequestChanges(f),
		newCmdComment(f),
		newCmdComments(f),
		newCmdDiff(f),
		newCmdChecks(f),
		newCmdCommits(f),
		newCmdQueue(f),
	)
	return cmd
}

func newCmdList(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, state, author, reviewer, base, head, search string
	var limit int
	var web bool
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List pull requests",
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
			if web {
				return app.OpenBrowser(app.RepoHTMLURL(ref) + "/pull-requests/")
			}
			q := url.Values{}
			switch strings.ToLower(state) {
			case "", "open":
				q.Set("state", "OPEN")
			case "merged":
				q.Set("state", "MERGED")
			case "declined":
				q.Set("state", "DECLINED")
			case "all":
			default:
				return fmt.Errorf("invalid --state %q: use open, merged, declined, or all", state)
			}
			var clauses []string
			if author != "" {
				uuid, err := app.Client.ResolveUserUUID(ctx, author)
				if err != nil {
					return err
				}
				clauses = append(clauses, fmt.Sprintf(`author.uuid="%s"`, uuid))
			}
			if reviewer != "" {
				uuid, err := app.Client.ResolveUserUUID(ctx, reviewer)
				if err != nil {
					return err
				}
				clauses = append(clauses, fmt.Sprintf(`reviewers.uuid="%s"`, uuid))
			}
			if base != "" {
				clauses = append(clauses, fmt.Sprintf(`destination.branch.name="%s"`, escapeQueryValue(base)))
			}
			if head != "" {
				clauses = append(clauses, fmt.Sprintf(`source.branch.name="%s"`, escapeQueryValue(head)))
			}
			if search != "" {
				clauses = append(clauses, fmt.Sprintf(`title ~ "%s"`, escapeQueryValue(search)))
			}
			if len(clauses) > 0 {
				q.Set("q", strings.Join(clauses, " AND "))
			}
			prs, err := app.Client.ListPullRequests(ctx, ref.Owner, ref.Slug, q, limit)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, prs)
			}
			if len(prs) == 0 {
				fmt.Fprintln(app.IO.Out, "No pull requests found.")
				return nil
			}
			t := tableprinter.New(app.IO).Header("ID", "TITLE", "BRANCH", "STATE", "AUTHOR", "UPDATED")
			for _, pr := range prs {
				t.AddRow(
					strconv.Itoa(pr.ID),
					text.Truncate(pr.Title, 60),
					text.Truncate(pr.SourceBranch(), 30),
					strings.ToLower(pr.State),
					pr.Author.Label(),
					text.RelativeTime(pr.UpdatedOn),
				)
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.PullRequest{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVar(&state, "state", "open", "Filter by state: open, merged, declined, all")
	cmd.Flags().StringVarP(&author, "author", "a", "", "Filter by author (@me or username)")
	cmd.Flags().StringVar(&reviewer, "reviewer", "", "Filter by reviewer (@me or username)")
	cmd.Flags().StringVarP(&base, "base", "B", "", "Filter by destination branch")
	cmd.Flags().StringVarP(&head, "head", "H", "", "Filter by source branch")
	cmd.Flags().StringVarP(&search, "search", "S", "", "Filter by title text")
	cmd.Flags().IntVarP(&limit, "limit", "L", 30, "Maximum number of pull requests (0 for all)")
	cmd.Flags().BoolVarP(&web, "web", "w", false, "Open the pull request list in a browser")
	_ = cmd.RegisterFlagCompletionFunc("base", cmdutil.CompleteBranches(f, &repoFlag))
	_ = cmd.RegisterFlagCompletionFunc("head", cmdutil.CompleteBranches(f, &repoFlag))
	return cmd
}

func newCmdView(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var web, withComments bool
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "view [ID]",
		Short: "View a pull request",
		Args:  cobra.MaximumNArgs(1),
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
			id, pr, err := resolvePullRequest(ctx, app, ref, firstArg(args))
			if err != nil {
				return err
			}
			if web {
				return app.OpenBrowser(pullRequestURL(app, ref, pr))
			}
			var comments []bitbucket.Comment
			if withComments {
				comments, err = app.Client.ListComments(ctx, ref.Owner, ref.Slug, id, limit)
				if err != nil {
					return err
				}
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, struct {
					*bitbucket.PullRequest
					Comments []bitbucket.Comment `json:"comments,omitempty"`
				}{PullRequest: pr, Comments: comments})
			}

			return app.WithPager(ctx, func() error {
				cs := app.IO.ColorScheme()
				fmt.Fprintf(app.IO.Out, "%s #%d %s\n", cs.Magenta("pull request"), pr.ID, cs.Bold(pr.Title))
				meta := []string{
					strings.ToLower(pr.State),
					pr.Author.Label(),
					pr.SourceBranch() + " -> " + pr.DestinationBranch(),
					text.RelativeTime(pr.UpdatedOn),
				}
				fmt.Fprintln(app.IO.Out, strings.Join(nonEmpty(meta), " | "))
				fmt.Fprintln(app.IO.Out, pullRequestURL(app, ref, pr))
				if body := strings.TrimSpace(pr.Body()); body != "" {
					fmt.Fprintln(app.IO.Out)
					fmt.Fprintln(app.IO.Out, formatMarkdown(app, body))
				}
				if withComments {
					fmt.Fprintf(app.IO.Out, "\nComments (%d)\n", len(comments))
					for _, comment := range comments {
						if comment.Deleted {
							continue
						}
						fmt.Fprintf(app.IO.Out, "\n%s commented %s\n", comment.User.Label(), text.RelativeTime(comment.CreatedOn))
						fmt.Fprintln(app.IO.Out, text.Indent(formatMarkdown(app, strings.TrimSpace(comment.Content.Raw)), "  "))
					}
				}
				return nil
			})
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(struct {
		*bitbucket.PullRequest
		Comments []bitbucket.Comment `json:"comments,omitempty"`
	}{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().BoolVarP(&web, "web", "w", false, "Open the pull request in a browser")
	cmd.Flags().BoolVarP(&withComments, "comments", "c", false, "Include comments")
	cmd.Flags().IntVarP(&limit, "limit", "L", 100, "Maximum number of comments")
	return cmd
}

func newCmdStatus(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show pull requests relevant to you",
		Long:  "Show the open pull request for the current branch, pull requests you authored, and pull requests awaiting your review.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			app, err := f.App()
			if err != nil {
				return err
			}
			if err := app.RequireCloud("pull request status"); err != nil {
				return err
			}
			ref, err := app.ResolveRepo(ctx, repoFlag)
			if err != nil {
				return err
			}
			result := struct {
				CurrentBranch   *bitbucket.PullRequest  `json:"currentBranch,omitempty"`
				CreatedByYou    []bitbucket.PullRequest `json:"createdByYou"`
				ReviewRequested []bitbucket.PullRequest `json:"reviewRequested"`
			}{
				CreatedByYou:    []bitbucket.PullRequest{},
				ReviewRequested: []bitbucket.PullRequest{},
			}

			if branch, err := git.CurrentBranch(ctx); err == nil {
				q := url.Values{
					"state": []string{"OPEN"},
					"q":     []string{fmt.Sprintf(`source.branch.name="%s"`, escapeQueryValue(branch))},
				}
				prs, err := app.Client.ListPullRequests(ctx, ref.Owner, ref.Slug, q, 1)
				if err != nil {
					return err
				}
				if len(prs) > 0 {
					result.CurrentBranch = &prs[0]
				}
			}

			me, err := app.Client.ResolveUserUUID(ctx, "@me")
			if err != nil {
				return fmt.Errorf("resolve your account: %w", err)
			}
			authored, err := app.Client.ListPullRequests(ctx, ref.Owner, ref.Slug, url.Values{
				"state": []string{"OPEN"},
				"q":     []string{fmt.Sprintf(`author.uuid="%s"`, escapeQueryValue(me))},
			}, limit)
			if err != nil {
				return err
			}
			reviewed, err := app.Client.ListPullRequests(ctx, ref.Owner, ref.Slug, url.Values{
				"state": []string{"OPEN"},
				"q":     []string{fmt.Sprintf(`reviewers.uuid="%s"`, escapeQueryValue(me))},
			}, limit)
			if err != nil {
				return err
			}
			if authored != nil {
				result.CreatedByYou = authored
			}
			if reviewed != nil {
				result.ReviewRequested = reviewed
			}

			if out.IsJSON() {
				return out.Print(app.IO.Out, result)
			}

			cs := app.IO.ColorScheme()
			if result.CurrentBranch != nil {
				fmt.Fprintln(app.IO.Out, cs.Bold("Current branch"))
				renderStatusTable(app, []bitbucket.PullRequest{*result.CurrentBranch})
				fmt.Fprintln(app.IO.Out)
			} else {
				fmt.Fprintln(app.IO.Out, "There is no open pull request for the current branch.")
				fmt.Fprintln(app.IO.Out)
			}
			fmt.Fprintln(app.IO.Out, cs.Bold("Created by you"))
			if len(authored) == 0 {
				fmt.Fprintln(app.IO.Out, "  You have no open pull requests.")
			} else {
				renderStatusTable(app, authored)
			}
			fmt.Fprintln(app.IO.Out)
			fmt.Fprintln(app.IO.Out, cs.Bold("Review requested"))
			if len(reviewed) == 0 {
				fmt.Fprintln(app.IO.Out, "  No pull requests are awaiting your review.")
			} else {
				renderStatusTable(app, reviewed)
			}
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(struct {
		CurrentBranch   *bitbucket.PullRequest  `json:"currentBranch,omitempty"`
		CreatedByYou    []bitbucket.PullRequest `json:"createdByYou"`
		ReviewRequested []bitbucket.PullRequest `json:"reviewRequested"`
	}{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().IntVarP(&limit, "limit", "L", 30, "Maximum number of pull requests per section (0 for all)")
	return cmd
}

func renderStatusTable(app *cmdutil.App, prs []bitbucket.PullRequest) {
	t := tableprinter.New(app.IO).Header("ID", "TITLE", "BRANCH", "STATE")
	for _, pr := range prs {
		t.AddRow(
			strconv.Itoa(pr.ID),
			text.Truncate(pr.Title, 60),
			text.Truncate(pr.SourceBranch(), 30),
			strings.ToLower(pr.State),
		)
	}
	_ = t.Render()
}

func newCmdEdit(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, title, body, bodyFile, base string
	var editor, draft, ready bool
	var reviewers []string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "edit [ID]",
		Short: "Edit a pull request",
		Long:  "Change a pull request's title, description, base branch, reviewers, or draft state.",
		Args:  cobra.MaximumNArgs(1),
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
			if draft && ready {
				return fmt.Errorf("--draft and --ready are mutually exclusive")
			}
			id, pr, err := resolvePullRequest(ctx, app, ref, firstArg(args))
			if err != nil {
				return err
			}

			in := bitbucket.UpdatePullRequestInput{}
			if cmd.Flags().Changed("title") {
				value := strings.TrimSpace(title)
				if value == "" {
					return fmt.Errorf("title cannot be empty")
				}
				in.Title = &value
			}
			if bodyFile != "" {
				value, err := readBody(bodyFile, app.IO.In)
				if err != nil {
					return err
				}
				in.Description = &value
			} else if cmd.Flags().Changed("body") {
				value := body
				in.Description = &value
			}
			if cmd.Flags().Changed("base") {
				value := strings.TrimSpace(base)
				if value == "" {
					return fmt.Errorf("--base cannot be empty")
				}
				in.DestinationBranch = &value
			}
			if cmd.Flags().Changed("draft") || cmd.Flags().Changed("ready") {
				value := draft && !ready
				in.Draft = &value
			}
			if len(reviewers) > 0 {
				uuids := make([]string, 0, len(reviewers))
				for _, reviewer := range reviewers {
					uuid, err := app.Client.ResolveUserUUID(ctx, reviewer)
					if err != nil {
						return fmt.Errorf("resolve reviewer %q: %w", reviewer, err)
					}
					uuids = append(uuids, uuid)
				}
				in.Reviewers = &uuids
			}
			if editor {
				initial := pr.Title
				if current := strings.TrimSpace(pr.Body()); current != "" {
					initial += "\n\n" + current
				}
				edited, err := app.EditText(ctx, initial)
				if err != nil {
					return err
				}
				newTitle, newBody := parsePullRequestTemplate(edited)
				if newTitle == "" {
					return fmt.Errorf("title cannot be empty")
				}
				if in.Title == nil || *in.Title != newTitle {
					in.Title = &newTitle
				}
				if in.Description == nil || *in.Description != newBody {
					in.Description = &newBody
				}
			}
			if in.Title == nil && in.Description == nil && in.DestinationBranch == nil && in.Draft == nil && in.Reviewers == nil {
				return fmt.Errorf("nothing to update: pass --title, --body, --base, --draft, --ready, --reviewer, or --editor")
			}
			updated, err := app.Client.UpdatePullRequest(ctx, ref.Owner, ref.Slug, id, in)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, updated)
			}
			fmt.Fprintf(app.IO.Out, "Updated pull request #%d\n%s\n", id, pullRequestURL(app, ref, updated))
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.PullRequest{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVarP(&title, "title", "t", "", "New title")
	cmd.Flags().StringVarP(&body, "body", "b", "", "New description")
	cmd.Flags().StringVarP(&bodyFile, "body-file", "F", "", "Read the description from a file (- for stdin)")
	cmd.Flags().StringVarP(&base, "base", "B", "", "New destination branch")
	cmd.Flags().StringArrayVarP(&reviewers, "reviewer", "r", nil, "Replace reviewers with these usernames (repeatable)")
	cmd.Flags().BoolVar(&draft, "draft", false, "Mark the pull request as draft")
	cmd.Flags().BoolVar(&ready, "ready", false, "Mark the pull request as ready for review")
	cmd.Flags().BoolVar(&editor, "editor", false, "Edit the title and description in an editor")
	return cmd
}

func newCmdReady(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "ready [ID]",
		Short: "Mark a draft pull request as ready for review",
		Args:  cobra.MaximumNArgs(1),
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
			id, _, err := resolvePullRequest(ctx, app, ref, firstArg(args))
			if err != nil {
				return err
			}
			ready := false
			pr, err := app.Client.UpdatePullRequest(ctx, ref.Owner, ref.Slug, id, bitbucket.UpdatePullRequestInput{Draft: &ready})
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, pr)
			}
			fmt.Fprintf(app.IO.Out, "Marked pull request #%d as ready for review\n", id)
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.PullRequest{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	return cmd
}

func newCmdCreate(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, title, body, bodyFile, base, head string
	var closeSource, draft, fill, web, update, editor bool
	var reviewers []string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a pull request",
		Long: "Open a pull request from the current branch (or --head) into the repository default branch (or --base).\n\n" +
			"Fails if a pull request is already open for the same source and destination: Bitbucket Cloud would\n" +
			"silently update that pull request instead of creating a new one. Pass --update to change it on purpose.",
		Args: cobra.NoArgs,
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
			repository, err := app.Client.GetRepository(ctx, ref.Owner, ref.Slug)
			if err != nil {
				return err
			}

			source := head
			if source == "" {
				source, err = git.CurrentBranch(ctx)
				if err != nil {
					return fmt.Errorf("could not determine the current branch: %w", err)
				}
			}
			destination := base
			if destination == "" {
				destination = defaultBranch(repository)
			}
			if destination == "" {
				branch, branchErr := app.Client.DefaultBranch(ctx, ref.Owner, ref.Slug)
				if branchErr != nil {
					return fmt.Errorf("could not determine the default branch: pass --base (%v)", branchErr)
				}
				destination = branch
			}
			if destination == "" {
				return fmt.Errorf("could not determine the default branch: pass --base")
			}
			if source == destination {
				return fmt.Errorf("source and destination branches are both %q", source)
			}

			// Bitbucket Cloud answers a second POST for the same source and
			// destination by silently UPDATING the open pull request, so a
			// "create" would overwrite its title and description. Refuse unless
			// the caller asked for an update.
			existing, err := app.Client.FindOpenPullRequestBetween(ctx, ref.Owner, ref.Slug, source, destination)
			if err != nil {
				return fmt.Errorf("check for an open pull request: %w", err)
			}
			if existing != nil && !update {
				return fmt.Errorf("pull request #%d is already open for %s -> %s\n%s\nPass --update to change its title or description",
					existing.ID, source, destination, pullRequestURL(app, ref, existing))
			}
			if existing == nil && update {
				return fmt.Errorf("no open pull request found for %s -> %s to update", source, destination)
			}

			// --fill reads the branch the pull request is about: with --head that
			// is not necessarily the branch checked out in this clone.
			fillRef := "HEAD"
			if fill && head != "" && (title == "" || (body == "" && bodyFile == "")) {
				fillRef, err = git.BranchRef(ctx, head)
				if err != nil {
					return fmt.Errorf("--fill: %w", err)
				}
			}

			if fill && title == "" {
				title, err = git.CommitSubject(ctx, fillRef)
				if err != nil {
					return err
				}
			}

			bodySet := bodyFile != "" || cmd.Flags().Changed("body") || fill || editor
			if bodyFile != "" {
				body, err = readBody(bodyFile, app.IO.In)
				if err != nil {
					return err
				}
			} else if fill && body == "" {
				body, err = git.CommitBody(ctx, fillRef)
				if err != nil {
					return err
				}
			}

			if editor {
				initial := title
				if body != "" {
					initial += "\n\n" + body
				}
				edited, err := app.EditText(ctx, initial)
				if err != nil {
					return err
				}
				title, body = parsePullRequestTemplate(edited)
			}

			if title == "" {
				title, err = app.PromptText("Title")
				if err != nil || strings.TrimSpace(title) == "" {
					return fmt.Errorf("title is required: pass --title")
				}
				title = strings.TrimSpace(title)
			}

			uuids := make([]string, 0, len(reviewers))
			for _, reviewer := range reviewers {
				uuid, err := app.Client.ResolveUserUUID(ctx, reviewer)
				if err != nil {
					return fmt.Errorf("resolve reviewer %q: %w", reviewer, err)
				}
				uuids = append(uuids, uuid)
			}

			if existing != nil {
				in := bitbucket.UpdatePullRequestInput{Title: &title}
				if bodySet {
					in.Description = &body
				}
				if cmd.Flags().Changed("close-source-branch") {
					in.CloseSourceBranch = &closeSource
				}
				if cmd.Flags().Changed("draft") {
					in.Draft = &draft
				}
				if len(uuids) > 0 {
					in.Reviewers = &uuids
				}
				pr, err := app.Client.UpdatePullRequest(ctx, ref.Owner, ref.Slug, existing.ID, in)
				if err != nil {
					return err
				}
				if out.IsJSON() {
					return out.Print(app.IO.Out, pr)
				}
				fmt.Fprintf(app.IO.Out, "Updated pull request #%d\n%s\n", pr.ID, pullRequestURL(app, ref, pr))
				return nil
			}

			pr, err := app.Client.CreatePullRequest(ctx, ref.Owner, ref.Slug, bitbucket.CreatePullRequestInput{
				Title:             title,
				Description:       body,
				SourceBranch:      source,
				DestinationBranch: destination,
				CloseSourceBranch: closeSource,
				Draft:             draft,
				Reviewers:         uuids,
			})
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, pr)
			}
			htmlURL := pullRequestURL(app, ref, pr)
			fmt.Fprintf(app.IO.Out, "Created pull request #%d\n%s\n", pr.ID, htmlURL)
			if web {
				return app.OpenBrowser(htmlURL)
			}
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.PullRequest{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVarP(&title, "title", "t", "", "Pull request title")
	cmd.Flags().StringVarP(&body, "body", "b", "", "Pull request description")
	cmd.Flags().StringVarP(&bodyFile, "body-file", "F", "", "Read the description from a file (- for stdin)")
	cmd.Flags().StringVarP(&base, "base", "B", "", "Destination branch")
	cmd.Flags().StringVarP(&head, "head", "H", "", "Source branch")
	cmd.Flags().StringArrayVarP(&reviewers, "reviewer", "r", nil, "Request a review from a username (repeatable)")
	cmd.Flags().BoolVar(&closeSource, "close-source-branch", false, "Close the source branch after merging")
	cmd.Flags().BoolVar(&draft, "draft", false, "Create as a draft pull request")
	cmd.Flags().BoolVarP(&fill, "fill", "f", false, "Use the subject and body of the last commit on the source branch")
	cmd.Flags().BoolVar(&editor, "editor", false, "Open an editor to write the title and description")
	cmd.Flags().BoolVarP(&web, "web", "w", false, "Open the pull request in a browser")
	cmd.Flags().BoolVar(&update, "update", false, "Update the pull request already open for the same branches instead of failing")
	return cmd
}

func newCmdCheckout(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	cmd := &cobra.Command{
		Use:   "checkout [ID]",
		Short: "Check out a pull request branch",
		Args:  cobra.MaximumNArgs(1),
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
			id, pr, err := resolvePullRequest(ctx, app, ref, firstArg(args))
			if err != nil {
				return err
			}
			branch := pr.SourceBranch()
			if branch == "" {
				return fmt.Errorf("pull request #%d has no source branch", id)
			}
			if git.BranchExists(ctx, branch) {
				if err := git.Checkout(ctx, branch); err != nil {
					return err
				}
				fmt.Fprintf(app.IO.Out, "Switched to branch %s (pull request #%d)\n", branch, id)
				return nil
			}

			remote := "origin"
			if pr.Source.Repository != nil && pr.Destination != nil && pr.Destination.Repository != nil {
				if !strings.EqualFold(pr.Source.Repository.UUID, pr.Destination.Repository.UUID) {
					if cloneURL := pr.Source.Repository.CloneURL("https"); cloneURL != "" {
						name := sanitizeRemoteName(pr.Source.Repository.OwnerName())
						if git.RemoteExists(ctx, name) {
							remote = name
						} else if err := git.AddRemote(ctx, name, cloneURL); err == nil {
							remote = name
						} else {
							remote = cloneURL
						}
					}
				}
			}
			refspec := branch + ":" + branch
			if err := git.Fetch(ctx, remote, refspec); err != nil {
				// Bitbucket Cloud exposes pull request heads under
				// refs/pull-requests/<id>/from; fall back to it when the
				// source branch is not fetchable by name (forks, deleted
				// branches).
				prRefspec := fmt.Sprintf("refs/pull-requests/%d/from:%s", id, branch)
				if fallbackErr := git.Fetch(ctx, remote, prRefspec); fallbackErr != nil {
					return err
				}
			}
			if err := git.Checkout(ctx, branch); err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Switched to branch %s (pull request #%d)\n", branch, id)
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	return cmd
}

func newCmdMerge(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, strategy, message string
	var closeSource bool
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "merge [ID]",
		Short: "Merge a pull request",
		Args:  cobra.MaximumNArgs(1),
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
			switch strategy {
			case "merge_commit", "squash", "fast_forward", "squash_fast_forward", "rebase_fast_forward", "rebase_merge":
			default:
				return fmt.Errorf("invalid --strategy %q", strategy)
			}
			id, _, err := resolvePullRequest(ctx, app, ref, firstArg(args))
			if err != nil {
				return err
			}
			pr, err := app.Client.MergePullRequest(ctx, ref.Owner, ref.Slug, id, strategy, message, closeSource)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, pr)
			}
			htmlURL := app.PullRequestHTMLURL(ref, id)
			if pr != nil && pr.Links.HTML.Href != "" {
				htmlURL = pr.Links.HTML.Href
			}
			if pr != nil && pr.Queued {
				fmt.Fprintf(app.IO.Out, "Queued pull request #%d for merge\n%s\n", id, htmlURL)
				return nil
			}
			fmt.Fprintf(app.IO.Out, "Merged pull request #%d\n%s\n", id, htmlURL)
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.PullRequest{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVarP(&strategy, "strategy", "s", "merge_commit", "Merge strategy: merge_commit, squash, fast_forward")
	cmd.Flags().StringVarP(&message, "message", "m", "", "Merge commit message")
	cmd.Flags().BoolVar(&closeSource, "close-source-branch", false, "Close the source branch after merging")
	return cmd
}

func newCmdDecline(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, reason string
	cmd := &cobra.Command{
		Use:     "decline [ID]",
		Aliases: []string{"close"},
		Short:   "Decline a pull request",
		Args:    cobra.MaximumNArgs(1),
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
			id, _, err := resolvePullRequest(ctx, app, ref, firstArg(args))
			if err != nil {
				return err
			}
			if _, err := app.Client.DeclinePullRequest(ctx, ref.Owner, ref.Slug, id); err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Declined pull request #%d\n", id)
			if reason != "" {
				if _, err := app.Client.AddComment(ctx, ref.Owner, ref.Slug, id, "Declined: "+reason); err != nil {
					fmt.Fprintf(app.IO.ErrOut, "Warning: declined, but could not add the reason as a comment: %v\n", err)
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVar(&reason, "reason", "", "Reason for declining (posted as a comment)")
	return cmd
}

func newCmdReopen(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	cmd := &cobra.Command{
		Use:   "reopen [ID]",
		Short: "Reopen a declined pull request",
		Args:  cobra.MaximumNArgs(1),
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
			id, _, err := resolvePullRequest(ctx, app, ref, firstArg(args))
			if err != nil {
				return err
			}
			if _, err := app.Client.SetPullRequestState(ctx, ref.Owner, ref.Slug, id, "OPEN"); err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Reopened pull request #%d\n", id)
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	return cmd
}

func newCmdApprove(f *cmdutil.Factory, approve bool) *cobra.Command {
	var repoFlag string
	use, short := "approve [ID]", "Approve a pull request"
	if !approve {
		use, short = "unapprove [ID]", "Remove your approval from a pull request"
	}
	cmd := &cobra.Command{
		Use:   use,
		Short: short,
		Args:  cobra.MaximumNArgs(1),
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
			id, _, err := resolvePullRequest(ctx, app, ref, firstArg(args))
			if err != nil {
				return err
			}
			if err := app.Client.SetReviewAction(ctx, ref.Owner, ref.Slug, id, "approve", approve); err != nil {
				return err
			}
			if approve {
				fmt.Fprintf(app.IO.Out, "Approved pull request #%d\n", id)
			} else {
				fmt.Fprintf(app.IO.Out, "Removed approval from pull request #%d\n", id)
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	return cmd
}

func newCmdRequestChanges(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var clear bool
	cmd := &cobra.Command{
		Use:   "request-changes [ID]",
		Short: "Request changes on a pull request",
		Args:  cobra.MaximumNArgs(1),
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
			id, _, err := resolvePullRequest(ctx, app, ref, firstArg(args))
			if err != nil {
				return err
			}
			if err := app.Client.SetReviewAction(ctx, ref.Owner, ref.Slug, id, "request-changes", !clear); err != nil {
				return err
			}
			if clear {
				fmt.Fprintf(app.IO.Out, "Cleared change request on pull request #%d\n", id)
			} else {
				fmt.Fprintf(app.IO.Out, "Requested changes on pull request #%d\n", id)
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().BoolVar(&clear, "clear", false, "Clear your change request")
	return cmd
}

func newCmdComment(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, body, bodyFile string
	var editor bool
	var replyTo int
	cmd := &cobra.Command{
		Use:   "comment [ID]",
		Short: "Comment on a pull request",
		Args:  cobra.MaximumNArgs(1),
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
			id, _, err := resolvePullRequest(ctx, app, ref, firstArg(args))
			if err != nil {
				return err
			}
			if bodyFile != "" {
				body, err = readBody(bodyFile, app.IO.In)
				if err != nil {
					return err
				}
			}
			if editor {
				body, err = app.EditText(ctx, body)
				if err != nil {
					return err
				}
			}
			if strings.TrimSpace(body) == "" && !editor {
				body, err = app.PromptText("Comment")
				if err != nil {
					return fmt.Errorf("comment body is required: pass --body or --body-file")
				}
			}
			if strings.TrimSpace(body) == "" {
				return fmt.Errorf("comment body is empty")
			}
			var comment *bitbucket.Comment
			if replyTo > 0 {
				comment, err = app.Client.AddCommentReply(ctx, ref.Owner, ref.Slug, id, replyTo, body)
			} else {
				comment, err = app.Client.AddComment(ctx, ref.Owner, ref.Slug, id, body)
			}
			if err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Commented on pull request #%d\n", id)
			if comment.Links.HTML.Href != "" {
				fmt.Fprintln(app.IO.Out, comment.Links.HTML.Href)
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVarP(&body, "body", "b", "", "Comment body")
	cmd.Flags().StringVarP(&bodyFile, "body-file", "F", "", "Read the comment from a file (- for stdin)")
	cmd.Flags().BoolVar(&editor, "editor", false, "Write the comment in an editor")
	cmd.Flags().IntVar(&replyTo, "reply-to", 0, "Reply to the comment with this ID")
	cmd.AddCommand(
		newCmdCommentEdit(f),
		newCmdCommentDelete(f),
		newCmdCommentResolve(f, true),
		newCmdCommentResolve(f, false),
	)
	return cmd
}

func newCmdComments(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "comments [ID]",
		Short: "List pull request comments",
		Args:  cobra.MaximumNArgs(1),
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
			id, _, err := resolvePullRequest(ctx, app, ref, firstArg(args))
			if err != nil {
				return err
			}
			comments, err := app.Client.ListComments(ctx, ref.Owner, ref.Slug, id, limit)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, comments)
			}
			if len(comments) == 0 {
				fmt.Fprintln(app.IO.Out, "No comments found.")
				return nil
			}
			for _, comment := range comments {
				if comment.Deleted {
					continue
				}
				fmt.Fprintf(app.IO.Out, "%s  %s\n", comment.User.Label(), text.RelativeTime(comment.CreatedOn))
				fmt.Fprintln(app.IO.Out, text.Indent(formatMarkdown(app, strings.TrimSpace(comment.Content.Raw)), "  "))
				fmt.Fprintln(app.IO.Out)
			}
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Comment{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().IntVarP(&limit, "limit", "L", 100, "Maximum number of comments")
	return cmd
}

func newCmdDiff(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var nameOnly bool
	cmd := &cobra.Command{
		Use:   "diff [ID]",
		Short: "Show the diff of a pull request",
		Args:  cobra.MaximumNArgs(1),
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
			id, _, err := resolvePullRequest(ctx, app, ref, firstArg(args))
			if err != nil {
				return err
			}
			return app.WithPager(ctx, func() error {
				if nameOnly {
					var names diffNameWriter
					if err := app.Client.StreamPullRequestDiff(ctx, &names, ref.Owner, ref.Slug, id); err != nil {
						return err
					}
					for _, name := range names.finish() {
						fmt.Fprintln(app.IO.Out, name)
					}
					return nil
				}
				return app.Client.StreamPullRequestDiff(ctx, app.IO.Out, ref.Owner, ref.Slug, id)
			})
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().BoolVar(&nameOnly, "name-only", false, "List only the changed file paths")
	return cmd
}

// diffNameWriter extracts changed file names from a unified diff as it
// streams, without buffering the whole diff.
type diffNameWriter struct {
	buf   []byte
	names []string
	seen  map[string]bool
}

func (d *diffNameWriter) Write(p []byte) (int, error) {
	d.buf = append(d.buf, p...)
	for {
		idx := bytes.IndexByte(d.buf, '\n')
		if idx < 0 {
			break
		}
		d.parseLine(strings.TrimSuffix(string(d.buf[:idx]), "\r"))
		d.buf = d.buf[idx+1:]
	}
	return len(p), nil
}

func (d *diffNameWriter) parseLine(line string) {
	if !strings.HasPrefix(line, "diff --git ") {
		return
	}
	rest := strings.TrimPrefix(line, "diff --git ")
	idx := strings.LastIndex(rest, " b/")
	if idx < 0 {
		return
	}
	name := rest[idx+3:]
	if name == "" {
		return
	}
	if d.seen == nil {
		d.seen = map[string]bool{}
	}
	if !d.seen[name] {
		d.seen[name] = true
		d.names = append(d.names, name)
	}
}

func (d *diffNameWriter) finish() []string {
	if len(d.buf) > 0 {
		d.parseLine(strings.TrimSuffix(string(d.buf), "\r"))
		d.buf = nil
	}
	return d.names
}

func diffFileNames(diff []byte) []string {
	var writer diffNameWriter
	_, _ = writer.Write(diff)
	return writer.finish()
}

func newCmdChecks(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var limit int
	var watch bool
	var interval time.Duration
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "checks [ID]",
		Short: "Show build statuses for a pull request",
		Long: "List the commit statuses reported for the pull request head. Exits 1 when any status failed " +
			"and 8 when checks are still pending (unless --watch waits for them to finish).",
		Args: cobra.MaximumNArgs(1),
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
			id, _, err := resolvePullRequest(ctx, app, ref, firstArg(args))
			if err != nil {
				return err
			}
			if watch && interval <= 0 {
				return fmt.Errorf("--interval must be positive")
			}
			statusLimit := limit
			if watch {
				// Fetch every status so a pending check beyond --limit is not
				// mistaken for a finished suite.
				statusLimit = 0
			}
			var statuses []bitbucket.Status
			for {
				statuses, err = app.Client.ListPullRequestStatuses(ctx, ref.Owner, ref.Slug, id, statusLimit)
				if err != nil {
					return err
				}
				if !watch {
					break
				}
				// No statuses yet right after a push is still pending.
				pending := len(statuses) == 0
				for _, status := range statuses {
					switch strings.ToUpper(status.State) {
					case "INPROGRESS", "PENDING":
						pending = true
					}
				}
				if !pending {
					break
				}
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(interval):
				}
			}
			if out.IsJSON() {
				if err := out.Print(app.IO.Out, statuses); err != nil {
					return err
				}
			} else if len(statuses) == 0 {
				fmt.Fprintln(app.IO.Out, "No checks reported.")
			} else {
				t := tableprinter.New(app.IO).Header("NAME", "STATE", "DESCRIPTION", "URL")
				for _, status := range statuses {
					t.AddRow(status.Name, status.State, text.Truncate(status.Description, 40), status.URL)
				}
				if err := t.Render(); err != nil {
					return err
				}
			}
			failed, pending := 0, 0
			for _, status := range statuses {
				switch strings.ToUpper(status.State) {
				case "FAILED":
					failed++
				case "INPROGRESS", "PENDING":
					pending++
				}
			}
			if failed > 0 {
				return &cmdutil.ExitError{Code: 1, Err: fmt.Errorf("%d check(s) failed", failed)}
			}
			if pending > 0 {
				return &cmdutil.ExitError{Code: 8, Err: fmt.Errorf("%d check(s) still pending", pending)}
			}
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Status{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().IntVarP(&limit, "limit", "L", 100, "Maximum number of statuses")
	cmd.Flags().BoolVar(&watch, "watch", false, "Wait until all checks finish")
	cmd.Flags().DurationVar(&interval, "interval", 5*time.Second, "Polling interval for --watch")
	return cmd
}

func newCmdCommits(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "commits [ID]",
		Short: "List commits in a pull request",
		Args:  cobra.MaximumNArgs(1),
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
			id, _, err := resolvePullRequest(ctx, app, ref, firstArg(args))
			if err != nil {
				return err
			}
			commits, err := app.Client.ListPullRequestCommits(ctx, ref.Owner, ref.Slug, id, limit)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, commits)
			}
			if len(commits) == 0 {
				fmt.Fprintln(app.IO.Out, "No commits found.")
				return nil
			}
			t := tableprinter.New(app.IO).Header("HASH", "MESSAGE", "AUTHOR", "DATE")
			for _, commit := range commits {
				hash := commit.Hash
				if len(hash) > 8 {
					hash = hash[:8]
				}
				t.AddRow(hash, text.Truncate(strings.SplitN(commit.Message, "\n", 2)[0], 60), commit.Author.Label(), text.Date(commit.Date))
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Commit{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().IntVarP(&limit, "limit", "L", 100, "Maximum number of commits")
	return cmd
}

func resolvePullRequest(ctx context.Context, app *cmdutil.App, ref bitbucket.RepoRef, arg string) (int, *bitbucket.PullRequest, error) {
	if arg != "" {
		id, err := strconv.Atoi(arg)
		if err != nil || id <= 0 {
			return 0, nil, fmt.Errorf("invalid pull request ID %q", arg)
		}
		pr, err := app.Client.GetPullRequest(ctx, ref.Owner, ref.Slug, id)
		if err != nil {
			return 0, nil, err
		}
		return id, pr, nil
	}
	branch, err := git.CurrentBranch(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("no pull request ID given: %w", err)
	}
	pr, err := app.Client.FindOpenPullRequestForBranch(ctx, ref.Owner, ref.Slug, branch)
	if err != nil {
		return 0, nil, err
	}
	return pr.ID, pr, nil
}

func pullRequestURL(app *cmdutil.App, ref bitbucket.RepoRef, pr *bitbucket.PullRequest) string {
	if pr != nil && pr.Links.HTML.Href != "" {
		return pr.Links.HTML.Href
	}
	id := 0
	if pr != nil {
		id = pr.ID
	}
	return app.PullRequestHTMLURL(ref, id)
}

func defaultBranch(repository *bitbucket.Repository) string {
	if repository != nil && repository.MainBranch != nil {
		return repository.MainBranch.Label()
	}
	return ""
}

func firstArg(args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	return ""
}

func escapeQueryValue(value string) string {
	return strings.ReplaceAll(value, `"`, `\"`)
}

func nonEmpty(values []string) []string {
	out := values[:0]
	for _, value := range values {
		if value != "" {
			out = append(out, value)
		}
	}
	return out
}

func formatMarkdown(app *cmdutil.App, content string) string {
	if !app.IO.IsStdoutTTY() {
		return content
	}
	return text.RenderMarkdown(content, app.IO.ColorEnabled(), 0)
}

func readBody(path string, stdin io.Reader) (string, error) {
	if path == "-" {
		data, err := io.ReadAll(io.LimitReader(stdin, 4<<20))
		return string(data), err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// parsePullRequestTemplate splits editor output into a title (first line) and
// description (the rest). Keeping the first line strict means an empty title
// is reported instead of silently promoting the body to a title.
func parsePullRequestTemplate(text string) (string, string) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	title := strings.TrimSpace(lines[0])
	body := strings.TrimSpace(strings.Join(lines[1:], "\n"))
	return title, body
}

func sanitizeRemoteName(value string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(value)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	name := strings.Trim(b.String(), "-.")
	if name == "" {
		return "fork"
	}
	return name
}
