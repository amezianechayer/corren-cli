package internal

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

// ErrSilent triggers a non-zero exit without an extra "Error:" line (used after
// machine-readable JSON has already been printed).
var ErrSilent = errors.New("")

// ANSI colors (applied only when output is a color-capable TTY).
const (
	cReset = "\033[0m"
	cBold  = "\033[1m"
	cCyan  = "\033[36m"
	cGreen = "\033[32m"
	cRed   = "\033[31m"
	cYellow = "\033[33m"
	cGray  = "\033[90m"
)

// OutputIsJSON reports whether --output json was requested.
func OutputIsJSON(cmd *cobra.Command) bool {
	v, _ := cmd.Flags().GetString(OutputFlag)
	return strings.EqualFold(v, "json")
}

// ColorEnabled reports whether colored output should be used.
func ColorEnabled(cmd *cobra.Command) bool {
	if nc, _ := cmd.Flags().GetBool(NoColorFlag); nc {
		return false
	}
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

func color(cmd *cobra.Command, code, s string) string {
	if !ColorEnabled(cmd) {
		return s
	}
	return code + s + cReset
}

// Success / Warn / Fail print a colored status line to stdout/stderr.
func Success(cmd *cobra.Command, format string, a ...interface{}) {
	fmt.Fprintln(cmd.OutOrStdout(), color(cmd, cGreen, "✓ ")+fmt.Sprintf(format, a...))
}
func Warn(cmd *cobra.Command, format string, a ...interface{}) {
	fmt.Fprintln(cmd.ErrOrStderr(), color(cmd, cYellow, "! ")+fmt.Sprintf(format, a...))
}
func Hint(cmd *cobra.Command, format string, a ...interface{}) {
	fmt.Fprintln(cmd.OutOrStdout(), color(cmd, cGray, fmt.Sprintf(format, a...)))
}

// PrintJSON writes an indented JSON representation of v.
func PrintJSON(cmd *cobra.Command, v interface{}) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	fmt.Fprintln(cmd.OutOrStdout(), string(b))
	return nil
}

// PrintRawJSON pretty-prints a raw JSON payload (or prints "null" when empty).
func PrintRawJSON(cmd *cobra.Command, raw json.RawMessage) error {
	if len(raw) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "null")
		return nil
	}
	var buf bytes.Buffer
	if err := json.Indent(&buf, raw, "", "  "); err != nil {
		fmt.Fprintln(cmd.OutOrStdout(), string(raw))
		return nil
	}
	fmt.Fprintln(cmd.OutOrStdout(), buf.String())
	return nil
}

// Table renders headers + rows as an aligned table (colored header on a TTY).
func Table(cmd *cobra.Command, headers []string, rows [][]string) {
	w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 2, 3, ' ', 0)
	hdr := make([]string, len(headers))
	for i, h := range headers {
		hdr[i] = color(cmd, cBold+cCyan, strings.ToUpper(h))
	}
	fmt.Fprintln(w, strings.Join(hdr, "\t"))
	for _, row := range rows {
		fmt.Fprintln(w, strings.Join(row, "\t"))
	}
	w.Flush()
	if len(rows) == 0 {
		Hint(cmd, "(no rows)")
	}
}
