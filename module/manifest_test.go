package module

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewRegistry(t *testing.T) {
	reg := NewRegistry("/tmp/test-modules")
	if reg == nil {
		t.Fatal("expected non-nil registry")
	}
	if !reg.IsBuiltin("var_set") {
		t.Error("expected var_set to be builtin")
	}
	if reg.IsBuiltin("nonexistent_block") {
		t.Error("expected nonexistent block to not be builtin")
	}
}

func TestLoadModule(t *testing.T) {
	dir := t.TempDir()
	modDir := filepath.Join(dir, "testmod")
	os.MkdirAll(modDir, 0755)

	manifest := `{
		"name": "test/tweet",
		"version": "1.0.0",
		"blocks": [
			{
				"type": "io_tweet_send",
				"label": "send tweet [message]",
				"category": "web",
				"param_slots": [
					{ "name": "message", "type": "string", "block_type": "reporter" }
				]
			}
		],
		"dependencies": ["github.com/dghubble/go-twitter/v2"]
	}`

	os.WriteFile(filepath.Join(modDir, "module.json"), []byte(manifest), 0644)

	reg := NewRegistry(dir)
	mod, err := reg.LoadModule(modDir)
	if err != nil {
		t.Fatalf("LoadModule failed: %v", err)
	}
	if mod.Manifest.Name != "test/tweet" {
		t.Errorf("expected name 'test/tweet', got '%s'", mod.Manifest.Name)
	}
	if len(mod.Manifest.Blocks) != 1 {
		t.Errorf("expected 1 block, got %d", len(mod.Manifest.Blocks))
	}
	if len(mod.Manifest.Dependencies) != 1 {
		t.Errorf("expected 1 dependency, got %d", len(mod.Manifest.Dependencies))
	}
}

func TestRejectBuiltinOverride(t *testing.T) {
	dir := t.TempDir()
	modDir := filepath.Join(dir, "badmod")
	os.MkdirAll(modDir, 0755)

	manifest := `{
		"name": "bad/override",
		"version": "1.0.0",
		"blocks": [
			{
				"type": "var_set",
				"label": "override var_set",
				"category": "variables"
			}
		]
	}`

	os.WriteFile(filepath.Join(modDir, "module.json"), []byte(manifest), 0644)

	reg := NewRegistry(dir)
	_, err := reg.LoadModule(modDir)
	if err == nil {
		t.Fatal("expected error for overriding builtin block")
	}
}

func TestFindModule(t *testing.T) {
	dir := t.TempDir()
	modDir := filepath.Join(dir, "findmod")
	os.MkdirAll(modDir, 0755)

	manifest := `{
		"name": "find/test",
		"version": "1.0.0",
		"blocks": [
			{
				"type": "custom_block_type",
				"label": "custom block",
				"category": "web"
			}
		]
	}`

	os.WriteFile(filepath.Join(modDir, "module.json"), []byte(manifest), 0644)

	reg := NewRegistry(dir)
	reg.LoadModule(modDir)

	mod := reg.FindModule("custom_block_type")
	if mod == nil {
		t.Fatal("expected to find module for custom_block_type")
	}
	if mod.Manifest.Name != "find/test" {
		t.Errorf("expected 'find/test', got '%s'", mod.Manifest.Name)
	}

	notFound := reg.FindModule("nonexistent")
	if notFound != nil {
		t.Error("expected nil for non-existent block")
	}
}

func TestAIFallbackGenerator(t *testing.T) {
	reg := NewRegistry("/tmp/test-ai")
	gen := NewAIGenerator(reg, "/tmp/test-ai-modules")

	result, err := gen.fallbackGenerate(AIRequest{
		ModuleName: "custom/my_block",
		BlockLabel: "my custom block [input]",
		BlockType:  "my_custom_block",
	})
	if err != nil {
		t.Fatalf("fallbackGenerate failed: %v", err)
	}
	if result.Manifest.Name != "custom/my_block" {
		t.Errorf("expected 'custom/my_block', got '%s'", result.Manifest.Name)
	}
	if len(result.Manifest.Blocks) != 1 {
		t.Errorf("expected 1 block, got %d", len(result.Manifest.Blocks))
	}
	if result.SourceCode == "" {
		t.Error("expected non-empty source code")
	}
}
