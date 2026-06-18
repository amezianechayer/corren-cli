package cmd

import (
	"fmt"

	"github.com/amezianechayer/corren-cli/internal"
	"github.com/spf13/cobra"
	"os"
)

func newValidateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "validate <script.farl>",
		Short: "Validate FaRl syntax (inline errors with line numbers)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			source, err := os.ReadFile(args[0])
			if err != nil {
				return err
			}
			errs, ierr := internal.Validate(string(source))
			if ierr != nil {
				return ierr
			}
			if internal.OutputIsJSON(cmd) {
				_ = internal.PrintJSON(cmd, map[string]interface{}{"valid": len(errs) == 0, "errors": errs})
				if len(errs) > 0 {
					return internal.ErrSilent
				}
				return nil
			}
			if len(errs) == 0 {
				internal.Success(cmd, "%s is valid", args[0])
				return nil
			}
			for _, e := range errs {
				fmt.Fprintf(cmd.ErrOrStderr(), "%s:%d:%d: %s\n", args[0], e.Line, e.Col, e.Msg)
			}
			return fmt.Errorf("%d syntax error(s)", len(errs))
		},
	}
}
