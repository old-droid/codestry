package module

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

type AIRequest struct {
	Task        string        `json:"task"`
	IRSchema    string        `json:"ir_schema"`
	ModuleName  string        `json:"module_name"`
	BlockLabel  string        `json:"block_label"`
	BlockType   string        `json:"block_type"`
}

type AIGeneratedModule struct {
	Manifest     ModuleManifest `json:"manifest"`
	SourceCode   string         `json:"source_code"`
	Dependencies []string       `json:"dependencies"`
}

type AIGenerator struct {
	registry *Registry
	modulesDir string
	binPath    string
}

func NewAIGenerator(registry *Registry, modulesDir string) *AIGenerator {
	return &AIGenerator{
		registry:   registry,
		modulesDir: modulesDir,
		binPath:    "opencode",
	}
}

func (g *AIGenerator) SetBinPath(path string) {
	g.binPath = path
}

func (g *AIGenerator) GenerateModule(blockLabel, blockType string) (*AIGeneratedModule, error) {
	irSchema := `{
  "type": "object",
  "properties": {
    "version": { "type": "string" },
    "blocks": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "id": { "type": "string" },
          "type": { "type": "string" },
          "params": { "type": "object" },
          "next": { "type": "string" }
        }
      }
    }
  }
}`

	moduleName := fmt.Sprintf("custom/%s", blockType)

	prompt := fmt.Sprintf(`Build a Codestry module for "%s". 

The block type identifier is "%s".

Codestry is a block-based visual programming environment that generates Go code. A module consists of:
1. A module.json manifest describing the block(s)
2. A .go implementation file

The IR JSON schema for blocks is:
%s

module.json format:
{
  "name": "%s",
  "version": "1.0.0",
  "blocks": [
    {
      "type": "%s",
      "label": "%s",
      "category": "web",
      "param_slots": [...],
      "generator": "functionName()"
    }
  ],
  "dependencies": []
}

Generate:
1. A complete module.json manifest
2. A Go implementation file that works with the Codestry engine
3. List any Go dependencies needed

Output as JSON with fields: manifest (object), source_code (string), dependencies (array of strings)`, blockLabel, blockType, irSchema, moduleName, blockType, blockLabel)

	req := AIRequest{
		Task:       prompt,
		IRSchema:   irSchema,
		ModuleName: moduleName,
		BlockLabel: blockLabel,
		BlockType:  blockType,
	}

	return g.callAI(req)
}

func (g *AIGenerator) callAI(req AIRequest) (*AIGeneratedModule, error) {
	cmd := exec.Command(g.binPath, "run", fmt.Sprintf("build a codestry module: %s", req.Task))
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return g.fallbackGenerate(req)
	}

	var result AIGeneratedModule
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		return g.fallbackGenerate(req)
	}

	return &result, nil
}

func (g *AIGenerator) fallbackGenerate(req AIRequest) (*AIGeneratedModule, error) {
	manifest := ModuleManifest{
		Name:    req.ModuleName,
		Version: "1.0.0",
		Blocks: []BlockDef{
			{
				Type:     req.BlockType,
				Label:    req.BlockLabel,
				Category: "web",
				ParamSlots: []ParamSlot{
					{Name: "input", Type: "any", BlockType: "reporter", Required: false},
				},
				Shape: "stack",
			},
		},
		Dependencies: []string{},
		SourceFiles:  []string{fmt.Sprintf("%s.go", req.BlockType)},
	}

	sourceCode := g.generateFallbackSource(req.BlockType)

	return &AIGeneratedModule{
		Manifest:     manifest,
		SourceCode:   sourceCode,
		Dependencies: []string{},
	}, nil
}

func (g *AIGenerator) generateFallbackSource(blockType string) string {
	return fmt.Sprintf(`package custom

import (
	"fmt"
	"net/http"
)

func init() {
	// Auto-registered by Codestry module loader
}

// %s implements the block logic
func %s(input interface{}) (interface{}, error) {
	fmt.Printf("custom block %%s executed with input: %%v\\n", "%s", input)
	return input, nil
}

// %sHandler is an HTTP handler variant
func %sHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `+"`"+`{"status": "ok", "block": "%s"}`+"`"+`)
}
`, blockType, blockType, blockType, blockType, blockType, blockType)
}

func (g *AIGenerator) SaveModule(result *AIGeneratedModule) (*Module, error) {
	moduleDir := filepath.Join(g.modulesDir, result.Manifest.Name)
	if err := os.MkdirAll(moduleDir, 0755); err != nil {
		return nil, fmt.Errorf("create module dir: %w", err)
	}

	manifestData, err := json.MarshalIndent(result.Manifest, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal manifest: %w", err)
	}

	if err := os.WriteFile(filepath.Join(moduleDir, "module.json"), manifestData, 0644); err != nil {
		return nil, fmt.Errorf("write manifest: %w", err)
	}

	if result.SourceCode != "" {
		sourceFile := filepath.Join(moduleDir, fmt.Sprintf("%s.go", result.Manifest.Blocks[0].Type))
		if err := os.WriteFile(sourceFile, []byte(result.SourceCode), 0644); err != nil {
			return nil, fmt.Errorf("write source: %w", err)
		}
	}

	return g.registry.LoadModule(moduleDir)
}
