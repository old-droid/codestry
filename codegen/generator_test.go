package codegen

import (
	"strings"
	"testing"

	"github.com/codestry/codestry/ir"
	"github.com/codestry/codestry/typeinfer"
)

func TestSimpleProgram(t *testing.T) {
	prog := ir.NewProgram("test")
	prog.AddBlock(&ir.Block{
		ID:   "b1",
		Type: ir.BlockEventProgramStart,
		Next: "b2",
	})
	prog.AddBlock(&ir.Block{
		ID:   "b2",
		Type: ir.BlockVarSet,
		Params: map[string]interface{}{
			"var":   "score",
			"value": float64(10),
		},
		Next: "b3",
	})
	prog.AddBlock(&ir.Block{
		ID:   "b3",
		Type: ir.BlockIOPrint,
		Params: map[string]interface{}{
			"message": "done",
		},
	})
	prog.Variables["score"] = ir.Variable{DefaultValue: ir.NumberValue(0)}

	inferred := typeinfer.New(prog).Infer()
	gen := New(prog, inferred)
	code, err := gen.Generate()
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if !strings.Contains(code, "package main") {
		t.Error("expected package main")
	}
	if !strings.Contains(code, `"fmt"`) {
		t.Error("expected import fmt")
	}
	if !strings.Contains(code, "score = 10") {
		t.Error("expected score assignment")
	}
	if !strings.Contains(code, `fmt.Println("done")`) {
		t.Error("expected print statement")
	}
}

func TestControlFlow(t *testing.T) {
	prog := ir.NewProgram("test")
	prog.AddBlock(&ir.Block{
		ID:   "b1",
		Type: ir.BlockEventProgramStart,
		Next: "b2",
	})
	prog.AddBlock(&ir.Block{
		ID:   "b2",
		Type: ir.BlockControlIf,
		Params: map[string]interface{}{
			"condition": map[string]interface{}{
				"type":  "binary_op",
				"op":    ">",
				"left":  map[string]interface{}{"type": "var", "name": "score"},
				"right": map[string]interface{}{"type": "number", "value": float64(10)},
			},
		},
	})
	prog.Variables["score"] = ir.Variable{DefaultValue: ir.NumberValue(0)}

	inferred := typeinfer.New(prog).Infer()
	gen := New(prog, inferred)
	code, err := gen.Generate()
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if !strings.Contains(code, "if") {
		t.Error("expected if statement")
	}
}

func TestRepeatBlock(t *testing.T) {
	prog := ir.NewProgram("test")
	prog.AddBlock(&ir.Block{
		ID:   "b1",
		Type: ir.BlockEventProgramStart,
		Next: "b2",
	})
	prog.AddBlock(&ir.Block{
		ID:   "b2",
		Type: ir.BlockControlRepeat,
		Params: map[string]interface{}{
			"count": float64(5),
		},
		Next: "b3",
	})
	prog.AddBlock(&ir.Block{
		ID:   "b3",
		Type: ir.BlockIOPrint,
		Params: map[string]interface{}{
			"message": "hello",
		},
	})

	inferred := typeinfer.New(prog).Infer()
	gen := New(prog, inferred)
	code, err := gen.Generate()
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if !strings.Contains(code, "for i := 0; i < 5; i++") {
		t.Error("expected for loop, got:", code)
	}
}
