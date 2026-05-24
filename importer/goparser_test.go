package importer

import (
	"testing"

	"github.com/codestry/codestry/ir"
)

func TestGoToBlocks_Basic(t *testing.T) {
	src := `package main

import "fmt"

var score int

func main() {
	score = 5
	fmt.Println(score)
}`

	blocks, err := GoToBlocks(src)
	if err != nil {
		t.Fatalf("GoToBlocks failed: %v", err)
	}
	if len(blocks) == 0 {
		t.Fatal("expected at least one block")
	}

	var hasEvent, hasVarSet, hasPrint bool
	for _, b := range blocks {
		switch b.Type {
		case ir.BlockEventProgramStart:
			hasEvent = true
		case ir.BlockVarSet:
			hasVarSet = true
			if name, ok := b.Params["var"].(string); !ok || name != "score" {
				t.Errorf("expected var=score, got %v", b.Params["var"])
			}
			if b.Params["value"] == nil {
				t.Error("expected value param")
			}
		case ir.BlockIOPrint:
			hasPrint = true
			if b.Params["message"] == nil {
				t.Error("expected message param")
			}
		}
	}
	if !hasEvent {
		t.Error("expected event_program_start block")
	}
	if !hasVarSet {
		t.Error("expected var_set block")
	}
	if !hasPrint {
		t.Error("expected io_print block")
	}
}

func TestGoToBlocks_IfStatement(t *testing.T) {
	src := `package main

import "fmt"

func main() {
	x := 10
	if x > 5 {
		fmt.Println("big")
	}
}`

	blocks, err := GoToBlocks(src)
	if err != nil {
		t.Fatalf("GoToBlocks failed: %v", err)
	}
	if len(blocks) == 0 {
		t.Fatal("expected at least one block")
	}

	var hasIf bool
	for _, b := range blocks {
		if b.Type == ir.BlockControlIf {
			hasIf = true
			if b.Params["condition"] == nil {
				t.Error("expected condition param on if block")
			}
		}
	}
	if !hasIf {
		t.Error("expected control_if block")
	}
}
