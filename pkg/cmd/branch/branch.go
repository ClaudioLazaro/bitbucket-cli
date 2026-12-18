// Package branch implements bk branch commands, including branch restrictions.
package branch

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/bitbucket"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/cmdutil"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/tableprinter"
)

// NewCmdBranch returns the branch command group.
func NewCmdBranch(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "branch",
		Short: "Work with branches and branch restrictions",
	}
	cmd.AddCommand(newCmdList(f), newCmdCreate(f), newCmdDelete(f), newCmdModel(f), newCmdRestriction(f))
	return cmd
}

func newCmdList(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List branches",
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
			branches, err := app.Client.ListBranches(ctx, ref.Owner, ref.Slug, limit)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, branches)
			}
			if len(branches) == 0 {
				fmt.Fprintln(app.IO.Out, "No branches found.")
				return nil
			}
			t := tableprinter.New(app.IO).Header("NAME", "COMMIT", "DEFAULT")
			for _, item := range branches {
				hash := item.LatestCommit
				if item.Target != nil && item.Target.Hash != "" {
					hash = item.Target.Hash
				}
				if len(hash) > 8 {
					hash = hash[:8]
				}
				t.AddRow(item.Label(), hash, strconv.FormatBool(item.IsDefault))
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Branch{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().IntVarP(&limit, "limit", "L", 30, "Maximum number of branches (0 for all)")
	return cmd
}

func newCmdCreate(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, from, target string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "create NAME",
		Short: "Create a branch",
		Long:  "Create a branch from a commit hash or from another branch (default: the repository default branch).",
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
			name := strings.TrimSpace(args[0])
			if name == "" {
				return fmt.Errorf("branch name is required")
			}
			targetHash := strings.TrimSpace(target)
			if targetHash == "" {
				fromBranch := strings.TrimSpace(from)
				if fromBranch == "" {
					repository, err := app.Client.GetRepository(ctx, ref.Owner, ref.Slug)
					if err != nil {
						return err
					}
					if repository.MainBranch != nil {
						fromBranch = repository.MainBranch.Label()
					}
					if fromBranch == "" {
						if branch, branchErr := app.Client.DefaultBranch(ctx, ref.Owner, ref.Slug); branchErr == nil {
							fromBranch = branch
						}
					}
					if fromBranch == "" {
						return fmt.Errorf("could not determine the default branch: pass --from or --target")
					}
				}
				source, err := app.Client.GetBranch(ctx, ref.Owner, ref.Slug, fromBranch)
				if err != nil {
					return err
				}
				if source.Target != nil && source.Target.Hash != "" {
					targetHash = source.Target.Hash
				}
				if targetHash == "" {
					targetHash = source.LatestCommit
				}
				if targetHash == "" {
					return fmt.Errorf("could not determine the commit for branch %q", fromBranch)
				}
			}
			branch, err := app.Client.CreateBranch(ctx, ref.Owner, ref.Slug, name, targetHash)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, branch)
			}
			fmt.Fprintf(app.IO.Out, "Created branch %s at %s\n", name, shortHash(targetHash))
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Branch{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVar(&from, "from", "", "Branch to create the new branch from (default: repository default branch)")
	cmd.Flags().StringVar(&target, "target", "", "Commit hash to point the new branch at")
	return cmd
}

func newCmdDelete(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete NAME",
		Short: "Delete a branch",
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
			if err := app.Confirm(fmt.Sprintf("Delete branch %s?", args[0]), yes); err != nil {
				return err
			}
			if err := app.Client.DeleteBranch(ctx, ref.Owner, ref.Slug, args[0]); err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Deleted branch %s\n", args[0])
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Confirm deletion")
	return cmd
}

func shortHash(hash string) string {
	if len(hash) > 8 {
		return hash[:8]
	}
	return hash
}

func newCmdRestriction(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "restriction",
		Short: "Manage branch restrictions",
	}
	cmd.AddCommand(newCmdRestrictionList(f), newCmdRestrictionCreate(f), newCmdRestrictionDelete(f))
	return cmd
}

func newCmdRestrictionList(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List branch restrictions",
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
			rules, err := app.Client.ListBranchRestrictions(ctx, ref.Owner, ref.Slug, limit)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, rules)
			}
			if len(rules) == 0 {
				fmt.Fprintln(app.IO.Out, "No branch restrictions found.")
				return nil
			}
			t := tableprinter.New(app.IO).Header("ID", "KIND", "PATTERN", "MATCH", "VALUE")
			for _, rule := range rules {
				value := ""
				if rule.Value != nil {
					value = strconv.Itoa(*rule.Value)
				}
				t.AddRow(strconv.Itoa(rule.ID), rule.Kind, rule.Pattern, rule.BranchMatchKind, value)
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.BranchRestriction{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().IntVarP(&limit, "limit", "L", 100, "Maximum number of rules (0 for all)")
	return cmd
}

func newCmdRestrictionCreate(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, kind, pattern, matchKind string
	var value int
	var users, groups []string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a branch restriction",
		Long:  "Create a branch restriction. Common kinds: push, delete, force, restrict_merges, require_approvals_to_merge, require_passing_builds_to_merge.",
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
			uuids := make([]string, 0, len(users))
			for _, user := range users {
				uuid, err := app.Client.ResolveUserUUID(ctx, user)
				if err != nil {
					return fmt.Errorf("resolve user %q: %w", user, err)
				}
				uuids = append(uuids, uuid)
			}
			var valuePtr *int
			if cmd.Flags().Changed("value") {
				valuePtr = &value
			}
			rule, err := app.Client.CreateBranchRestriction(ctx, ref.Owner, ref.Slug, bitbucket.CreateBranchRestrictionInput{
				Kind:            kind,
				Pattern:         pattern,
				BranchMatchKind: matchKind,
				Value:           valuePtr,
				Users:           uuids,
				Groups:          groups,
			})
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, rule)
			}
			fmt.Fprintf(app.IO.Out, "Created branch restriction %d (%s on %s)\n", rule.ID, rule.Kind, rule.Pattern)
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.BranchRestriction{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVar(&kind, "kind", "", "Restriction kind")
	cmd.Flags().StringVar(&pattern, "pattern", "", "Branch pattern")
	cmd.Flags().StringVar(&matchKind, "match", "glob", "Pattern match kind: glob, regex, branching_model")
	cmd.Flags().IntVar(&value, "value", 0, "Numeric value for the restriction (e.g. approvals required)")
	cmd.Flags().StringArrayVar(&users, "user", nil, "User allowed or required by the rule (repeatable)")
	cmd.Flags().StringArrayVar(&groups, "group", nil, "Group slug allowed or required by the rule (repeatable)")
	_ = cmd.MarkFlagRequired("kind")
	_ = cmd.MarkFlagRequired("pattern")
	return cmd
}

func newCmdRestrictionDelete(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete ID",
		Short: "Delete a branch restriction",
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
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("invalid restriction ID %q", args[0])
			}
			if err := app.Confirm(fmt.Sprintf("Delete branch restriction %d?", id), yes); err != nil {
				return err
			}
			if err := app.Client.DeleteBranchRestriction(ctx, ref.Owner, ref.Slug, id); err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Deleted branch restriction %d\n", id)
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Confirm deletion")
	return cmd
}

func newCmdModel(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var settings, effective bool
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "model",
		Short: "Show the repository branching model",
		Long:  "Show the branching model (branch types, development and production branches). Use --settings for the raw settings or --effective for the effective model.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			app, err := f.App()
			if err != nil {
				return err
			}
			if settings && effective {
				return fmt.Errorf("--settings and --effective are mutually exclusive")
			}
			ref, err := app.ResolveRepo(ctx, repoFlag)
			if err != nil {
				return err
			}
			if settings {
				raw, err := app.Client.GetBranchingModelSettings(ctx, ref.Owner, ref.Slug)
				if err != nil {
					return err
				}
				return out.Print(app.IO.Out, raw)
			}
			model, err := app.Client.GetBranchingModel(ctx, ref.Owner, ref.Slug, effective)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, model)
			}
			cs := app.IO.ColorScheme()
			describe := func(label string, branch *bitbucket.BranchingModelBranch) {
				if branch == nil {
					return
				}
				name := branch.Name
				if branch.UseMainbranch {
					name = "main branch"
				}
				if name == "" {
					name = "(unset)"
				}
				fmt.Fprintf(app.IO.Out, "%s: %s\n", label, name)
			}
			describe(cs.Bold("Development"), model.Development)
			describe(cs.Bold("Production"), model.Production)
			if len(model.BranchTypes) > 0 {
				fmt.Fprintln(app.IO.Out, "Branch types:")
				for _, branchType := range model.BranchTypes {
					fmt.Fprintf(app.IO.Out, "  %-8s %s\n", branchType.Kind, branchType.Prefix)
				}
			}
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.BranchingModel{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().BoolVar(&settings, "settings", false, "Show the raw branching model settings")
	cmd.Flags().BoolVar(&effective, "effective", false, "Show the effective branching model")
	return cmd
}
