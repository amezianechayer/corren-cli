package internal

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/amezianechayer/corren-vm/script/compiler"
	"github.com/amezianechayer/corren-vm/vm"
)

// FarlError is one FaRl syntax error with its 1-based source position.
type FarlError struct {
	Line, Col int
	Msg       string
}

// Posting is a money movement produced by a (dry-run) FaRl execution.
type Posting struct {
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Asset       string `json:"asset"`
	Amount      int64  `json:"amount"`
}

// Validate compiles a FaRl script and returns its syntax errors (empty when the
// script is valid). The second return is a non-syntax/internal failure.
func Validate(source string) ([]FarlError, error) {
	_, err := compiler.Compile(source)
	if err == nil {
		return nil, nil
	}
	if list, ok := err.(*compiler.CompileErrorList); ok {
		out := make([]FarlError, 0, len(list.Errors))
		for _, e := range list.Errors {
			out = append(out, FarlError{Line: e.Startl, Col: e.Startc, Msg: e.Msg})
		}
		if len(out) == 0 {
			out = append(out, FarlError{Line: 1, Col: 0, Msg: err.Error()})
		}
		return out, nil
	}
	return []FarlError{{Line: 1, Col: 0, Msg: err.Error()}}, nil
}

// DryRun compiles and runs the script in a sandbox (ample balances, no ledger,
// no commit) and returns the generated postings. Scripts that source variables
// from account metadata (`= meta(...)`) need a real ledger and are rejected.
func DryRun(source string, vars map[string]json.RawMessage) ([]Posting, error) {
	prog, err := compiler.Compile(source)
	if err != nil {
		return nil, err
	}
	m := vm.NewMachine(prog)
	if err := m.SetVarsFromJSON(vars); err != nil {
		return nil, err
	}

	chRes, err := m.ResolveResources()
	if err != nil {
		return nil, err
	}
	for req := range chRes {
		if req.Error != nil {
			return nil, req.Error
		}
		// A metadata-sourced variable can't be resolved without a ledger.
		return nil, errors.New("dry-run cannot resolve meta()-sourced variables; run against a ledger instead")
	}

	chBal, err := m.ResolveBalances()
	if err != nil {
		return nil, err
	}
	for req := range chBal {
		if req.Error != nil {
			return nil, req.Error
		}
		req.Response <- uint64(1) << 60 // ample funds so any source resolves
	}

	code, err := m.Execute()
	if err != nil {
		return nil, err
	}
	if code == vm.EXIT_FAIL {
		return nil, errors.New("script exited with EXIT_FAIL")
	}

	out := make([]Posting, 0, len(m.Postings))
	for _, p := range m.Postings {
		out = append(out, Posting{Source: p.Source, Destination: p.Destination, Asset: p.Asset, Amount: p.Amount})
	}
	return out, nil
}

// --- canonical formatter ---------------------------------------------------

var (
	reLineComment  = regexp.MustCompile(`//.*$`)
	reBlockComment = regexp.MustCompile(`/\*.*?\*/`)
)

// Format rewrites a FaRl script in the canonical style: structural 2-space
// indentation by bracket depth, aligned `from`/`to ` keywords, trailing
// whitespace trimmed, blank runs collapsed, single trailing newline. It is
// idempotent on already-canonical input.
func Format(source string) string {
	lines := strings.Split(strings.ReplaceAll(source, "\r\n", "\n"), "\n")
	out := make([]string, 0, len(lines))
	depth := 0
	blank := 0
	for _, raw := range lines {
		t := strings.TrimSpace(raw)
		if t == "" {
			blank++
			if blank == 1 {
				out = append(out, "")
			}
			continue
		}
		blank = 0

		lead := leadingClosers(t)
		ind := depth - lead
		if ind < 0 {
			ind = 0
		}
		out = append(out, strings.Repeat("  ", ind)+normalizeKeyword(t))
		depth += netBrackets(t)
		if depth < 0 {
			depth = 0
		}
	}
	// drop a trailing blank line, then re-add exactly one newline at EOF
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return strings.Join(out, "\n") + "\n"
}

// normalizeKeyword aligns the transfer `from`/`to` keywords (from + 1 space,
// to + 3 spaces) so destinations line up. Allotment lines (`<portion> to ...`)
// are left untouched — they do not start with the keyword.
func normalizeKeyword(t string) string {
	if t == "from" {
		return "from"
	}
	if t == "to" {
		return "to"
	}
	if strings.HasPrefix(t, "from ") || strings.HasPrefix(t, "from{") {
		return "from " + strings.TrimSpace(t[4:])
	}
	if strings.HasPrefix(t, "to ") || strings.HasPrefix(t, "to{") {
		rest := strings.TrimSpace(t[2:])
		// A block opener (`to {`) keeps a single space; a single destination is
		// aligned with `from ` (3 spaces) so account columns line up.
		if strings.HasPrefix(rest, "{") {
			return "to " + rest
		}
		return "to   " + rest
	}
	return t
}

func stripComments(t string) string {
	t = reBlockComment.ReplaceAllString(t, "")
	t = reLineComment.ReplaceAllString(t, "")
	return t
}

func leadingClosers(t string) int {
	n := 0
	for _, c := range t {
		if c == '}' || c == ')' || c == ']' {
			n++
		} else if c == ' ' || c == '\t' {
			continue
		} else {
			break
		}
	}
	return n
}

func netBrackets(t string) int {
	t = stripComments(t)
	net := 0
	for _, c := range t {
		switch c {
		case '(', '{', '[':
			net++
		case ')', '}', ']':
			net--
		}
	}
	return net
}

// --- static Sharia linter --------------------------------------------------

// ShariaFinding is one potential Sharia-compliance issue found statically.
type ShariaFinding struct {
	Line        int    `json:"line"`
	Account     string `json:"account"`
	Message     string `json:"message"`
	StandardRef string `json:"standard_ref"`
}

var (
	reAccount  = regexp.MustCompile(`@[a-z_][a-z0-9_:]*`)
	reRiba     = regexp.MustCompile(`(?i)(interest|interet|riba|usur)`)
	rePenalty  = regexp.MustCompile(`(?i)(penalt|penalit)`)
	charityPfx = "@charity:"
)

// ShariaCheck statically scans a script for known non-compliance patterns in
// its literal account addresses. It is a linter, not a proof: the authoritative
// guarantee is the FaRl Guard, which denies offending postings at commit time
// (returning the AAOIFI standard_ref). Returns findings (possibly empty).
func ShariaCheck(source string) ([]ShariaFinding, error) {
	if errs, _ := Validate(source); len(errs) > 0 {
		return nil, fmt.Errorf("%d syntax error(s): fix the script before checking compliance", len(errs))
	}
	var findings []ShariaFinding
	for i, raw := range strings.Split(source, "\n") {
		line := stripComments(raw)
		for _, acc := range reAccount.FindAllString(line, -1) {
			if reRiba.MatchString(acc) {
				findings = append(findings, ShariaFinding{
					Line: i + 1, Account: acc,
					Message:     "interest-bearing account — Riba is prohibited",
					StandardRef: "AAOIFI-SS-8",
				})
			}
			if rePenalty.MatchString(acc) && !strings.HasPrefix(acc, charityPfx) {
				findings = append(findings, ShariaFinding{
					Line: i + 1, Account: acc,
					Message:     "late-payment penalty must be donated to a @charity: account, never kept as income",
					StandardRef: "AAOIFI-SS-3",
				})
			}
		}
	}
	return findings, nil
}
