package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/amezianechayer/corren-cli/internal"
	"github.com/spf13/cobra"
)

func newRunCmd() *cobra.Command {
	var dryRun bool
	var vars []string

	cmd := &cobra.Command{
		Use:   "run <script.farl>",
		Short: "Execute a FaRl script against the ledger (or simulate with --dry-run)",
		Long: "Execute a FaRl script. With --dry-run the script is compiled and run in a\n" +
			"sandbox (no commit) and only the generated postings are shown. Variables\n" +
			"are supplied with --var name=value (value is JSON, or a bare string).",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			source, err := os.ReadFile(args[0])
			if err != nil {
				return err
			}
			vm, err := parseVars(vars)
			if err != nil {
				return err
			}

			// Compute postings locally (for display); best-effort.
			postings, dryErr := internal.DryRun(string(source), vm)

			if dryRun {
				if dryErr != nil {
					return dryErr
				}
				printPostings(cmd, postings)
				internal.Hint(cmd, "(dry-run — nothing was committed)")
				return nil
			}

			client, err := internal.NewClient(cmd)
			if err != nil {
				return err
			}
			res, err := client.RunScript(string(source), vm)
			if err != nil {
				return err
			}
			if !res.Ok {
				return fmt.Errorf("script failed: %s", res.Err)
			}
			internal.Success(cmd, "executed against %s (ledger %s)", client.BaseURL, client.Ledger)
			if dryErr == nil {
				printPostings(cmd, postings)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "simulate without committing; print the generated postings")
	cmd.Flags().StringArrayVar(&vars, "var", nil, "set a script variable: --var name=value (repeatable)")
	return cmd
}

// parseVars turns --var name=value pairs into the typed-JSON map the VM expects.
// value is used verbatim when it is valid JSON, otherwise wrapped as a string.
func parseVars(pairs []string) (map[string]json.RawMessage, error) {
	out := map[string]json.RawMessage{}
	for _, p := range pairs {
		i := strings.IndexByte(p, '=')
		if i <= 0 {
			return nil, fmt.Errorf("invalid --var %q (expected name=value)", p)
		}
		name, value := p[:i], p[i+1:]
		if json.Valid([]byte(value)) && (strings.HasPrefix(strings.TrimSpace(value), "{") ||
			strings.HasPrefix(strings.TrimSpace(value), "[") ||
			strings.HasPrefix(strings.TrimSpace(value), "\"") ||
			isNumber(value)) {
			out[name] = json.RawMessage(value)
		} else {
			b, _ := json.Marshal(value)
			out[name] = b
		}
	}
	return out, nil
}

func isNumber(s string) bool {
	_, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return err == nil
}

func printPostings(cmd *cobra.Command, postings []internal.Posting) {
	if internal.OutputIsJSON(cmd) {
		_ = internal.PrintJSON(cmd, postings)
		return
	}
	rows := make([][]string, 0, len(postings))
	for _, p := range postings {
		rows = append(rows, []string{p.Source, p.Destination, p.Asset, strconv.FormatInt(p.Amount, 10)})
	}
	internal.Table(cmd, []string{"source", "destination", "asset", "amount"}, rows)
}
