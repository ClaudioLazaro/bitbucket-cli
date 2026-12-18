package cmdutil

import (
	"strings"

	"github.com/spf13/cobra"
)

// CompletionFunc is the signature shared by ValidArgsFunction and flag
// completion callbacks.
type CompletionFunc func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective)

func filterPrefix(values []string, prefix string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value != "" && strings.HasPrefix(value, prefix) {
			out = append(out, value)
		}
	}
	return out
}

// CompleteWorkspaces completes Cloud workspace slugs and Data Center project
// keys for the active host.
func CompleteWorkspaces(f *Factory) CompletionFunc {
	return func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		app, err := f.App()
		if err != nil || app.Client == nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		if app.IsCloud() {
			workspaces, err := app.Client.ListWorkspaces(cmd.Context(), 100)
			if err != nil {
				return nil, cobra.ShellCompDirectiveNoFileComp
			}
			values := make([]string, 0, len(workspaces))
			for _, workspace := range workspaces {
				values = append(values, workspace.Slug)
			}
			return filterPrefix(values, toComplete), cobra.ShellCompDirectiveNoFileComp
		}
		projects, err := app.Client.ListProjects(cmd.Context(), "", 100)
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		values := make([]string, 0, len(projects))
		for _, project := range projects {
			values = append(values, project.Key)
		}
		return filterPrefix(values, toComplete), cobra.ShellCompDirectiveNoFileComp
	}
}

// CompleteBranches completes branch names for the selected repository.
func CompleteBranches(f *Factory, repoFlag *string) CompletionFunc {
	return func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		app, err := f.App()
		if err != nil || app.Client == nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		override := ""
		if repoFlag != nil {
			override = *repoFlag
		}
		ref, err := app.ResolveRepo(cmd.Context(), override)
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		branches, err := app.Client.ListBranches(cmd.Context(), ref.Owner, ref.Slug, 100)
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		values := make([]string, 0, len(branches))
		for _, branch := range branches {
			values = append(values, branch.Label())
		}
		return filterPrefix(values, toComplete), cobra.ShellCompDirectiveNoFileComp
	}
}
