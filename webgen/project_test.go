package webgen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codestry/codestry/ir"
)

func TestAnalyzeRoutes(t *testing.T) {
	prog := ir.NewProgram("testapi")
	prog.AddBlock(&ir.Block{
		ID:   "r1",
		Type: ir.BlockWebRouteGet,
		Params: map[string]interface{}{
			"path": "/api/items",
		},
	})
	prog.AddBlock(&ir.Block{
		ID:   "r2",
		Type: ir.BlockWebRoutePost,
		Params: map[string]interface{}{
			"path": "/api/items",
		},
	})
	prog.AddBlock(&ir.Block{
		ID:   "srv",
		Type: ir.BlockWebStartServer,
		Params: map[string]interface{}{
			"port": float64(3000),
		},
	})

	gen := New(prog)
	gen.Analyze()

	if len(gen.config.Routes) != 2 {
		t.Fatalf("expected 2 routes, got %d", len(gen.config.Routes))
	}
	if gen.config.Routes[0].Method != "GET" {
		t.Errorf("expected GET, got %s", gen.config.Routes[0].Method)
	}
	if gen.config.Routes[1].Path != "/api/items" {
		t.Errorf("expected /api/items, got %s", gen.config.Routes[1].Path)
	}
	if gen.config.Port != 3000 {
		t.Errorf("expected port 3000, got %d", gen.config.Port)
	}
}

func TestGenerateProject(t *testing.T) {
	prog := ir.NewProgram("myapp")
	prog.AddBlock(&ir.Block{
		ID:   "r1",
		Type: ir.BlockWebRouteGet,
		Params: map[string]interface{}{
			"path": "/api/items",
		},
		Next: "b1",
	})
	prog.AddBlock(&ir.Block{
		ID:   "b1",
		Type: ir.BlockWebSendJSON,
		Params: map[string]interface{}{
			"data": `{"items": []}`,
		},
	})
	prog.AddBlock(&ir.Block{
		ID:   "srv",
		Type: ir.BlockWebStartServer,
		Params: map[string]interface{}{
			"port": float64(8080),
		},
	})

	gen := New(prog)
	outDir := t.TempDir()

	if err := gen.Generate(outDir); err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	files := []string{
		"main.go",
		"handlers/api.go",
		"models/types.go",
		"go.mod",
		"codestry.json",
		"Dockerfile",
	}
	for _, f := range files {
		path := filepath.Join(outDir, f)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("expected file %s to exist", f)
		}
	}

	mainGo, _ := os.ReadFile(filepath.Join(outDir, "main.go"))
	if !strings.Contains(string(mainGo), "handleGetApiItems") {
		t.Errorf("expected handleGetApiItems in main.go, got:\n%s", string(mainGo))
	}
	if !strings.Contains(string(mainGo), "8080") {
		t.Errorf("expected port 8080 in main.go, got:\n%s", string(mainGo))
	}
}

func TestCORSConfig(t *testing.T) {
	prog := ir.NewProgram("corsapp")
	prog.AddBlock(&ir.Block{
		ID:   "cors",
		Type: ir.BlockWebCORS,
		Params: map[string]interface{}{
			"origin": "https://example.com",
		},
	})

	gen := New(prog)
	gen.Analyze()

	if !gen.config.UseCORS {
		t.Error("expected CORS enabled")
	}
	if gen.config.CORSOrigin != "https://example.com" {
		t.Errorf("expected origin https://example.com, got %s", gen.config.CORSOrigin)
	}
}

func TestOpenAPIGeneration(t *testing.T) {
	prog := ir.NewProgram("oapi")
	prog.AddBlock(&ir.Block{
		ID:   "r1",
		Type: ir.BlockWebRouteGet,
		Params: map[string]interface{}{
			"path": "/api/users",
		},
	})
	prog.AddBlock(&ir.Block{
		ID:   "r2",
		Type: ir.BlockWebRoutePost,
		Params: map[string]interface{}{
			"path": "/api/users",
		},
	})

	gen := New(prog)
	gen.Analyze()
	spec := gen.GenerateOpenAPI()

	if !strings.Contains(spec, "openapi:") {
		t.Error("expected openapi header")
	}
	if !strings.Contains(spec, "/api/users") {
		t.Error("expected /api/users path")
	}
	if !strings.Contains(spec, "get:") {
		t.Error("expected get method")
	}
	if !strings.Contains(spec, "post:") {
		t.Error("expected post method")
	}
}

func TestHandlerName(t *testing.T) {
	prog := ir.NewProgram("test")
	gen := New(prog)

	tests := []struct {
		path   string
		method string
		want   string
	}{
		{"/api/items", "GET", "handleGetApiItems"},
		{"/", "GET", "handleGetRoot"},
		{"/users/:id", "DELETE", "handleDeleteUsersId"},
	}
	for _, tt := range tests {
		got := gen.handlerName(tt.path, tt.method)
		if got != tt.want {
			t.Errorf("handlerName(%q, %q) = %q, want %q", tt.path, tt.method, got, tt.want)
		}
	}
}
