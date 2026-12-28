package release

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/doomerlabs/doomer/pkg/sourcesnapshot"
	"github.com/replicatedhq/replicated/internal/doomerpqc"
	"github.com/replicatedhq/replicated/pkg/api"
	"github.com/spf13/cobra"
)

func (r *Commands) InitReleasePQC(parent *cobra.Command) {
	attach := &cobra.Command{Use: "attach", Short: "Attach evidence to a release"}
	parent.AddCommand(attach)
	var service, filename string
	var generate, skipAttach bool
	cbom := &cobra.Command{
		Use:          "cbom SEQUENCE --service NAME (--generate [--skip-attach] | --file CBOM.json)",
		Short:        "Attach a CycloneDX CBOM to a release (alpha)",
		Example:      "replicated release attach cbom 42 --service backend --generate",
		Args:         cobra.ExactArgs(1),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return r.attachReleaseCBOM(cmd, args[0], service, filename, generate, skipAttach)
		},
	}
	cbom.SetOut(r.Stdout)
	cbom.Flags().StringVar(&service, "service", "", "Service or component name within the release")
	cbom.Flags().StringVar(&filename, "file", "", "Path to an existing CycloneDX CBOM JSON file")
	cbom.Flags().BoolVar(&generate, "generate", false, "Scan the committed Git HEAD through Vendor API and Doomer")
	cbom.Flags().BoolVar(&skipAttach, "skip-attach", false, "Print the generated CBOM without attaching it to the release")
	cbom.MarkFlagRequired("service")
	cbom.MarkFlagsMutuallyExclusive("file", "generate")
	cbom.MarkFlagsOneRequired("file", "generate")
	attach.AddCommand(cbom)

	pqc := &cobra.Command{
		Use:    "pqc",
		Short:  "Manage post-quantum cryptography release evidence (alpha)",
		Hidden: true,
	}
	parent.AddCommand(pqc)

	var legacyFilename string
	legacy := &cobra.Command{
		Use:          "attach SEQUENCE --file CBOM.json",
		Short:        "Attach a CycloneDX CBOM to a release (alpha)",
		Example:      "replicated release pqc attach 42 --file cbom.json",
		Args:         cobra.ExactArgs(1),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return r.attachReleaseCBOM(cmd, args[0], "default", legacyFilename, false, false)
		},
	}
	legacy.Flags().StringVar(&legacyFilename, "file", "", "Path to the CycloneDX CBOM JSON file")
	legacy.MarkFlagRequired("file")
	pqc.AddCommand(legacy)
}

func (r *Commands) attachReleaseCBOM(cmd *cobra.Command, sequenceArg, service, filename string, generate, skipAttach bool) error {
	if skipAttach && !generate {
		return fmt.Errorf("--skip-attach requires --generate")
	}
	if r.AppID == "" {
		return cmdutil.ErrNoApp
	}
	sequence, err := strconv.ParseInt(sequenceArg, 10, 64)
	if err != nil || sequence < 1 {
		return fmt.Errorf("release sequence must be a positive integer")
	}
	if service == "" {
		return fmt.Errorf("service name is required")
	}
	var cbom io.Reader
	if generate {
		var report bytes.Buffer
		if err := r.generateReleaseCBOM(cmd, sequence, service, &report); err != nil {
			return err
		}
		if _, err := cmd.OutOrStdout().Write(report.Bytes()); err != nil {
			return fmt.Errorf("print generated CBOM: %w", err)
		}
		if skipAttach {
			return nil
		}
		cbom = &report
	} else {
		if filename == "" {
			return fmt.Errorf("provide --generate or a path with --file")
		}
		file, err := os.Open(filename)
		if err != nil {
			return fmt.Errorf("open CBOM: %w", err)
		}
		defer file.Close()
		cbom = file
	}

	digest, err := r.API.AttachReleaseCBOM(cmd.Context(), r.AppID, sequence, service, cbom)
	if err != nil {
		return fmt.Errorf("attach CBOM to release %d: %w", sequence, err)
	}
	if generate {
		_, err := fmt.Fprintf(cmd.ErrOrStderr(), "Attached CBOM for %s to release %d (SHA-256 %s)\n", service, sequence, digest)
		return err
	}
	if _, err := fmt.Fprintln(r.Writer, digest); err != nil {
		return err
	}
	return r.Writer.Flush()
}

func (r *Commands) generateReleaseCBOM(cmd *cobra.Command, sequence int64, service string, out io.Writer) error {
	ctx := cmd.Context()
	repository, err := pqcGitHubRepository(ctx)
	if err != nil {
		return err
	}
	snapshot, err := sourcesnapshot.CaptureScan(ctx, sourcesnapshot.ScanOptions{Path: ".", Scope: "tree", Head: "HEAD"})
	if err != nil {
		return fmt.Errorf("capture committed source for CBOM generation: %w", err)
	}
	if len(snapshot.Manifest.Target) == 0 {
		return fmt.Errorf("no eligible files to scan in the commit")
	}
	diff, err := pqcCommitDiff(ctx, snapshot)
	if err != nil {
		return err
	}
	if diff == "" {
		return fmt.Errorf("no eligible Git diff for CBOM generation")
	}
	input := api.PQCCheckInput{Repository: repository, Commit: snapshot.Manifest.HeadRef, Diff: diff}
	fmt.Fprintf(cmd.ErrOrStderr(), "Scanning committed Git changes in %s for %s through Vendor API and Doomer…\n", repository, service)
	created, err := r.API.CreateReleasePQCCheck(ctx, r.AppID, sequence, service, input)
	if err != nil {
		return fmt.Errorf("create PQC check for service %q: %w", service, err)
	}
	if created.CheckID == "" {
		return fmt.Errorf("Vendor API response is missing the PQC check ID")
	}
	result, err := r.API.GetReleasePQCCheck(ctx, r.AppID, sequence, service, created.CheckID)
	if err != nil {
		return fmt.Errorf("retrieve PQC check %s: %w", created.CheckID, err)
	}
	if result.CheckID != created.CheckID || !strings.EqualFold(result.Check.Repository, repository) || result.Check.Commit != input.Commit {
		return fmt.Errorf("PQC result does not match the submitted check, repository and commit")
	}
	if !result.Check.Complete {
		fmt.Fprintln(cmd.ErrOrStderr(), "Doomer returned a partial PQC check. The CBOM will record incomplete screening.")
	}
	return doomerpqc.WriteCBOM(out, result)
}

func pqcGitHubRepository(ctx context.Context) (string, error) {
	raw, err := pqcGitOutput(exec.CommandContext(ctx, "git", "config", "--get", "remote.origin.url"))
	if err != nil {
		return "", fmt.Errorf("CBOM generation requires a GitHub origin remote: %w", err)
	}
	remote := strings.TrimSpace(string(raw))
	var path string
	if strings.HasPrefix(remote, "git@github.com:") {
		path = strings.TrimPrefix(remote, "git@github.com:")
	} else if parsed, err := url.Parse(remote); err == nil && strings.EqualFold(parsed.Hostname(), "github.com") &&
		(parsed.Scheme == "https" || parsed.Scheme == "ssh") {
		path = strings.TrimPrefix(parsed.Path, "/")
	}
	path = strings.TrimSuffix(strings.TrimSuffix(path, "/"), ".git")
	owner, name, ok := strings.Cut(path, "/")
	if !ok || owner == "" || name == "" || strings.Contains(name, "/") {
		return "", fmt.Errorf("CBOM generation requires an origin remote on github.com")
	}
	return path, nil
}

func pqcCommitDiff(ctx context.Context, snapshot sourcesnapshot.ScanSnapshot) (string, error) {
	emptyTree := exec.CommandContext(ctx, "git", "hash-object", "-t", "tree", "--stdin")
	emptyTree.Stdin = strings.NewReader("")
	base, err := pqcGitOutput(emptyTree)
	if err != nil {
		return "", fmt.Errorf("resolve empty Git tree: %w", err)
	}
	files := snapshot.Manifest.Target
	var diff strings.Builder
	// Keep each command below OS argument limits while preserving Git's diff headers.
	for start := 0; start < len(files); start += 100 {
		args := []string{"diff", "--no-ext-diff", "--no-textconv", "--no-color", "--no-renames",
			"--no-relative", "--src-prefix=a/", "--dst-prefix=b/",
			strings.TrimSpace(string(base)), snapshot.Manifest.HeadRef, "--"}
		for _, entry := range files[start:min(start+100, len(files))] {
			args = append(args, ":(top,literal)"+entry.Path)
		}
		patch, err := pqcGitOutput(exec.CommandContext(ctx, "git", args...))
		if err != nil {
			return "", fmt.Errorf("build committed Git diff: %w", err)
		}
		diff.Write(patch)
	}
	return diff.String(), nil
}

func pqcGitOutput(cmd *exec.Cmd) ([]byte, error) {
	output, err := cmd.Output()
	if exit, ok := err.(*exec.ExitError); ok {
		if diagnostic := strings.TrimSpace(string(exit.Stderr)); diagnostic != "" {
			return nil, fmt.Errorf("%s: %w", diagnostic, err)
		}
	}
	return output, err
}
