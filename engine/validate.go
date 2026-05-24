package engine

import (
	"fmt"
	"strings"

	"github.com/codestry/codestry/blocks"
	"github.com/codestry/codestry/ir"
)

type ValidationError struct {
	BlockID string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("[%s] %s", e.BlockID, e.Message)
}

type ValidationResult struct {
	Valid  bool
	Errors []ValidationError
}

func ValidateProgram(prog *ir.Program) *ValidationResult {
	result := &ValidationResult{Valid: true}
	blockMap := make(map[string]*ir.Block)
	for _, b := range prog.Blocks {
		blockMap[b.ID] = b
	}

	for _, b := range prog.Blocks {
		validateBlock(b, blockMap, result)
	}

	validateChains(prog, blockMap, result)
	validateTypes(prog, blockMap, result)

	if len(result.Errors) > 0 {
		result.Valid = false
	}
	return result
}

func validateBlock(b *ir.Block, blockMap map[string]*ir.Block, result *ValidationResult) {
	info := blocks.FindBlockInfo(b.Type)
	if info == nil && !looksLikeCustom(b.Type) {
		result.Errors = append(result.Errors, ValidationError{
			BlockID: b.ID,
			Message: fmt.Sprintf("unknown block type: %s", b.Type),
		})
		return
	}

	switch b.Type {
	case ir.BlockVarSet:
		name, _ := b.Params["var"].(string)
		if strings.TrimSpace(name) == "" {
			result.Errors = append(result.Errors, ValidationError{
				BlockID: b.ID, Message: "variable name cannot be empty",
			})
		}

	case ir.BlockVarChange:
		name, _ := b.Params["var"].(string)
		if strings.TrimSpace(name) == "" {
			result.Errors = append(result.Errors, ValidationError{
				BlockID: b.ID, Message: "variable name cannot be empty",
			})
		}
		amt := b.Params["amount"]
		if amt == nil {
			result.Errors = append(result.Errors, ValidationError{
				BlockID: b.ID, Message: "change amount is required",
			})
		} else if _, ok := amt.(float64); !ok {
			if _, ok := amt.(map[string]interface{}); !ok {
				result.Errors = append(result.Errors, ValidationError{
					BlockID: b.ID, Message: "change amount must be a number",
				})
			}
		}

	case ir.BlockControlRepeat:
		count := b.Params["count"]
		if count == nil {
			result.Errors = append(result.Errors, ValidationError{
				BlockID: b.ID, Message: "repeat count is required",
			})
		}

	case ir.BlockControlWait:
		secs := b.Params["seconds"]
		if secs == nil {
			result.Errors = append(result.Errors, ValidationError{
				BlockID: b.ID, Message: "wait duration is required",
			})
		}

	case ir.BlockIOPrint:
		if b.Params["message"] == nil {
			result.Errors = append(result.Errors, ValidationError{
				BlockID: b.ID, Message: "print message is required",
			})
		}

	case ir.BlockIOPrintVariable:
		name, _ := b.Params["var"].(string)
		if strings.TrimSpace(name) == "" {
			result.Errors = append(result.Errors, ValidationError{
				BlockID: b.ID, Message: "variable name cannot be empty",
			})
		}

	case ir.BlockWebRouteGet, ir.BlockWebRoutePost, ir.BlockWebRoutePut, ir.BlockWebRouteDelete:
		path, _ := b.Params["path"].(string)
		if strings.TrimSpace(path) == "" {
			result.Errors = append(result.Errors, ValidationError{
				BlockID: b.ID, Message: "route path is required",
			})
		} else if !strings.HasPrefix(path, "/") {
			result.Errors = append(result.Errors, ValidationError{
				BlockID: b.ID, Message: fmt.Sprintf("route path must start with '/', got '%s'", path),
			})
		}

	case ir.BlockWebStartServer:
		if _, ok := b.Params["port"].(float64); !ok {
			result.Errors = append(result.Errors, ValidationError{
				BlockID: b.ID, Message: "server port must be a number",
			})
		}

	case ir.BlockWebSendJSON:
		if b.Params["data"] == nil {
			result.Errors = append(result.Errors, ValidationError{
				BlockID: b.ID, Message: "JSON data is required",
			})
		}

	case ir.BlockMathRandom:
		if b.Params["min"] == nil || b.Params["max"] == nil {
			result.Errors = append(result.Errors, ValidationError{
				BlockID: b.ID, Message: "random needs min and max values",
			})
		}

	case ir.BlockFuncDefine:
		name, _ := b.Params["name"].(string)
		if strings.TrimSpace(name) == "" {
			result.Errors = append(result.Errors, ValidationError{
				BlockID: b.ID, Message: "function name cannot be empty",
			})
		}

	case ir.BlockStringLength, ir.BlockStringUpper, ir.BlockStringLower, ir.BlockStringTrim:
		if b.Params["str"] == nil {
			result.Errors = append(result.Errors, ValidationError{
				BlockID: b.ID, Message: "string input is required",
			})
		}

	case ir.BlockStringContains, ir.BlockStringIndex:
		if b.Params["str"] == nil || b.Params["substr"] == nil {
			result.Errors = append(result.Errors, ValidationError{
				BlockID: b.ID, Message: "string and substring are required",
			})
		}

	case ir.BlockStringReplace:
		if b.Params["str"] == nil || b.Params["old"] == nil || b.Params["new"] == nil {
			result.Errors = append(result.Errors, ValidationError{
				BlockID: b.ID, Message: "string, old, and new values are required",
			})
		}

	case ir.BlockStringSplit:
		if b.Params["str"] == nil || b.Params["delimiter"] == nil {
			result.Errors = append(result.Errors, ValidationError{
				BlockID: b.ID, Message: "string and delimiter are required",
			})
		}

	case ir.BlockStringSubstring:
		if b.Params["str"] == nil || b.Params["start"] == nil || b.Params["end"] == nil {
			result.Errors = append(result.Errors, ValidationError{
				BlockID: b.ID, Message: "string, start, and end are required",
			})
		}

	case ir.BlockOSSetenv:
		name, _ := b.Params["name"].(string)
		if strings.TrimSpace(name) == "" {
			result.Errors = append(result.Errors, ValidationError{
				BlockID: b.ID, Message: "environment variable name cannot be empty",
			})
		}

	case ir.BlockOSFileRead:
		path, _ := b.Params["path"].(string)
		if strings.TrimSpace(path) == "" {
			result.Errors = append(result.Errors, ValidationError{
				BlockID: b.ID, Message: "file path cannot be empty",
			})
		}

	case ir.BlockOSFileWrite:
		path, _ := b.Params["path"].(string)
		if strings.TrimSpace(path) == "" {
			result.Errors = append(result.Errors, ValidationError{
				BlockID: b.ID, Message: "file path cannot be empty",
			})
		}

	case ir.BlockErrorNew:
		if b.Params["message"] == nil {
			result.Errors = append(result.Errors, ValidationError{
				BlockID: b.ID, Message: "error message is required",
			})
		}

	case ir.BlockSyncWgAdd:
		wg, _ := b.Params["wg"].(string)
		if strings.TrimSpace(wg) == "" {
			result.Errors = append(result.Errors, ValidationError{
				BlockID: b.ID, Message: "waitgroup variable name is required",
			})
		}
	}
}

func validateChains(prog *ir.Program, blockMap map[string]*ir.Block, result *ValidationResult) {
	referencedAsNext := make(map[string]bool)
	for _, b := range prog.Blocks {
		if b.Next != "" {
			if _, exists := blockMap[b.Next]; !exists {
				result.Errors = append(result.Errors, ValidationError{
					BlockID: b.ID,
					Message: fmt.Sprintf("next block '%s' does not exist", b.Next),
				})
			}
			if referencedAsNext[b.Next] {
				result.Errors = append(result.Errors, ValidationError{
					BlockID: b.Next,
					Message: "block has multiple predecessors (chain conflict)",
				})
			}
			referencedAsNext[b.Next] = true
		}
	}

	hats := 0
	for _, b := range prog.Blocks {
		switch b.Type {
		case ir.BlockEventProgramStart, ir.BlockEventKeyPressed,
			ir.BlockEventButtonClick, ir.BlockEventTimerTrigger,
			ir.BlockEventWebhook:
			hats++
		}
	}
	if hats > 1 {
		result.Errors = append(result.Errors, ValidationError{
			BlockID: "program",
			Message: fmt.Sprintf("multiple event hats (%d) — only one program start allowed", hats),
		})
	}
}

func validateTypes(prog *ir.Program, blockMap map[string]*ir.Block, result *ValidationResult) {
	for _, b := range prog.Blocks {
		switch b.Type {
		case ir.BlockControlIf, ir.BlockControlIfElse, ir.BlockControlWhile:
			cond := b.Params["condition"]
			if cond != nil {
				if m, ok := cond.(map[string]interface{}); ok {
					t, _ := m["type"].(string)
					if t == "number" {
						result.Errors = append(result.Errors, ValidationError{
							BlockID: b.ID,
							Message: "condition must be a boolean expression, not a number",
						})
					}
				} else if _, ok := cond.(float64); ok {
					result.Errors = append(result.Errors, ValidationError{
						BlockID: b.ID,
						Message: "condition must be a boolean expression, not a number",
					})
				}
			}

		case ir.BlockControlRepeat:
			count := b.Params["count"]
			if m, ok := count.(map[string]interface{}); ok {
				t, _ := m["type"].(string)
				if t == "string" || t == "bool" {
					result.Errors = append(result.Errors, ValidationError{
						BlockID: b.ID,
						Message: fmt.Sprintf("repeat count cannot be a %s", t),
					})
				}
			} else if _, ok := count.(string); ok {
				result.Errors = append(result.Errors, ValidationError{
					BlockID: b.ID, Message: "repeat count must be a number",
				})
			}
		}
	}
}

func looksLikeCustom(btype ir.BlockType) bool {
	s := string(btype)
	return strings.Contains(s, "/") || strings.Contains(s, "_")
}

func (r *ValidationResult) ErrorString() string {
	if r.Valid {
		return ""
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%d error(s):\n", len(r.Errors)))
	for _, e := range r.Errors {
		sb.WriteString(fmt.Sprintf("  • %s\n", e.Message))
	}
	return strings.TrimSpace(sb.String())
}

func (r *ValidationResult) TopErrors(n int) []string {
	var out []string
	for i, e := range r.Errors {
		if i >= n {
			break
		}
		out = append(out, e.Message)
	}
	return out
}
