package sharia

import (
	"fmt"
	"os"
	"strconv"

	"github.com/amezianechayer/corren-cli/internal"
	"github.com/spf13/cobra"
)

func newCheckCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "check <script.farl>",
		Short: "Statically check a FaRl script for Sharia-compliance issues",
		Long: "Scans the script's literal accounts for known non-compliance patterns\n" +
			"(Riba-bearing accounts, penalties not routed to charity) and reports each\n" +
			"with its AAOIFI standard reference. This is a linter — the FaRl Guard is\n" +
			"authoritative and denies offending postings at commit time.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			src, err := os.ReadFile(args[0])
			if err != nil {
				return err
			}
			findings, err := internal.ShariaCheck(string(src))
			if err != nil {
				return err
			}
			if internal.OutputIsJSON(cmd) {
				_ = internal.PrintJSON(cmd, map[string]interface{}{
					"compliant": len(findings) == 0,
					"findings":  findings,
				})
				if len(findings) > 0 {
					return internal.ErrSilent
				}
				return nil
			}
			if len(findings) == 0 {
				internal.Success(cmd, "%s: no Sharia issues found (static check)", args[0])
				return nil
			}
			rows := make([][]string, 0, len(findings))
			for _, f := range findings {
				rows = append(rows, []string{strconv.Itoa(f.Line), f.Account, f.StandardRef, f.Message})
			}
			internal.Table(cmd, []string{"line", "account", "standard_ref", "issue"}, rows)
			return fmt.Errorf("%d Sharia violation(s)", len(findings))
		},
	}
}
