package module

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type ModuleManifest struct {
	Name         string      `json:"name"`
	Version      string      `json:"version"`
	Description  string      `json:"description,omitempty"`
	Blocks       []BlockDef  `json:"blocks"`
	Dependencies []string    `json:"dependencies,omitempty"`
	SourceFiles  []string    `json:"source_files,omitempty"`
}

type BlockDef struct {
	Type       string     `json:"type"`
	Label      string     `json:"label"`
	Category   string     `json:"category"`
	ParamSlots []ParamSlot `json:"param_slots,omitempty"`
	Generator  string     `json:"generator,omitempty"`
	Shape      string     `json:"shape,omitempty"`
}

type ParamSlot struct {
	Name      string `json:"name"`
	Type      string `json:"type"`
	BlockType string `json:"block_type"`
	Default   interface{} `json:"default,omitempty"`
	Required  bool   `json:"required,omitempty"`
}

type Module struct {
	Manifest ModuleManifest
	Dir      string
	Loaded   bool
}

type Registry struct {
	dir     string
	modules map[string]*Module
	builtin map[string]bool
}

func NewRegistry(modulesDir string) *Registry {
	reg := &Registry{
		dir:     modulesDir,
		modules: make(map[string]*Module),
		builtin: make(map[string]bool),
	}
	reg.initBuiltinTypes()
	return reg
}

func (r *Registry) initBuiltinTypes() {
	builtins := []string{
		"event_program_start", "event_key_pressed", "event_button_clicked",
		"event_timer_trigger", "event_webhook",
		"control_if", "control_if_else", "control_repeat", "control_forever",
		"control_while", "control_for_each", "control_wait", "control_stop",
		"var_set", "var_change", "var_get",
		"data_add_item", "data_delete_item", "data_length", "data_item_at",
		"logic_compare", "logic_and", "logic_or", "logic_not",
		"logic_true", "logic_false", "logic_contains",
		"math_add", "math_subtract", "math_multiply", "math_divide",
		"math_random", "math_round", "math_number",
		"func_define", "func_call", "func_return",
		"io_print", "io_show", "io_draw_rect", "io_send_message",
		"web_get", "web_post", "web_put", "web_delete", "web_fetch", "web_websocket",
		"web_route_get", "web_route_post", "web_route_put", "web_route_delete",
		"web_send_json", "web_read_json", "web_query_param", "web_set_status",
		"web_set_header", "web_start_server", "web_serve_static", "web_cors",
		"web_db_query", "web_request_data",
		"string_literal",
	}
	for _, b := range builtins {
		r.builtin[b] = true
	}
}

func (r *Registry) LoadModule(dir string) (*Module, error) {
	manifestPath := filepath.Join(dir, "module.json")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("read manifest: %w", err)
	}

	var manifest ModuleManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("parse manifest: %w", err)
	}

	if err := r.validateManifest(&manifest); err != nil {
		return nil, fmt.Errorf("validate: %w", err)
	}

	mod := &Module{
		Manifest: manifest,
		Dir:      dir,
		Loaded:   true,
	}

	for _, b := range manifest.Blocks {
		if r.builtin[b.Type] {
			return nil, fmt.Errorf("block type '%s' is built-in and cannot be overridden", b.Type)
		}
	}

	r.modules[manifest.Name] = mod
	return mod, nil
}

func (r *Registry) validateManifest(m *ModuleManifest) error {
	if m.Name == "" {
		return fmt.Errorf("module name is required")
	}
	if len(m.Blocks) == 0 {
		return fmt.Errorf("module must define at least one block")
	}
	for _, b := range m.Blocks {
		if b.Type == "" {
			return fmt.Errorf("block type is required")
		}
		if b.Label == "" {
			return fmt.Errorf("block label is required for type '%s'", b.Type)
		}
	}
	return nil
}

func (r *Registry) FindModule(blockType string) *Module {
	for _, mod := range r.modules {
		for _, b := range mod.Manifest.Blocks {
			if b.Type == blockType {
				return mod
			}
		}
	}
	return nil
}

func (r *Registry) ListModules() []*Module {
	var result []*Module
	for _, mod := range r.modules {
		result = append(result, mod)
	}
	return result
}

func (r *Registry) ListModuleBlocks() []BlockDef {
	var result []BlockDef
	for _, mod := range r.modules {
		result = append(result, mod.Manifest.Blocks...)
	}
	return result
}

func (r *Registry) IsBuiltin(blockType string) bool {
	return r.builtin[blockType]
}

func (m *Module) ToJSON() (string, error) {
	data, err := json.MarshalIndent(m.Manifest, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}
