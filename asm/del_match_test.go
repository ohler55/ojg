package asm_test

import (
	"testing"

	"github.com/ohler55/ojg/asm"
	"github.com/ohler55/ojg/jp"
)

func TestDelExistingMatch(t *testing.T) {
	root := map[string]any{"present": 1}
	p := asm.NewPlan([]any{[]any{"del", jp.MustParseString("$['absent','present']")}})
	if err := p.Execute(root); err != nil {
		t.Fatal(err)
	}
	if len(root) != 0 {
		t.Fatalf("first existing match remains: %v", root)
	}
}
