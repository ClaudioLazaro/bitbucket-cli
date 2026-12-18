// Package webhook implements bk webhook commands.
package webhook

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/bitbucket"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/cmdutil"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/tableprinter"
)

// NewCmdWebhook returns the webhook command group.
func NewCmdWebhook(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "webhook",
		Short: "Manage repository webhooks",
	}
	cmd.AddCommand(newCmdList(f), newCmdView(f), newCmdCreate(f), newCmdEdit(f), newCmdDelete(f))
	return cmd
}

func newCmdEdit(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, targetURL, description, secret string
	var active, editor bool
	var events []string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "edit UUID",
		Short: "Edit a webhook",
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
			in := bitbucket.UpdateWebhookInput{}
			if cmd.Flags().Changed("url") {
				value := targetURL
				in.URL = &value
			}
			if editor && cmd.Flags().Changed("description") {
				return fmt.Errorf("--editor and --description are mutually exclusive")
			}
			if cmd.Flags().Changed("description") {
				value := description
				in.Description = &value
			}
			if editor {
				current, err := app.Client.GetWebhook(ctx, ref.Owner, ref.Slug, args[0])
				if err != nil {
					return err
				}
				edited, err := app.EditText(ctx, current.Description)
				if err != nil {
					return err
				}
				in.Description = &edited
			}
			if cmd.Flags().Changed("active") {
				value := active
				in.Active = &value
			}
			if cmd.Flags().Changed("event") {
				value := events
				in.Events = &value
			}
			if cmd.Flags().Changed("secret") {
				value := secret
				in.Secret = &value
			}
			if in.URL == nil && in.Description == nil && in.Active == nil && in.Events == nil && in.Secret == nil {
				return fmt.Errorf("nothing to update: pass --url, --description, --editor, --active, --event, or --secret")
			}
			hook, err := app.Client.UpdateWebhook(ctx, ref.Owner, ref.Slug, args[0], in)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, hook)
			}
			fmt.Fprintf(app.IO.Out, "Updated webhook %s\n", hook.UUID)
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Webhook{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVar(&targetURL, "url", "", "Webhook target URL")
	cmd.Flags().StringVarP(&description, "description", "d", "", "Webhook description")
	cmd.Flags().BoolVar(&editor, "editor", false, "Edit the webhook description in your editor")
	cmd.Flags().BoolVar(&active, "active", false, "Enable or disable the webhook (--active=false to disable)")
	cmd.Flags().StringArrayVar(&events, "event", nil, "Event to subscribe to (repeatable, replaces the list)")
	cmd.Flags().StringVar(&secret, "secret", "", "Webhook secret")
	return cmd
}

func newCmdList(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List webhooks",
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
			hooks, err := app.Client.ListWebhooks(ctx, ref.Owner, ref.Slug, limit)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, hooks)
			}
			if len(hooks) == 0 {
				fmt.Fprintln(app.IO.Out, "No webhooks found.")
				return nil
			}
			t := tableprinter.New(app.IO).Header("UUID", "ACTIVE", "URL", "EVENTS")
			for _, hook := range hooks {
				t.AddRow(hook.UUID, strconv.FormatBool(hook.Active), hook.URL, strings.Join(hook.Events, ","))
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Webhook{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().IntVarP(&limit, "limit", "L", 30, "Maximum number of webhooks (0 for all)")
	return cmd
}

func newCmdView(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "view UUID",
		Short: "View a webhook",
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
			hook, err := app.Client.GetWebhook(ctx, ref.Owner, ref.Slug, args[0])
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, hook)
			}
			fmt.Fprintf(app.IO.Out, "UUID:        %s\n", hook.UUID)
			fmt.Fprintf(app.IO.Out, "Description: %s\n", hook.Description)
			fmt.Fprintf(app.IO.Out, "URL:         %s\n", hook.URL)
			fmt.Fprintf(app.IO.Out, "Active:      %t\n", hook.Active)
			fmt.Fprintf(app.IO.Out, "Events:      %s\n", strings.Join(hook.Events, ", "))
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Webhook{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	return cmd
}

func newCmdCreate(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, targetURL, description, secret string
	var events []string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a webhook",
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
			hook, err := app.Client.CreateWebhook(ctx, ref.Owner, ref.Slug, description, targetURL, events, secret)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, hook)
			}
			fmt.Fprintf(app.IO.Out, "Created webhook %s\n", hook.UUID)
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.Webhook{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVar(&targetURL, "url", "", "Webhook target URL")
	cmd.Flags().StringVarP(&description, "description", "d", "", "Webhook description")
	cmd.Flags().StringArrayVar(&events, "event", []string{"repo:push"}, "Event to subscribe to (repeatable)")
	cmd.Flags().StringVar(&secret, "secret", "", "Webhook secret")
	_ = cmd.MarkFlagRequired("url")
	return cmd
}

func newCmdDelete(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete UUID",
		Short: "Delete a webhook",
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
			if err := app.Confirm(fmt.Sprintf("Delete webhook %s?", args[0]), yes); err != nil {
				return err
			}
			if err := app.Client.DeleteWebhook(ctx, ref.Owner, ref.Slug, args[0]); err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Deleted webhook %s\n", args[0])
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Confirm deletion")
	return cmd
}
