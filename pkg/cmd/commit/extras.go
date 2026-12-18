package commit

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/bitbucket"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/cmdutil"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/tableprinter"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/text"
)

func newCmdList(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "list [REF]",
		Short: "List commits",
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
			revision := ""
			if len(args) == 1 {
				revision = args[0]
			}
			commits, err := app.Client.ListCommits(ctx, ref.Owner, ref.Slug, revision, limit)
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
	cmd.Flags().IntVarP(&limit, "limit", "L", 30, "Maximum number of commits (0 for all)")
	return cmd
}

func newCmdView(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "view COMMIT",
		Short: "View a commit",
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
			commit, err := app.Client.GetCommit(ctx, ref.Owner, ref.Slug, args[0])
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, commit)
			}
			cs := app.IO.ColorScheme()
			fmt.Fprintln(app.IO.Out, cs.Bold(commit.Hash))
			fmt.Fprintf(app.IO.Out, "Author: %s\n", commit.Author.Label())
			if !commit.Date.IsZero() {
				fmt.Fprintf(app.IO.Out, "Date:   %s\n", text.Date(commit.Date))
			}
			fmt.Fprintln(app.IO.Out)
			fmt.Fprintln(app.IO.Out, strings.TrimSpace(commit.Message))
			if commit.Links.HTML.Href != "" {
				fmt.Fprintln(app.IO.Out)
				fmt.Fprintln(app.IO.Out, commit.Links.HTML.Href)
			}
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Commit{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	return cmd
}

func newCmdComment(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "comment",
		Short: "Manage comments on commits",
	}
	cmd.AddCommand(newCmdCommentList(f), newCmdCommentAdd(f), newCmdCommentEdit(f), newCmdCommentDelete(f))
	return cmd
}

func newCmdCommentList(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "list COMMIT",
		Short: "List commit comments",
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
			comments, err := app.Client.ListCommitComments(ctx, ref.Owner, ref.Slug, args[0], limit)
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
			t := tableprinter.New(app.IO).Header("ID", "USER", "COMMENT", "CREATED")
			for _, comment := range comments {
				if comment.Deleted {
					continue
				}
				t.AddRow(strconv.Itoa(comment.ID), comment.User.Label(), text.Truncate(comment.Content.Raw, 60), text.RelativeTime(comment.CreatedOn))
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Comment{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().IntVarP(&limit, "limit", "L", 100, "Maximum number of comments (0 for all)")
	return cmd
}

func newCmdCommentAdd(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, body, bodyFile string
	cmd := &cobra.Command{
		Use:   "add COMMIT",
		Short: "Comment on a commit",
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
			if bodyFile != "" {
				body, err = readBody(bodyFile, app.IO.In)
				if err != nil {
					return err
				}
			}
			if strings.TrimSpace(body) == "" {
				return fmt.Errorf("comment body is required: pass --body or --body-file")
			}
			comment, err := app.Client.AddCommitComment(ctx, ref.Owner, ref.Slug, args[0], body)
			if err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Commented on commit %s (comment %d)\n", args[0], comment.ID)
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVarP(&body, "body", "b", "", "Comment body")
	cmd.Flags().StringVarP(&bodyFile, "body-file", "F", "", "Read the comment from a file (- for stdin)")
	return cmd
}

func newCmdCommentEdit(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, body, bodyFile string
	cmd := &cobra.Command{
		Use:   "edit COMMIT COMMENT_ID",
		Short: "Edit a commit comment",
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
			if bodyFile != "" {
				body, err = readBody(bodyFile, app.IO.In)
				if err != nil {
					return err
				}
			}
			if strings.TrimSpace(body) == "" {
				return fmt.Errorf("comment body is required: pass --body or --body-file")
			}
			id, err := strconv.Atoi(args[1])
			if err != nil || id <= 0 {
				return fmt.Errorf("invalid comment ID %q", args[1])
			}
			if _, err := app.Client.UpdateCommitComment(ctx, ref.Owner, ref.Slug, args[0], id, body); err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Updated comment %d on commit %s\n", id, args[0])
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
		Use:   "delete COMMIT COMMENT_ID",
		Short: "Delete a commit comment",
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
			id, err := strconv.Atoi(args[1])
			if err != nil || id <= 0 {
				return fmt.Errorf("invalid comment ID %q", args[1])
			}
			if err := app.Confirm(fmt.Sprintf("Delete comment %d on commit %s?", id, args[0]), yes); err != nil {
				return err
			}
			if err := app.Client.DeleteCommitComment(ctx, ref.Owner, ref.Slug, args[0], id); err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Deleted comment %d on commit %s\n", id, args[0])
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Confirm deletion")
	return cmd
}

func newCmdReport(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "report",
		Short: "Manage commit reports",
	}
	cmd.AddCommand(newCmdReportList(f), newCmdReportView(f), newCmdReportSet(f), newCmdReportDelete(f))
	return cmd
}

func newCmdReportList(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "list COMMIT",
		Short: "List reports for a commit",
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
			reports, err := app.Client.ListReports(ctx, ref.Owner, ref.Slug, args[0], limit)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, reports)
			}
			if len(reports) == 0 {
				fmt.Fprintln(app.IO.Out, "No reports found.")
				return nil
			}
			t := tableprinter.New(app.IO).Header("UUID", "EXTERNAL ID", "TITLE", "TYPE", "RESULT", "REPORTER")
			for _, report := range reports {
				t.AddRow(report.UUID, report.ExternalID, text.Truncate(report.Title, 40), report.ReportType, report.Result, report.Reporter)
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Report{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().IntVarP(&limit, "limit", "L", 100, "Maximum number of reports (0 for all)")
	return cmd
}

func newCmdReportView(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "view COMMIT REPORT_ID",
		Short: "View a commit report",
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
			report, err := app.Client.GetReport(ctx, ref.Owner, ref.Slug, args[0], args[1])
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, report)
			}
			cs := app.IO.ColorScheme()
			fmt.Fprintln(app.IO.Out, cs.Bold(report.Title))
			fmt.Fprintf(app.IO.Out, "UUID:        %s\n", report.UUID)
			if report.ExternalID != "" {
				fmt.Fprintf(app.IO.Out, "External ID: %s\n", report.ExternalID)
			}
			fmt.Fprintf(app.IO.Out, "Type:        %s\n", report.ReportType)
			fmt.Fprintf(app.IO.Out, "Result:      %s\n", report.Result)
			if report.Reporter != "" {
				fmt.Fprintf(app.IO.Out, "Reporter:    %s\n", report.Reporter)
			}
			if report.Link != "" {
				fmt.Fprintf(app.IO.Out, "Link:        %s\n", report.Link)
			}
			if report.Details != "" {
				fmt.Fprintf(app.IO.Out, "Details:     %s\n", report.Details)
			}
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Report{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	return cmd
}

func newCmdReportSet(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, title, details, reporter, link, logoURL, reportType, result, externalID string
	var dataFlags []string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "set COMMIT REPORT_ID",
		Short: "Create or update a commit report",
		Long:  "Create or update a report identified by REPORT_ID (its external id). Report types: SECURITY, COVERAGE, TEST, BUG. Results: PASSED, FAILED, PENDING.",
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
			if strings.TrimSpace(title) == "" {
				return fmt.Errorf("--title is required")
			}
			if reportType != "" {
				switch strings.ToUpper(reportType) {
				case "SECURITY", "COVERAGE", "TEST", "BUG":
					reportType = strings.ToUpper(reportType)
				default:
					return fmt.Errorf("invalid --report-type %q: use SECURITY, COVERAGE, TEST, or BUG", reportType)
				}
			}
			if result != "" {
				switch strings.ToUpper(result) {
				case "PASSED", "FAILED", "PENDING":
					result = strings.ToUpper(result)
				default:
					return fmt.Errorf("invalid --result %q: use PASSED, FAILED, or PENDING", result)
				}
			}
			var data []bitbucket.ReportData
			for _, pair := range dataFlags {
				key, value, ok := strings.Cut(pair, "=")
				if !ok || key == "" {
					return fmt.Errorf("invalid --data %q: expected KEY=VALUE", pair)
				}
				data = append(data, bitbucket.ReportData{Title: key, Value: value})
			}
			report, err := app.Client.SetReport(ctx, ref.Owner, ref.Slug, args[0], args[1], bitbucket.ReportInput{
				Title:      title,
				Details:    details,
				ExternalID: externalID,
				Reporter:   reporter,
				Link:       link,
				LogoURL:    logoURL,
				ReportType: reportType,
				Result:     result,
				Data:       data,
			})
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, report)
			}
			fmt.Fprintf(app.IO.Out, "Set report %s (%s)\n", args[1], report.Result)
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Report{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVarP(&title, "title", "t", "", "Report title (required)")
	cmd.Flags().StringVar(&reportType, "report-type", "", "Report type: SECURITY, COVERAGE, TEST, BUG")
	cmd.Flags().StringVar(&result, "result", "", "Report result: PASSED, FAILED, PENDING")
	cmd.Flags().StringVar(&details, "details", "", "Report details")
	cmd.Flags().StringVar(&reporter, "reporter", "", "Reporter name")
	cmd.Flags().StringVar(&link, "link", "", "URL with report details")
	cmd.Flags().StringVar(&logoURL, "logo-url", "", "URL of the report logo")
	cmd.Flags().StringVar(&externalID, "external-id", "", "External report ID")
	cmd.Flags().StringArrayVar(&dataFlags, "data", nil, "Report data KEY=VALUE (repeatable)")
	return cmd
}

func newCmdReportDelete(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete COMMIT REPORT_ID",
		Short: "Delete a commit report",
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
			if err := app.Confirm(fmt.Sprintf("Delete report %s from commit %s?", args[1], args[0]), yes); err != nil {
				return err
			}
			if err := app.Client.DeleteReport(ctx, ref.Owner, ref.Slug, args[0], args[1]); err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Deleted report %s\n", args[1])
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Confirm deletion")
	return cmd
}

func newCmdAnnotation(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "annotation",
		Short: "Manage report annotations",
	}
	cmd.AddCommand(newCmdAnnotationList(f), newCmdAnnotationSet(f), newCmdAnnotationDelete(f))
	return cmd
}

func newCmdAnnotationList(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "list COMMIT REPORT_ID",
		Short: "List annotations for a report",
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
			annotations, err := app.Client.ListAnnotations(ctx, ref.Owner, ref.Slug, args[0], args[1], limit)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, annotations)
			}
			if len(annotations) == 0 {
				fmt.Fprintln(app.IO.Out, "No annotations found.")
				return nil
			}
			t := tableprinter.New(app.IO).Header("UUID", "TYPE", "SEVERITY", "PATH", "LINE", "SUMMARY")
			for _, annotation := range annotations {
				line := ""
				if annotation.Line > 0 {
					line = strconv.Itoa(annotation.Line)
				}
				t.AddRow(annotation.UUID, annotation.AnnotationType, annotation.Severity, annotation.Path, line, text.Truncate(annotation.Summary, 50))
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.ReportAnnotation{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().IntVarP(&limit, "limit", "L", 100, "Maximum number of annotations (0 for all)")
	return cmd
}

func newCmdAnnotationSet(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, annotationType, path, summary, details, result, severity, link, externalID string
	var line int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "set COMMIT REPORT_ID ANNOTATION_ID",
		Short: "Create or update a report annotation",
		Long:  "Annotation types: VULNERABILITY, CODE_SMELL, BUG. Results: PASSED, FAILED, SKIPPED, IGNORED. Severities: CRITICAL, HIGH, MEDIUM, LOW.",
		Args:  cobra.ExactArgs(3),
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
			if annotationType != "" {
				switch strings.ToUpper(annotationType) {
				case "VULNERABILITY", "CODE_SMELL", "BUG":
					annotationType = strings.ToUpper(annotationType)
				default:
					return fmt.Errorf("invalid --annotation-type %q", annotationType)
				}
			}
			if result != "" {
				switch strings.ToUpper(result) {
				case "PASSED", "FAILED", "SKIPPED", "IGNORED":
					result = strings.ToUpper(result)
				default:
					return fmt.Errorf("invalid --result %q", result)
				}
			}
			if severity != "" {
				switch strings.ToUpper(severity) {
				case "CRITICAL", "HIGH", "MEDIUM", "LOW":
					severity = strings.ToUpper(severity)
				default:
					return fmt.Errorf("invalid --severity %q", severity)
				}
			}
			annotation, err := app.Client.SetAnnotation(ctx, ref.Owner, ref.Slug, args[0], args[1], args[2], bitbucket.ReportAnnotation{
				ExternalID:     externalID,
				AnnotationType: annotationType,
				Path:           path,
				Line:           line,
				Summary:        summary,
				Details:        details,
				Result:         result,
				Severity:       severity,
				Link:           link,
			})
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, annotation)
			}
			fmt.Fprintf(app.IO.Out, "Set annotation %s on report %s\n", args[2], args[1])
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.ReportAnnotation{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVar(&annotationType, "annotation-type", "", "VULNERABILITY, CODE_SMELL, or BUG")
	cmd.Flags().StringVar(&path, "path", "", "Repository relative file path")
	cmd.Flags().IntVar(&line, "line", 0, "Line number")
	cmd.Flags().StringVar(&summary, "summary", "", "Short summary shown to users")
	cmd.Flags().StringVar(&details, "details", "", "Longer details")
	cmd.Flags().StringVar(&result, "result", "", "PASSED, FAILED, SKIPPED, or IGNORED")
	cmd.Flags().StringVar(&severity, "severity", "", "CRITICAL, HIGH, MEDIUM, or LOW")
	cmd.Flags().StringVar(&link, "link", "", "URL linking to the annotation details")
	cmd.Flags().StringVar(&externalID, "external-id", "", "External annotation ID")
	return cmd
}

func newCmdAnnotationDelete(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete COMMIT REPORT_ID ANNOTATION_ID",
		Short: "Delete a report annotation",
		Args:  cobra.ExactArgs(3),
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
			if err := app.Confirm(fmt.Sprintf("Delete annotation %s?", args[2]), yes); err != nil {
				return err
			}
			if err := app.Client.DeleteAnnotation(ctx, ref.Owner, ref.Slug, args[0], args[1], args[2]); err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Deleted annotation %s\n", args[2])
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Confirm deletion")
	return cmd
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
