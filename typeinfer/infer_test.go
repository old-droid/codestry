package typeinfer

import (
	"testing"

	"github.com/codestry/codestry/ir"
)

func TestInferNumberVar(t *testing.T) {
	prog := ir.NewProgram("test")
	prog.Variables["score"] = ir.Variable{DefaultValue: ir.NumberValue(0)}

	inf := New(prog)
	result := inf.Infer()

	v := result.VarType("score")
	if v != TypeInt {
		t.Errorf("expected TypeInt, got %s", v)
	}
}

func TestInferStringVar(t *testing.T) {
	prog := ir.NewProgram("test")
	prog.Variables["name"] = ir.Variable{DefaultValue: ir.StringValue("hello")}

	inf := New(prog)
	result := inf.Infer()

	v := result.VarType("name")
	if v != TypeString {
		t.Errorf("expected TypeString, got %s", v)
	}
}

func TestImportsAdded(t *testing.T) {
	prog := ir.NewProgram("test")
	prog.AddBlock(&ir.Block{
		ID:   "b1",
		Type: ir.BlockEventProgramStart,
		Next: "b2",
	})
	prog.AddBlock(&ir.Block{
		ID:   "b2",
		Type: ir.BlockControlWait,
		Params: map[string]interface{}{
			"seconds": float64(1),
		},
	})
	prog.AddBlock(&ir.Block{
		ID:   "b3",
		Type: ir.BlockIOPrint,
		Params: map[string]interface{}{
			"message": "test",
		},
	})

	inf := New(prog)
	result := inf.Infer()

	imports := result.ImportList()
	hasFmt := false
	hasTime := false
	for _, imp := range imports {
		if imp == "fmt" {
			hasFmt = true
		}
		if imp == "time" {
			hasTime = true
		}
	}
	if !hasFmt {
		t.Error("expected fmt import")
	}
	if !hasTime {
		t.Error("expected time import")
	}
}

func TestInferFromAssignment(t *testing.T) {
	prog := ir.NewProgram("test")
	prog.AddBlock(&ir.Block{
		ID:   "b1",
		Type: ir.BlockVarSet,
		Params: map[string]interface{}{
			"var":   "myVar",
			"value": float64(42),
		},
	})

	inf := New(prog)
	result := inf.Infer()
	v := result.VarType("myVar")
	if v != TypeInt {
		t.Errorf("expected TypeInt, got %s", v)
	}
}
