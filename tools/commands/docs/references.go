package docs

import (
	"encoding/json"
	"fmt"
	"github.com/spf13/cobra"
	"ogt/internal/docsindex"
	"os"
	"path/filepath"
	"strings"
)

func newReferencesCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "references", Short: "Check rooted docs and status-independent task references", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		root, _, err := docsindex.DetectRoots(rootFlag(cmd))
		if err != nil {
			return err
		}
		report, err := docsindex.CheckReferences(root)
		if err != nil {
			return err
		}
		allowFile, _ := cmd.Flags().GetString("allow-file")
		if allowFile != "" {
			if !filepath.IsAbs(allowFile) {
				allowFile = filepath.Join(root, filepath.FromSlash(allowFile))
			}
			allowlist, e := docsindex.LoadReferenceAllowlist(allowFile)
			if e != nil {
				return e
			}
			report = docsindex.ApplyReferenceAllowlist(report, allowlist)
		}
		strict, _ := cmd.Flags().GetBool("strict")
		asJSON, _ := cmd.Flags().GetBool("json")
		if asJSON {
			if err = json.NewEncoder(cmd.OutOrStdout()).Encode(report); err != nil {
				return err
			}
		} else {
			if len(report.Broken) > 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "UNRESOLVED REFERENCES (existence only; --strict fails on these):")
				for _, issue := range report.Broken {
					fmt.Fprintf(cmd.OutOrStdout(), "  %s → %s\n", issue.Source, issue.Reference)
				}
			} else {
				fmt.Fprintln(cmd.OutOrStdout(), "No unresolved references.")
			}
			if len(report.Allowed) > 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "\nALLOWED REFERENCES (intentional, exact source → target with reason):")
				for _, issue := range report.Allowed {
					fmt.Fprintf(cmd.OutOrStdout(), "  %s → %s\n    %s\n", issue.Source, issue.Reference, issue.Reason)
				}
			}
			if len(report.Stale) > 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "\nSTALE ALLOWLIST ENTRIES (no longer match an unresolved reference; remove them):")
				for _, entry := range report.Stale {
					fmt.Fprintf(cmd.OutOrStdout(), "  %s → %s\n", entry.Source, entry.Reference)
				}
			}
			if len(report.Stubs) > 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "\nSTUBS (docs files ≤10 non-empty lines):")
				for _, stub := range report.Stubs {
					fmt.Fprintln(cmd.OutOrStdout(), " ", stub)
				}
			}
			fmt.Fprintf(cmd.OutOrStdout(), "\ndocs-doctor: %d files scanned, %d unresolved refs, %d allowed, %d stubs.\n", report.Files, len(report.Broken), len(report.Allowed), len(report.Stubs))
		}
		if strict {
			var failures []string
			if len(report.Broken) > 0 {
				failures = append(failures, fmt.Sprintf("%d unresolved references (existence check, not retirement classification)", len(report.Broken)))
			}
			if len(report.Stale) > 0 {
				failures = append(failures, fmt.Sprintf("%d stale allowlist entries (source → target no longer unresolved; remove them)", len(report.Stale)))
			}
			if len(failures) > 0 {
				return fmt.Errorf("%s", strings.Join(failures, "; "))
			}
		}
		return nil
	}}
	cmd.Long = "Check rooted docs and status-independent task references. References on lines containing the whole word retire, retired, or retiring (case-insensitive) are skipped; other occurrences remain checked. --allow-file names exact intentional source→reference pairs with reasons; --strict fails on every other unresolved reference and on allowlist entries whose exact pair no longer occurs."
	cmd.Flags().String("root", "", "repository root")
	cmd.Flags().String("allow-file", "", "checked-in source<TAB>reference<TAB>reason allowlist")
	cmd.Flags().Bool("json", false, "JSON report")
	cmd.Flags().Bool("strict", false, "fail on broken references without a same-line retirement marker, and on stale allowlist entries")
	return cmd
}

func newResolveRefCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "resolve-ref <task-reference>", Short: "Print the current absolute path for a task reference", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		_, docs, err := docsindex.DetectRoots(rootFlag(cmd))
		if err != nil {
			return err
		}
		source, _ := cmd.Flags().GetString("source")
		if source != "" {
			lookup, e := docsindex.BuildDocReferenceIndex(docs)
			if e != nil {
				return e
			}
			source, err = lookup.Resolve(source)
			if err != nil {
				return err
			}
			if _, err = os.Stat(source); err != nil {
				return err
			}
			if _, err = docsindex.ResolvePath("", docs, filepath.Dir(source)); err != nil {
				return err
			}
		}
		x, err := docsindex.BuildTaskReferenceIndex(docs)
		if err != nil {
			return err
		}
		target, err := x.Resolve(source, args[0])
		if err != nil {
			return err
		}
		fmt.Fprintln(cmd.OutOrStdout(), target)
		return nil
	}}
	cmd.Flags().String("root", "", "repository root")
	cmd.Flags().String("source", "", "source document address, to disambiguate an epic-local task")
	return cmd
}
