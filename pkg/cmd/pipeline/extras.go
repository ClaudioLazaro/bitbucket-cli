package pipeline

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/bitbucket"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/cmdutil"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/tableprinter"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/text"
)

func newCmdCache(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "cache",
		Short: "Manage Pipelines caches",
	}
	cmd.AddCommand(newCmdCacheList(f), newCmdCacheDelete(f))
	return cmd
}

func newCmdCacheList(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List Pipelines caches",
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
			caches, err := app.Client.ListCaches(ctx, ref.Owner, ref.Slug, limit)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, caches)
			}
			if len(caches) == 0 {
				fmt.Fprintln(app.IO.Out, "No caches found.")
				return nil
			}
			t := tableprinter.New(app.IO).Header("UUID", "NAME", "KEY", "PATH", "SIZE", "CREATED")
			for _, cache := range caches {
				t.AddRow(cache.UUID, cache.Name, text.Truncate(cache.KeyHash, 12), text.Truncate(cache.Path, 30), strconv.FormatInt(cache.FileSizeBytes, 10), text.RelativeTime(cache.CreatedOn))
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.PipelineCache{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().IntVarP(&limit, "limit", "L", 100, "Maximum number of caches (0 for all)")
	return cmd
}

func newCmdCacheDelete(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete NAME_OR_UUID",
		Short: "Delete Pipelines caches",
		Long:  "Delete caches by UUID, or every cache matching NAME (the API's name filter).",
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
			if err := app.Confirm(fmt.Sprintf("Delete pipeline cache %s?", args[0]), yes); err != nil {
				return err
			}
			if strings.HasPrefix(args[0], "{") {
				err = app.Client.DeleteCache(ctx, ref.Owner, ref.Slug, args[0])
			} else {
				err = app.Client.DeleteCacheByName(ctx, ref.Owner, ref.Slug, args[0])
			}
			if err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Deleted pipeline cache %s\n", args[0])
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Confirm deletion")
	return cmd
}

func newCmdRunner(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "runner",
		Short: "Manage Pipelines runners for a repository",
	}
	cmd.AddCommand(newCmdRunnerList(f), newCmdRunnerGet(f), newCmdRunnerCreate(f), newCmdRunnerUpdate(f), newCmdRunnerDelete(f))
	return cmd
}

func newCmdRunnerList(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List runners",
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
			runners, err := app.Client.ListRunners(ctx, ref.Owner, ref.Slug, false, limit)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, runners)
			}
			if len(runners) == 0 {
				fmt.Fprintln(app.IO.Out, "No runners found.")
				return nil
			}
			t := tableprinter.New(app.IO).Header("UUID", "NAME", "STATUS", "LABELS", "UPDATED")
			for _, runner := range runners {
				status := ""
				if runner.State != nil {
					status = runner.State.Status
				}
				t.AddRow(runner.UUID, runner.Name, status, strings.Join(runner.Labels, ","), text.RelativeTime(runner.UpdatedOn))
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.PipelineRunner{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().IntVarP(&limit, "limit", "L", 30, "Maximum number of runners (0 for all)")
	return cmd
}

func newCmdRunnerGet(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "get UUID",
		Short: "Show a runner",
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
			runner, err := app.Client.GetRunner(ctx, ref.Owner, ref.Slug, args[0], false)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, runner)
			}
			cs := app.IO.ColorScheme()
			fmt.Fprintln(app.IO.Out, cs.Bold(runner.Name), runner.UUID)
			if runner.State != nil {
				fmt.Fprintf(app.IO.Out, "Status: %s\n", runner.State.Status)
			}
			if len(runner.Labels) > 0 {
				fmt.Fprintf(app.IO.Out, "Labels: %s\n", strings.Join(runner.Labels, ", "))
			}
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.PipelineRunner{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	return cmd
}

func newCmdRunnerCreate(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, name, runnerUUID string
	var labels []string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a runner",
		Long:  "Create a self-hosted runner. The returned OAuth client credentials are shown once in the response.",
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
			runner, err := app.Client.CreateRunner(ctx, ref.Owner, ref.Slug, name, runnerUUID, labels, false)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, runner)
			}
			fmt.Fprintf(app.IO.Out, "Created runner %s (%s)\n", runner.Name, runner.UUID)
			if runner.OAuthClient != nil {
				fmt.Fprintf(app.IO.Out, "OAuth client ID: %s\n", runner.OAuthClient.ID)
				if runner.OAuthClient.Secret != "" {
					fmt.Fprintf(app.IO.Out, "OAuth client secret: %s (shown once)\n", runner.OAuthClient.Secret)
				}
				if runner.OAuthClient.TokenEndpoint != "" {
					fmt.Fprintf(app.IO.Out, "Token endpoint: %s\n", runner.OAuthClient.TokenEndpoint)
				}
			}
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.PipelineRunner{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVar(&name, "name", "", "Runner name")
	cmd.Flags().StringVar(&runnerUUID, "uuid", "", "Optional runner UUID")
	cmd.Flags().StringArrayVar(&labels, "label", nil, "Runner label (repeatable)")
	_ = cmd.MarkFlagRequired("name")
	return cmd
}

func newCmdRunnerUpdate(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, name string
	var labels []string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "update UUID",
		Short: "Update a runner",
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
			if name == "" && !cmd.Flags().Changed("label") {
				return fmt.Errorf("nothing to update: pass --name or --label")
			}
			var labelArg []string
			if cmd.Flags().Changed("label") {
				labelArg = labels
				if labelArg == nil {
					labelArg = []string{}
				}
			}
			runner, err := app.Client.UpdateRunner(ctx, ref.Owner, ref.Slug, args[0], name, labelArg, false)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, runner)
			}
			fmt.Fprintf(app.IO.Out, "Updated runner %s\n", args[0])
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.PipelineRunner{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVar(&name, "name", "", "New runner name")
	cmd.Flags().StringArrayVar(&labels, "label", nil, "Replace labels (repeatable)")
	return cmd
}

func newCmdRunnerDelete(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete UUID",
		Short: "Delete a runner",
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
			if err := app.Confirm(fmt.Sprintf("Delete runner %s?", args[0]), yes); err != nil {
				return err
			}
			if err := app.Client.DeleteRunner(ctx, ref.Owner, ref.Slug, args[0], false); err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Deleted runner %s\n", args[0])
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Confirm deletion")
	return cmd
}

func newCmdSSHKey(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ssh-key",
		Short: "Manage the Pipelines SSH key pair",
	}
	cmd.AddCommand(newCmdSSHKeyGet(f), newCmdSSHKeySet(f), newCmdSSHKeyDelete(f))
	return cmd
}

func newCmdSSHKeyGet(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "get",
		Short: "Show the Pipelines SSH public key",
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
			pair, err := app.Client.GetSSHKeyPair(ctx, ref.Owner, ref.Slug)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, pair)
			}
			fmt.Fprintln(app.IO.Out, pair.PublicKey)
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.PipelineSSHKeyPair{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	return cmd
}

func newCmdSSHKeySet(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, privateKeyFile, publicKeyFile string
	cmd := &cobra.Command{
		Use:   "set",
		Short: "Set the Pipelines SSH key pair",
		Long:  "Set the key pair from files. Passing only --public-key-file updates the public key; passing a private key rotates the pair.",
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
			if privateKeyFile == "" && publicKeyFile == "" {
				return fmt.Errorf("pass --private-key-file and/or --public-key-file")
			}
			privateKey, publicKey := "", ""
			if privateKeyFile != "" {
				data, err := os.ReadFile(privateKeyFile)
				if err != nil {
					return err
				}
				privateKey = strings.TrimSpace(string(data))
			}
			if publicKeyFile != "" {
				data, err := os.ReadFile(publicKeyFile)
				if err != nil {
					return err
				}
				publicKey = strings.TrimSpace(string(data))
			}
			pair, err := app.Client.SetSSHKeyPair(ctx, ref.Owner, ref.Slug, privateKey, publicKey)
			if err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Updated Pipelines SSH key pair\n%s\n", pair.PublicKey)
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVar(&privateKeyFile, "private-key-file", "", "File with the private key")
	cmd.Flags().StringVar(&publicKeyFile, "public-key-file", "", "File with the public key")
	return cmd
}

func newCmdSSHKeyDelete(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete the Pipelines SSH key pair",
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
			if err := app.Confirm("Delete the Pipelines SSH key pair?", yes); err != nil {
				return err
			}
			if err := app.Client.DeleteSSHKeyPair(ctx, ref.Owner, ref.Slug); err != nil {
				return err
			}
			fmt.Fprintln(app.IO.Out, "Deleted Pipelines SSH key pair")
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Confirm deletion")
	return cmd
}

func newCmdKnownHost(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "known-host",
		Aliases: []string{"known-hosts"},
		Short:   "Manage Pipelines known hosts",
	}
	cmd.AddCommand(newCmdKnownHostList(f), newCmdKnownHostGet(f), newCmdKnownHostAdd(f), newCmdKnownHostUpdate(f), newCmdKnownHostDelete(f))
	return cmd
}

func newCmdKnownHostList(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var limit int
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List known hosts",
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
			hosts, err := app.Client.ListKnownHosts(ctx, ref.Owner, ref.Slug, limit)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, hosts)
			}
			if len(hosts) == 0 {
				fmt.Fprintln(app.IO.Out, "No known hosts found.")
				return nil
			}
			t := tableprinter.New(app.IO).Header("UUID", "HOSTNAME", "KEY TYPE", "FINGERPRINT")
			for _, host := range hosts {
				keyType, fingerprint := "", ""
				if host.PublicKey != nil {
					keyType = host.PublicKey.KeyType
					fingerprint = host.PublicKey.SHA256Fingerprint
					if fingerprint == "" {
						fingerprint = host.PublicKey.MD5Fingerprint
					}
				}
				t.AddRow(host.UUID, host.Hostname, keyType, fingerprint)
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.PipelineKnownHost{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().IntVarP(&limit, "limit", "L", 30, "Maximum number of hosts (0 for all)")
	return cmd
}

func newCmdKnownHostGet(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "get UUID",
		Short: "Show a known host",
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
			host, err := app.Client.GetKnownHost(ctx, ref.Owner, ref.Slug, args[0])
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, host)
			}
			fmt.Fprintf(app.IO.Out, "UUID:     %s\nHostname: %s\n", host.UUID, host.Hostname)
			if host.PublicKey != nil {
				fmt.Fprintf(app.IO.Out, "Key type: %s\nKey:      %s\n", host.PublicKey.KeyType, host.PublicKey.Key)
				fmt.Fprintf(app.IO.Out, "SHA256:   %s\n", host.PublicKey.SHA256Fingerprint)
			}
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.PipelineKnownHost{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	return cmd
}

func newCmdKnownHostAdd(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, hostname, keyType, key string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "add",
		Short: "Add a known host",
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
			host, err := app.Client.CreateKnownHost(ctx, ref.Owner, ref.Slug, hostname, keyType, key)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, host)
			}
			fmt.Fprintf(app.IO.Out, "Added known host %s (%s)\n", host.Hostname, host.UUID)
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.PipelineKnownHost{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVar(&hostname, "hostname", "", "Known host hostname")
	cmd.Flags().StringVar(&keyType, "key-type", "", "Public key type (for example ssh-rsa)")
	cmd.Flags().StringVar(&key, "key", "", "Base64 public key")
	_ = cmd.MarkFlagRequired("hostname")
	_ = cmd.MarkFlagRequired("key-type")
	_ = cmd.MarkFlagRequired("key")
	return cmd
}

func newCmdKnownHostUpdate(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, hostname, keyType, key string
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "update UUID",
		Short: "Update a known host",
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
			if hostname == "" && keyType == "" && key == "" {
				return fmt.Errorf("nothing to update: pass --hostname, --key-type, or --key")
			}
			host, err := app.Client.UpdateKnownHost(ctx, ref.Owner, ref.Slug, args[0], hostname, keyType, key)
			if err != nil {
				return err
			}
			if out.IsJSON() {
				return out.Print(app.IO.Out, host)
			}
			fmt.Fprintf(app.IO.Out, "Updated known host %s\n", args[0])
			return nil
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(bitbucket.PipelineKnownHost{})...)
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVar(&hostname, "hostname", "", "New hostname")
	cmd.Flags().StringVar(&keyType, "key-type", "", "New public key type")
	cmd.Flags().StringVar(&key, "key", "", "New base64 public key")
	return cmd
}

func newCmdKnownHostDelete(f *cmdutil.Factory) *cobra.Command {
	var repoFlag string
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete UUID",
		Short: "Delete a known host",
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
			if err := app.Confirm(fmt.Sprintf("Delete known host %s?", args[0]), yes); err != nil {
				return err
			}
			if err := app.Client.DeleteKnownHost(ctx, ref.Owner, ref.Slug, args[0]); err != nil {
				return err
			}
			fmt.Fprintf(app.IO.Out, "Deleted known host %s\n", args[0])
			return nil
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Confirm deletion")
	return cmd
}

func newCmdTestReport(f *cmdutil.Factory) *cobra.Command {
	var repoFlag, stepSelector, testCase string
	var listCases bool
	cmd := &cobra.Command{
		Use:   "test-report UUID|BUILD",
		Short: "Show test reports for a pipeline step",
		Long:  "Print the test report summary for a step, or its test cases (--cases) or reasons for one test case (--case UUID) as JSON.",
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
			uuid, err := resolvePipeline(ctx, app, ref, args[0])
			if err != nil {
				return err
			}
			steps, err := app.Client.ListSteps(ctx, ref.Owner, ref.Slug, uuid)
			if err != nil {
				return err
			}
			selected, err := selectSteps(steps, stepSelector)
			if err != nil {
				return err
			}
			if len(selected) != 1 {
				return fmt.Errorf("select exactly one step with --step (available: %s)", stepList(steps))
			}
			stepUUID := selected[0].UUID
			var raw []byte
			switch {
			case testCase != "":
				raw, err = app.Client.GetTestCaseReasons(ctx, ref.Owner, ref.Slug, uuid, stepUUID, testCase)
			case listCases:
				raw, err = app.Client.ListStepTestCases(ctx, ref.Owner, ref.Slug, uuid, stepUUID)
			default:
				raw, err = app.Client.GetStepTestReportSummary(ctx, ref.Owner, ref.Slug, uuid, stepUUID)
			}
			if err != nil {
				return err
			}
			return printRawJSON(app, raw)
		},
	}
	cmd.Flags().StringVarP(&repoFlag, "repo", "R", "", "Repository as OWNER/REPO")
	cmd.Flags().StringVar(&stepSelector, "step", "", "Step: 1-based index, name, or UUID (required)")
	cmd.Flags().BoolVar(&listCases, "cases", false, "List test cases instead of the summary")
	cmd.Flags().StringVar(&testCase, "case", "", "Show reasons for this test case UUID")
	_ = cmd.MarkFlagRequired("step")
	return cmd
}

func printRawJSON(app *cmdutil.App, raw []byte) error {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return nil
	}
	var buf bytes.Buffer
	if err := json.Indent(&buf, raw, "", "  "); err != nil {
		_, writeErr := app.IO.Out.Write(raw)
		return writeErr
	}
	buf.WriteString("\n")
	_, err := app.IO.Out.Write(buf.Bytes())
	return err
}
