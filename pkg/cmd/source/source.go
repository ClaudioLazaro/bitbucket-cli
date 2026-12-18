// Package source implements bk source commands for repository files and diffs.
package source

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/bitbucket"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/cmdutil"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/tableprinter"
)

// NewCmdSource returns the source command group.
func NewCmdSource(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "source",
		Short: "Inspect repository files, diffs, and patches",
		Long:  "List files and directories, read raw file contents, and stream diffs or patches between revisions (Bitbucket Cloud).",
	}
	cmd.AddCommand(newCmdList(f), newCmdCat(f), newCmdDiff(f, false), newCmdDiff(f, true))
	return cmd
}

func newCmdList(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "list REF [PATH]",
		Short: "List files and directories at a revision",
		Args:  cobra.RangeArgs(1, 2),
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
			path := ""
			if len(args) == 2 {
				path = args[1]
			}
			entries, err := app.Client.ListSource(ctx, ref.Owner, ref.Slug, args[0], path, limit)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, entries)
			}
			if len(entries) == 0 {
				fmt.Fprintln(app.IO.Out, "No files found.")
				return nil
			}
			t := tableprinter.New(app.IO).Header("TYPE", "PATH", "SIZE")
			for _, entry := range entries {
				kind := "file"
				if entry.Type == "commit_directory" {
					kind = "dir"
				}
				size := ""
				if entry.Size > 0 {
					size = strconv.FormatInt(entry.Size, 10)
				}
				t.AddRow(kind, entry.Path, size)
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.SourceEntry{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().IntVarP(&limit, "limit", "L", 100, "Maximum number of entries (0 for all)")
	return cmd
}

func newCmdCat(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	cmd := &cobra.Command{
		Use:   "cat REF PATH",
		Short: "Print the raw contents of a file at a revision",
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
			return app.WithPager(ctx, func() error {
				return app.Client.StreamSourceFile(ctx, app.IO.Out, ref.Owner, ref.Slug, args[0], args[1])
			})
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	return cmd
}

func newCmdDiff(f *cmdutil.Factory, patch bool) *cobra.Command {
	var repoFlag string
	use, short := "diff SPEC", "Show the diff between two revisions (for example main..feature)"
	if patch {
		use, short = "patch SPEC", "Show the patch between two revisions"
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
			return app.WithPager(ctx, func() error {
				return app.Client.StreamSourceDiff(ctx, app.IO.Out, ref.Owner, ref.Slug, args[0], patch)
			})
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	return cmd
}
