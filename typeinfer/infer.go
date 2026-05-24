package typeinfer

import (
	"fmt"
	"strings"

	"github.com/codestry/codestry/ir"
)

type GoType string

const (
	TypeInt     GoType = "int"
	TypeFloat64 GoType = "float64"
	TypeString  GoType = "string"
	TypeBool    GoType = "bool"
	TypeVoid    GoType = "void"
	TypeError   GoType = "error"
)

type VarInfo struct {
	GoType    GoType
	IsList    bool
	ListItem  GoType
	Assigned  bool
	Usages    int
}

type InferenceResult struct {
	Variables map[string]VarInfo
	Imports   map[string]bool
}

type Inferencer struct {
	vars    map[string]VarInfo
	imports map[string]bool
	program *ir.Program
}

func New(prog *ir.Program) *Inferencer {
	return &Inferencer{
		vars:    make(map[string]VarInfo),
		imports: make(map[string]bool),
		program: prog,
	}
}

func (inf *Inferencer) Infer() *InferenceResult {
	for name, v := range inf.program.Variables {
		info := VarInfo{}
		if v.DefaultValue != nil {
			info.GoType = inf.inferValueType(v.DefaultValue)
			info.Assigned = true
		}
		inf.vars[name] = info
	}

	for _, block := range inf.program.Blocks {
		inf.processBlock(block)
	}

	for name, info := range inf.vars {
		if info.GoType == "" {
			info.GoType = TypeInt
			inf.vars[name] = info
		}
	}

	return &InferenceResult{
		Variables: inf.vars,
		Imports:   inf.imports,
	}
}

func (inf *Inferencer) processBlock(b *ir.Block) {
	switch b.Type {
	case ir.BlockVarSet:
		name, _ := b.Params["var"].(string)
		val := b.Params["value"]
		inf.assignVar(name, val)

	case ir.BlockVarChange:
		name, _ := b.Params["var"].(string)
		info := inf.getOrCreateVar(name)
		if info.GoType == "" {
			info.GoType = TypeInt
		}
		info.Assigned = true
		inf.vars[name] = info

	case ir.BlockVarGet:
		name, _ := b.Params["var"].(string)
		inf.getOrCreateVar(name)

	case ir.BlockDataAddItem:
		listName, _ := b.Params["list"].(string)
		info := inf.getOrCreateVar(listName)
		info.IsList = true
		if info.ListItem == "" {
			info.ListItem = TypeString
		}
		inf.vars[listName] = info

	case ir.BlockDataLength:
		inf.imports["fmt"] = true

	case ir.BlockIOPrint, ir.BlockIOPrintVariable:
		inf.imports["fmt"] = true

	case ir.BlockControlRepeat:
		inf.imports["fmt"] = true

	case ir.BlockControlWait:
		inf.imports["time"] = true

	case ir.BlockMathRandom:
		inf.imports["math/rand"] = true

	case ir.BlockWebGet, ir.BlockWebPost, ir.BlockWebPut, ir.BlockWebDelete, ir.BlockWebFetch:
		inf.imports["net/http"] = true
		inf.imports["io/ioutil"] = true
		inf.imports["fmt"] = true
	case ir.BlockWebRouteGet, ir.BlockWebRoutePost, ir.BlockWebRoutePut, ir.BlockWebRouteDelete:
		inf.imports["net/http"] = true
		inf.imports["encoding/json"] = true
	case ir.BlockWebSendJSON, ir.BlockWebReadJSON:
		inf.imports["encoding/json"] = true
	case ir.BlockWebStartServer:
		inf.imports["net/http"] = true
		inf.imports["log"] = true
		inf.imports["os"] = true
	case ir.BlockWebServeStatic:
		inf.imports["net/http"] = true
	case ir.BlockWebCORS:
		inf.imports["net/http"] = true
	case ir.BlockWebDBQuery:
		inf.imports["database/sql"] = true
		inf.imports["log"] = true
	case ir.BlockWebSocket:
		inf.imports["net/http"] = true
		inf.imports["log"] = true
	}
}

func (inf *Inferencer) assignVar(name string, val interface{}) {
	if name == "" {
		return
	}
	info := inf.getOrCreateVar(name)

	switch v := val.(type) {
	case map[string]interface{}:
		vv := valueFromMap(v)
		if vv != nil {
			info.GoType = inf.inferValueType(vv)
		}
	case *ir.Value:
		info.GoType = inf.inferValueType(v)
	case float64:
		if v == float64(int64(v)) {
			info.GoType = TypeInt
		} else {
			info.GoType = TypeFloat64
		}
	case string:
		info.GoType = TypeString
	case bool:
		info.GoType = TypeBool
	}
	info.Assigned = true
	inf.vars[name] = info
}

func (inf *Inferencer) inferValueType(v *ir.Value) GoType {
	if v == nil {
		return TypeInt
	}
	switch v.Type {
	case ir.ValueNumber:
		n, ok := v.Value.(float64)
		if !ok {
			return TypeInt
		}
		if n == float64(int64(n)) {
			return TypeInt
		}
		return TypeFloat64
	case ir.ValueString:
		return TypeString
	case ir.ValueBool:
		return TypeBool
	case ir.ValueVar:
		if info, ok := inf.vars[v.Name]; ok {
			return info.GoType
		}
		return TypeInt
	case ir.ValueBinary:
		lt := inf.inferValueType(v.Left)
		rt := inf.inferValueType(v.Right)
		if lt == TypeString || rt == TypeString {
			return TypeString
		}
		if lt == TypeFloat64 || rt == TypeFloat64 {
			return TypeFloat64
		}
		return TypeInt
	case ir.ValueFuncCall:
		return TypeInt
	default:
		return TypeInt
	}
}

func (inf *Inferencer) getOrCreateVar(name string) VarInfo {
	if info, ok := inf.vars[name]; ok {
		info.Usages++
		return info
	}
	info := VarInfo{GoType: TypeInt}
	inf.vars[name] = info
	return info
}

func valueFromMap(m map[string]interface{}) *ir.Value {
	if m == nil {
		return nil
	}
	v := &ir.Value{}
	if t, ok := m["type"].(string); ok {
		v.Type = ir.ValueType(t)
	}
	if val, ok := m["value"]; ok {
		v.Value = val
	}
	if name, ok := m["name"].(string); ok {
		v.Name = name
	}
	if op, ok := m["op"].(string); ok {
		v.Op = op
	}
	if left, ok := m["left"].(map[string]interface{}); ok {
		v.Left = valueFromMap(left)
	}
	if right, ok := m["right"].(map[string]interface{}); ok {
		v.Right = valueFromMap(right)
	}
	return v
}

func (r *InferenceResult) VarType(name string) GoType {
	if v, ok := r.Variables[name]; ok {
		return v.GoType
	}
	return TypeInt
}

func (r *InferenceResult) ImportList() []string {
	var result []string
	for imp := range r.Imports {
		result = append(result, imp)
	}
	return result
}

func (r *InferenceResult) String() string {
	var sb strings.Builder
	sb.WriteString("Variables:\n")
	for name, info := range r.Variables {
		t := string(info.GoType)
		if info.IsList {
			t = "[]" + string(info.ListItem)
		}
		sb.WriteString(fmt.Sprintf("  %s: %s (assigned: %v, usages: %d)\n", name, t, info.Assigned, info.Usages))
	}
	if len(r.Imports) > 0 {
		sb.WriteString("Imports: " + strings.Join(r.ImportList(), ", ") + "\n")
	}
	return sb.String()
}
