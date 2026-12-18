// Package tag implements bk tag commands.
package tag

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/bitbucket"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/cmdutil"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/tableprinter"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/text"
)

// NewCmdTag returns the tag command group.
func NewCmdTag(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tag",
		Short: "Work with repository tags",
	}
	cmd.AddCommand(newCmdList(f), newCmdView(f), newCmdCreate(f), newCmdDelete(f))
	return cmd
}

func newCmdList(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List tags",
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
			tags, err := app.Client.ListTags(ctx, ref.Owner, ref.Slug, limit)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, tags)
			}
			if len(tags) == 0 {
				fmt.Fprintln(app.IO.Out, "No tags found.")
				return nil
			}
			t := tableprinter.New(app.IO).Header("NAME", "COMMIT", "MESSAGE")
			for _, tag := range tags {
				hash := ""
				if tag.Target != nil {
					hash = tag.Target.Hash
					if len(hash) > 8 {
						hash = hash[:8]
					}
				}
				t.AddRow(tag.Name, hash, text.Truncate(tag.Message, 60))
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Tag{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().IntVarP(&limit, "limit", "L", 30, "Maximum number of tags (0 for all)")
	return cmd
}

func newCmdView(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "view NAME",
		Short: "View a tag",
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
			tag, err := app.Client.GetTag(ctx, ref.Owner, ref.Slug, args[0])
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, tag)
			}
			cs := app.IO.ColorScheme()
			fmt.Fprintln(app.IO.Out, cs.Bold(tag.Name))
			if tag.Target != nil {
				fmt.Fprintf(app.IO.Out, "Commit:  %s\n", tag.Target.Hash)
			}
			if tag.Message != "" {
				fmt.Fprintf(app.IO.Out, "Message: %s\n", tag.Message)
			}
			if !tag.Date.IsZero() {
				fmt.Fprintf(app.IO.Out, "Date:    %s\n", text.Date(tag.Date))
			}
			if tag.Links.HTML.Href != "" {
				fmt.Fprintf(app.IO.Out, "URL:     %s\n", tag.Links.HTML.Href)
			}
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Tag{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	return cmd
}

func newCmdCreate(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, target, message string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "create NAME",
		Short: "Create a tag",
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
			tag, err := app.Client.CreateTag(ctx, ref.Owner, ref.Slug, args[0], target, message)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, tag)
			}
			fmt.Fprintf(app.IO.Out, "Created tag %s at %s\n", tag.Name, target)
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Tag{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVar(&target, "target", "", "Commit hash to tag")
	cmd.Flags().StringVarP(&message, "message", "m", "", "Tag message")
	_ = cmd.MarkFlagRequired("target")
	return cmd
}

func newCmdDelete(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete NAME",
		Short: "Delete a tag",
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
			if err := app.Confirm(fmt.Sprintf("Delete tag %s?", args[0]), yes); err != nil {
				return err
			}
			if err := app.Client.DeleteTag(ctx, ref.Owner, ref.Slug, args[0]); err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Deleted tag %s\n", args[0])
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Confirm deletion")
	return cmd
}
