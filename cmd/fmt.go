package cmd

import (
	"fmt"
	"os"

	"github.com/amezianechayer/corren-cli/internal"
	"github.com/spf13/cobra"
)

func newFmtCmd() *cobra.Command {
	var check bool
	cmd := &cobra.Command{
		Use:   "fmt <script.farl> [more.farl ...]",
		Short: "Format FaRl to the canonical style (--check to verify only)",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			unformatted := 0
			for _, path := range args {
				src, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				formatted := internal.Format(string(src))
				if formatted == string(src) {
					if !check {
						internal.Hint(cmd, "%s already formatted", path)
					}
					continue
				}
				unformatted++
				if check {
					fmt.Fprintf(cmd.ErrOrStderr(), "%s is not formatted\n", path)
					continue
				}
				if err := os.WriteFile(path, []byte(formatted), 0o644); err != nil {
					return err
				}
				internal.Success(cmd, "formatted %s", path)
			}
			if check && unformatted > 0 {
				return fmt.Errorf("%d file(s) need formatting", unformatted)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&check, "check", false, "report files that are not formatted, do not write (exit 1 if any)")
	return cmd
}
