// Package skills inventories harness skills and checks their canonical docs.
package skills

import (
	"encoding/json"
	"fmt"

	"ogt/commands"
	skilllib "ogt/internal/skills"

	"github.com/spf13/cobra"
)

// Command is `ogt skills`.
type Command struct {
	cmd *cobra.Command
}

// NewCommand creates the skills group.
func NewCommand() *Command {
	cmd := &cobra.Command{
		Use:   "skills",
		Short: "Inventory harness skills; deterministic checks (discovery, dead refs, duplicates)",
		Long: `Read-only inventory and validation of ORC skills.

  ogt skills list  [--json]                 # id, source, whether described
  ogt skills check [--json] [--warn-as-error]

Sources: .claude/skills, .opencode/skills, .grok/skills. OpenCode discovers
.claude AND .opencode, and .opencode wins on a duplicate id — check reports the
overlap. The check also reads canonical SKILL.md files under docs/skills and
checks instructions that must resolve the active checkout.`,
	}
	return &Command{cmd: cmd}
}

func (c *Command) GetCommand() *cobra.Command { return c.cmd }
func (c *Command) Name() string               { return "skills" }
func (c *Command) AddSubcommand(sub *cobra.Command) {
	c.cmd.AddCommand(sub)
}

func init() {
	cmd := NewCommand()
	cmd.AddSubcommand(newListCmd())
	cmd.AddSubcommand(newCheckCmd())
	commands.Register("skills", cmd)
}

func rootOf(cmd *cobra.Command) string {
	r, _ := cmd.Flags().GetString("root")
	return r
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List every discovered skill with its source",
		RunE: func(cmd *cobra.Command, args []string) error {
			all, err := skilllib.Discover(rootOf(cmd))
			if err != nil {
				return err
			}
			if asJSON, _ := cmd.Flags().GetBool("json"); asJSON {
				b, err := json.MarshalIndent(all, "", "  ")
				if err != nil {
					return err
				}
				fmt.Println(string(b))
				return nil
			}
			fmt.Printf("skills (%d)\n", len(all))
			for _, s := range all {
				desc := "described"
				if s.Description == "" {
					desc = "NO DESCRIPTION"
				}
				fmt.Printf("  %-30s %-9s %s\n", s.ID, s.Harness, desc)
			}
			return nil
		},
	}
	cmd.Flags().String("root", "", "ORC monorepo root")
	cmd.Flags().Bool("json", false, "JSON output")
	return cmd
}

func newCheckCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "check",
		Short: "Fail on deterministic skill defects (no description, dead refs)",
		RunE: func(cmd *cobra.Command, args []string) error {
			res, err := skilllib.Check(rootOf(cmd))
			if err != nil {
				return err
			}
			asJSON, _ := cmd.Flags().GetBool("json")
			errs := res.Errors()
			if asJSON {
				b, err := json.MarshalIndent(res, "", "  ")
				if err != nil {
					return err
				}
				fmt.Println(string(b))
			} else if len(errs) == 0 {
				if len(res.Issues) == 0 {
					fmt.Printf("skills check: ok (%d skills)\n", len(res.Skills))
				} else {
					fmt.Printf("skills check: ok (%d skills; %d warning(s) — ogt skills check --json)\n",
						len(res.Skills), len(res.Issues))
				}
			} else {
				fmt.Printf("skills check: %d issue(s) across %d skills\n", len(res.Issues), len(res.Skills))
				for _, i := range res.Issues {
					fmt.Printf("  [%s] %s  %s — %s\n", i.Severity, i.Code, i.Path, i.Message)
				}
			}
			warnAsErr, _ := cmd.Flags().GetBool("warn-as-error")
			if len(errs) > 0 || (warnAsErr && len(res.Issues) > 0) {
				return fmt.Errorf("skills check failed: %d error(s)", len(errs))
			}
			return nil
		},
	}
	cmd.Flags().String("root", "", "ORC monorepo root")
	cmd.Flags().Bool("json", false, "JSON output")
	cmd.Flags().Bool("warn-as-error", false, "treat warnings as failures")
	return cmd
}
