// Package agents provides `ogt agents` — the canonical single source for the
// ORC harness agents and the gate that keeps the per-harness copies honest.
package agents

import (
	"encoding/json"
	"fmt"

	"ogt/commands"
	agentlib "ogt/internal/agents"

	"github.com/spf13/cobra"
)

// Command is `ogt agents`.
type Command struct {
	cmd *cobra.Command
}

// NewCommand creates the agents group.
func NewCommand() *Command {
	cmd := &cobra.Command{
		Use:   "agents",
		Short: "Canonical harness agents: check drift, sync generated copies",
		Long: `ORC agent definitions have one canonical source and four generated copies.

  Canonical   docs/agents/<name>/AGENT.md        (edit these)
  Generated   .claude/agents/<name>.md
              .opencode/agents/<name>.md
              .codex/agents/<name>.toml
              .agents/plugins/orc/agents/<name>.md

  ogt agents check [--json] [--warn-as-error]   # prove the copies match (gate)
  ogt agents sync  [--write]                    # regenerate; dry-run by default
  ogt agents list  [--json]

Check also enforces: frontmatter schema, name/folder agreement, no dead file
references, no dead rule ids, and no restated code rules
(docs/rules/code/automations/rule-enforcement-governance).

  make validate:agents | make sync:agents`,
	}
	return &Command{cmd: cmd}
}

func (c *Command) GetCommand() *cobra.Command { return c.cmd }
func (c *Command) Name() string               { return "agents" }
func (c *Command) AddSubcommand(sub *cobra.Command) {
	c.cmd.AddCommand(sub)
}

func init() {
	cmd := NewCommand()
	cmd.AddSubcommand(newCheckCmd())
	cmd.AddSubcommand(newSyncCmd())
	cmd.AddSubcommand(newListCmd())
	commands.Register("agents", cmd)
}

func resolveRoot(cmd *cobra.Command) string {
	r, _ := cmd.Flags().GetString("root")
	return r
}

func newCheckCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "check",
		Short: "Fail if a generated agent copy diverges from its canonical source",
		RunE: func(cmd *cobra.Command, args []string) error {
			root := resolveRoot(cmd)
			res, err := agentlib.Check(root)
			if err != nil {
				return err
			}
			asJSON, _ := cmd.Flags().GetBool("json")
			warnAsErr, _ := cmd.Flags().GetBool("warn-as-error")
			if asJSON {
				b, err := json.MarshalIndent(res, "", "  ")
				if err != nil {
					return err
				}
				fmt.Println(string(b))
			} else if len(res.Issues) == 0 {
				fmt.Printf("agents check: ok (%d agents)\n", res.Agents)
			} else {
				fmt.Printf("agents check: %d issue(s) across %d agents\n", len(res.Issues), res.Agents)
				for _, i := range res.Issues {
					fmt.Printf("  [%s] %s  %s — %s\n", i.Severity, i.Code, i.Path, i.Message)
				}
			}
			errs := res.Errors()
			if len(errs) > 0 || (warnAsErr && len(res.Issues) > 0) {
				return fmt.Errorf("agents check failed: %d error(s)", len(res.Errors()))
			}
			return nil
		},
	}
	cmd.Flags().String("root", "", "ORC monorepo root")
	cmd.Flags().Bool("json", false, "JSON output")
	cmd.Flags().Bool("warn-as-error", false, "treat warnings as failures")
	return cmd
}

func newSyncCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Regenerate .claude/.opencode/.codex/.agents agent files from docs/agents",
		RunE: func(cmd *cobra.Command, args []string) error {
			root := resolveRoot(cmd)
			write, _ := cmd.Flags().GetBool("write")
			changed, err := agentlib.Sync(root, write)
			if err != nil {
				return err
			}
			if len(changed) == 0 {
				fmt.Println("agents sync: up to date")
				return nil
			}
			verb := "would write"
			if write {
				verb = "wrote"
			}
			for _, c := range changed {
				fmt.Printf("  %s %s\n", verb, c)
			}
			if !write {
				fmt.Println("(dry-run — pass --write)")
			}
			return nil
		},
	}
	cmd.Flags().String("root", "", "ORC monorepo root")
	cmd.Flags().Bool("write", false, "write the generated files (default dry-run)")
	return cmd
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List canonical agents and their generated outputs",
		RunE: func(cmd *cobra.Command, args []string) error {
			root := resolveRoot(cmd)
			canonical, err := agentlib.LoadCanonical(root)
			if err != nil {
				return err
			}
			asJSON, _ := cmd.Flags().GetBool("json")
			type row struct {
				Name    string `json:"name"`
				Mode    string `json:"mode"`
				Model   string `json:"model"`
				Source  string `json:"source"`
				Outputs int    `json:"outputs"`
			}
			var rows []row
			for _, a := range canonical {
				outs, err := agentlib.Outputs(a)
				if err != nil {
					return err
				}
				mode := a.Mode
				if mode == "" {
					mode = "subagent"
				}
				rows = append(rows, row{a.Name, mode, a.Model, a.Source, len(outs)})
			}
			if asJSON {
				b, err := json.MarshalIndent(rows, "", "  ")
				if err != nil {
					return err
				}
				fmt.Println(string(b))
				return nil
			}
			fmt.Printf("canonical agents (%d)\n", len(rows))
			for _, r := range rows {
				fmt.Printf("  %-28s mode=%-8s model=%s\n", r.Name, r.Mode, r.Model)
			}
			return nil
		},
	}
	cmd.Flags().String("root", "", "ORC monorepo root")
	cmd.Flags().Bool("json", false, "JSON output")
	return cmd
}
