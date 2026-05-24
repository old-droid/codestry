package ir

import (
	"testing"
)

func TestNewProgram(t *testing.T) {
	p := NewProgram("test")
	if p.Version != SchemaVersion {
		t.Errorf("expected version %s, got %s", SchemaVersion, p.Version)
	}
	if p.Project.Name != "test" {
		t.Errorf("expected name 'test', got '%s'", p.Project.Name)
	}
	if len(p.Blocks) != 0 {
		t.Errorf("expected 0 blocks, got %d", len(p.Blocks))
	}
}

func TestAddAndFindBlock(t *testing.T) {
	p := NewProgram("test")
	b := NewBlock("b1", BlockVarSet, 10, 20)
	b.Params["var"] = "score"
	b.Params["value"] = float64(5)

	p.AddBlock(b)
	if len(p.Blocks) != 1 {
		t.Fatalf("expected 1 block, got %d", len(p.Blocks))
	}

	found := p.FindBlock("b1")
	if found == nil {
		t.Fatal("expected to find block b1")
	}
	if found.Type != BlockVarSet {
		t.Errorf("expected BlockVarSet, got %s", found.Type)
	}
	if found.X != 10 || found.Y != 20 {
		t.Errorf("expected position (10,20), got (%d,%d)", found.X, found.Y)
	}
}

func TestValueBuilders(t *testing.T) {
	n := NumberValue(42)
	if n.Type != ValueNumber || n.Value != float64(42) {
		t.Error("NumberValue failed")
	}

	s := StringValue("hello")
	if s.Type != ValueString || s.Value != "hello" {
		t.Error("StringValue failed")
	}

	b := BoolValue(true)
	if b.Type != ValueBool || b.Value != true {
		t.Error("BoolValue failed")
	}

	v := VarValue("score")
	if v.Type != ValueVar || v.Name != "score" {
		t.Error("VarValue failed")
	}

	op := BinaryOp("+", n, v)
	if op.Type != ValueBinary || op.Op != "+" {
		t.Error("BinaryOp failed")
	}
}

func TestJSONRoundTrip(t *testing.T) {
	p := NewProgram("roundtrip")
	p.AddBlock(NewBlock("b1", BlockEventProgramStart, 0, 0))
	p.AddBlock(NewBlock("b2", BlockIOPrint, 0, 0))
	p.Variables["score"] = Variable{DefaultValue: NumberValue(0)}

	json, err := p.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON failed: %v", err)
	}

	p2 := NewProgram("")
	err = p2.FromJSON(json)
	if err != nil {
		t.Fatalf("FromJSON failed: %v", err)
	}

	if p2.Project.Name != "roundtrip" {
		t.Errorf("expected name 'roundtrip', got '%s'", p2.Project.Name)
	}
	if len(p2.Blocks) != 2 {
		t.Errorf("expected 2 blocks, got %d", len(p2.Blocks))
	}
	if _, ok := p2.Variables["score"]; !ok {
		t.Error("expected variable 'score'")
	}
}
