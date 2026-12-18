package repo

import (
	"fmt"
	"net/url"

	"github.com/spf13/cobra"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/bitbucket"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/cmdutil"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/tableprinter"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/text"
)

func newCmdWatchers(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "watchers",
		Short: "List users watching a repository",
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
			watchers, err := app.Client.ListWatchers(ctx, ref.Owner, ref.Slug, limit)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, watchers)
			}
			if len(watchers) == 0 {
				fmt.Fprintln(app.IO.Out, "No watchers found.")
				return nil
			}
			t := tableprinter.New(app.IO).Header("NAME", "USERNAME", "UUID")
			for _, watcher := range watchers {
				username := watcher.Username
				if username == "" {
					username = watcher.Nickname
				}
				t.AddRow(watcher.Label(), username, watcher.UUID)
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Account{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().IntVarP(&limit, "limit", "L", 100, "Maximum number of watchers (0 for all)")
	return cmd
}

func newCmdForks(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, role, sortBy string
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "forks",
		Short: "List forks of a repository",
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
			q := url.Values{}
			if role != "" {
				q.Set("role", role)
			}
			if sortBy != "" {
				q.Set("sort", sortBy)
			}
			forks, err := app.Client.ListForks(ctx, ref.Owner, ref.Slug, q, limit)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, forks)
			}
			if len(forks) == 0 {
				fmt.Fprintln(app.IO.Out, "No forks found.")
				return nil
			}
			t := tableprinter.New(app.IO).Header("NAME", "VISIBILITY", "UPDATED", "DESCRIPTION")
			for _, repo := range forks {
				t.AddRow(repo.NameWithOwner(), visibility(repo.IsPrivate), text.RelativeTime(repo.UpdatedOn), text.Truncate(repo.Description, 60))
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Repository{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVar(&role, "role", "", "Filter by role: owner, admin, contributor, member")
	cmd.Flags().StringVar(&sortBy, "sort", "", "Sort field (for example -updated_on)")
	cmd.Flags().IntVarP(&limit, "limit", "L", 30, "Maximum number of forks (0 for all)")
	return cmd
}
