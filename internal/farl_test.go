package internal

import (
	"encoding/json"
	"strings"
	"testing"
)

const validScript = `var $montant  : monetary
var $sender   : account
var $receiver : account

transfer $montant (
  from $sender
  to   $receiver
)
`

func TestValidateValid(t *testing.T) {
	errs, err := Validate(validScript)
	if err != nil {
		t.Fatalf("internal error: %v", err)
	}
	if len(errs) != 0 {
		t.Fatalf("expected no syntax errors, got %+v", errs)
	}
}

func TestValidateInvalid(t *testing.T) {
	// missing `to` clause
	bad := "var $m : monetary\n\ntransfer $m (\n  from @world\n)\n"
	errs, err := Validate(bad)
	if err != nil {
		t.Fatalf("internal error: %v", err)
	}
	if len(errs) == 0 {
		t.Fatal("expected at least one syntax error")
	}
	if errs[0].Line == 0 {
		t.Fatalf("expected a line number on the error, got %+v", errs[0])
	}
}

func TestFormatIdempotent(t *testing.T) {
	out := Format(validScript)
	if out != validScript {
		t.Fatalf("Format is not idempotent on canonical input:\n--- got ---\n%s\n--- want ---\n%s", out, validScript)
	}
}

func TestFormatReindents(t *testing.T) {
	messy := "transfer $m (\nfrom $a\nto $b\n)\n"
	want := "transfer $m (\n  from $a\n  to   $b\n)\n"
	if got := Format(messy); got != want {
		t.Fatalf("Format reindent:\n got %q\nwant %q", got, want)
	}
}

func TestFormatSplitKeepsBraceSpacing(t *testing.T) {
	src := "transfer $m (\n  from $s\n  to {\n    10/100 to @plateforme:commission\n    remaining   to $v\n  }\n)\n"
	if got := Format(src); got != src {
		t.Fatalf("Format changed a canonical split:\n got %q\nwant %q", got, src)
	}
}

func TestShariaCheckRiba(t *testing.T) {
	src := "var $m : monetary\n\ntransfer $m (\n  from @client:bob\n  to   @bank:interest:income\n)\n"
	f, err := ShariaCheck(src)
	if err != nil {
		t.Fatal(err)
	}
	if len(f) != 1 || f[0].StandardRef != "AAOIFI-SS-8" {
		t.Fatalf("expected one SS-8 Riba finding, got %+v", f)
	}
}

func TestShariaCheckPenaltyToCharityIsOK(t *testing.T) {
	src := "var $m : monetary\n\ntransfer $m (\n  from @client:bob\n  to   @charity:penalty_pool\n)\n"
	f, err := ShariaCheck(src)
	if err != nil {
		t.Fatal(err)
	}
	if len(f) != 0 {
		t.Fatalf("a penalty routed to @charity: must be compliant, got %+v", f)
	}
}

func TestShariaCheckPenaltyToBank(t *testing.T) {
	src := "var $m : monetary\n\ntransfer $m (\n  from @client:bob\n  to   @bank:penalty\n)\n"
	f, err := ShariaCheck(src)
	if err != nil {
		t.Fatal(err)
	}
	if len(f) != 1 || f[0].StandardRef != "AAOIFI-SS-3" {
		t.Fatalf("expected one SS-3 penalty finding, got %+v", f)
	}
}

func TestDryRunSplit(t *testing.T) {
	src := "var $m : monetary\nvar $s : account\nvar $v : account\n\ntransfer $m (\n  from $s\n  to {\n    10/100 to @plateforme:commission\n    remaining to $v\n  }\n)\n"
	vars := map[string]json.RawMessage{
		"m": json.RawMessage(`{"asset":"AED.2","amount":10000}`),
		"s": json.RawMessage(`"@shop:sales"`),
		"v": json.RawMessage(`"@seller:1"`),
	}
	postings, err := DryRun(src, vars)
	if err != nil {
		t.Fatalf("dry-run: %v", err)
	}
	var commission, seller int64 = -1, -1
	for _, p := range postings {
		if p.Destination == "@plateforme:commission" {
			commission = p.Amount
		}
		if p.Destination == "@seller:1" {
			seller = p.Amount
		}
	}
	if commission != 1000 || seller != 9000 {
		t.Fatalf("expected 1000/9000 split, got commission=%d seller=%d (%+v)", commission, seller, postings)
	}
}

func TestFormatTrimsAndCollapses(t *testing.T) {
	src := "var $m : monetary  \n\n\n\ntransfer $m (\n  from @world\n  to   @a\n)\n\n\n"
	got := Format(src)
	if strings.Contains(got, "  \n") {
		t.Fatal("trailing whitespace not trimmed")
	}
	if strings.Contains(got, "\n\n\n") {
		t.Fatal("blank runs not collapsed")
	}
	if !strings.HasSuffix(got, ")\n") {
		t.Fatalf("expected single trailing newline, got %q", got)
	}
}
