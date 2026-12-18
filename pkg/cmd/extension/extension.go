// Package extension implements bk extension commands.
package extension

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/cmdutil"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/tableprinter"
)

// NewCmdExtension returns the extension command group.
func NewCmdExtension(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "extension",
		Aliases: []string{"ext"},
		Short:   "Manage bk extensions",
		Long:    "Install, list, upgrade, and remove extensions. An extension is a git repository with an executable named bk-<name> at its root; `bk <name>` runs it, and PATH is searched as a fallback.",
	}
	cmd.AddCommand(newCmdList(f), newCmdInstall(f), newCmdUpgrade(f), newCmdRemove(f))
	return cmd
}

func newCmdList(f *cmdutil.Factory) *cobra.Command {
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List installed extensions",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			extensions, err := cmdutil.ListExtensions(cmd.Context())
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(f.IO.Out, extensions)
			}
			if len(extensions) == 0 {
				fmt.Fprintln(f.IO.Out, "No extensions installed.")
				return nil
			}
			t := tableprinter.New(f.IO).Header("NAME", "URL", "PATH")
			for _, ext := range extensions {
				t.AddRow(ext.Name, ext.URL, ext.Path)
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(cmdutil.Extension{})...)
	return cmd
}

func newCmdInstall(f *cmdutil.Factory) *cobra.Command {
	var name string
	var force bool
	cmd := &cobra.Command{
		Use:   "install REPOSITORY",
		Short: "Install an extension",
		Long:  "Clone an extension repository into the bk extensions directory. REPOSITORY can be a git URL, OWNER/REPO (Bitbucket Cloud), or HOST/OWNER/REPO.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ext, err := cmdutil.InstallExtension(cmd.Context(), args[0], name, force, f.IO.Out, f.IO.ErrOut)
			if err != nil {
				return err
			}
			fmt.Fprintf(f.IO.Out, "Installed extension bk-%s (%s)\n", ext.Name, ext.Path)
			return nil
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "Extension name (default: repository name)")
	cmd.Flags().BoolVar(&force, "force", false, "Replace an installed extension")
	return cmd
}

func newCmdUpgrade(f *cmdutil.Factory) *cobra.Command {
	var all bool
	cmd := &cobra.Command{
		Use:   "upgrade [NAME]",
		Short: "Upgrade installed extensions",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 && !all {
				return fmt.Errorf("pass an extension NAME or --all")
			}
			if len(args) == 1 && all {
				return fmt.Errorf("pass either NAME or --all, not both")
			}
			name := ""
			if len(args) == 1 {
				name = args[0]
			}
			return cmdutil.UpgradeExtension(cmd.Context(), name, f.IO.Out, f.IO.ErrOut)
		},
	}
	cmd.Flags().BoolVar(&all, "all", false, "Upgrade every installed extension")
	return cmd
}

func newCmdRemove(f *cmdutil.Factory) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:     "remove NAME",
		Aliases: []string{"uninstall"},
		Short:   "Remove an installed extension",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			if !yes {
				if !f.IO.IsStdinTTY() {
					return fmt.Errorf("pass --yes to confirm in non-interactive mode")
				}
				answer, err := f.IO.ReadLine(fmt.Sprintf("Remove extension bk-%s? [y/N] ", name))
				if err != nil {
					return err
				}
				if !strings.EqualFold(strings.TrimSpace(answer), "y") && !strings.EqualFold(strings.TrimSpace(answer), "yes") {
					return fmt.Errorf("aborted")
				}
			}
			if err := cmdutil.RemoveExtension(name); err != nil {
				return err
			}
			fmt.Fprintf(f.IO.Out, "Removed extension bk-%s\n", name)
			return nil
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Confirm removal")
	return cmd
}
