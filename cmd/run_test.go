package cmd

import "testing"

func TestParseVars(t *testing.T) {
	vars, err := parseVars([]string{
		`montant={"asset":"AED.2","amount":20000}`,
		"sender=@wallet:alice",
		"commission=10/100",
		"count=5",
	})
	if err != nil {
		t.Fatal(err)
	}
	if string(vars["montant"]) != `{"asset":"AED.2","amount":20000}` {
		t.Fatalf("monetary JSON not passed through: %s", vars["montant"])
	}
	if string(vars["sender"]) != `"@wallet:alice"` {
		t.Fatalf("account should be wrapped as a JSON string, got %s", vars["sender"])
	}
	if string(vars["commission"]) != `"10/100"` {
		t.Fatalf("portion should be a JSON string, got %s", vars["commission"])
	}
	if string(vars["count"]) != "5" {
		t.Fatalf("number should pass through, got %s", vars["count"])
	}
}

func TestParseVarsInvalid(t *testing.T) {
	if _, err := parseVars([]string{"noequals"}); err == nil {
		t.Fatal("expected error for a --var without '='")
	}
}
