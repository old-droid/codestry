package importer

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"

	"github.com/codestry/codestry/ir"
)

func GoToBlocks(source string) ([]*ir.Block, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", source, parser.AllErrors)
	if err != nil {
		return nil, fmt.Errorf("parse Go source: %w", err)
	}

	var blocks []*ir.Block
	blockID := 0
	nextID := func() string {
		blockID++
		return fmt.Sprintf("b%d", blockID)
	}

	walkFuncDecl := func(fn *ast.FuncDecl) {
		if fn.Name == nil {
			return
		}
		if fn.Name.Name == "main" || fn.Name.Name == "init" {
			b := ir.NewBlock(nextID(), ir.BlockEventProgramStart, 2, 2)
			blocks = append(blocks, b)
		}
		var prevID string
		if len(blocks) > 0 {
			prevID = blocks[len(blocks)-1].ID
		}
		if fn.Body == nil {
			return
		}
		for _, stmt := range fn.Body.List {
			id := nextID()
			b := stmtToBlock(stmt, id)
			if b == nil {
				continue
			}
			if prevID != "" {
				lastBlock := findBlockByID(blocks, prevID)
				if lastBlock != nil {
					lastBlock.Next = b.ID
				}
			}
			blocks = append(blocks, b)
			prevID = b.ID
		}
	}

	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			walkFuncDecl(d)
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				if vs, ok := spec.(*ast.ValueSpec); ok {
					for i, name := range vs.Names {
						if name == nil {
							continue
						}
						id := nextID()
						b := ir.NewBlock(id, ir.BlockVarSet, 2, 2)
						b.Params["var"] = name.Name
						if i < len(vs.Values) {
							b.Params["value"] = exprToValue(vs.Values[i])
						} else if vs.Type != nil {
							b.Params["value"] = exprToValue(vs.Type)
						} else {
							b.Params["value"] = float64(0)
						}
						blocks = append(blocks, b)
						if len(blocks) >= 2 {
							prev := blocks[len(blocks)-2]
							if prev.Next == "" {
								prev.Next = id
							}
						}
					}
				}
			}
		}
	}

	return blocks, nil
}

func stmtToBlock(stmt ast.Stmt, id string) *ir.Block {
	switch s := stmt.(type) {
	case *ast.AssignStmt:
		if len(s.Lhs) != 1 {
			return nil
		}
		name, ok := s.Lhs[0].(*ast.Ident)
		if !ok {
			return nil
		}
		rhs := exprToValue(s.Rhs[0])
		if s.Tok.String() == "+=" {
			b := ir.NewBlock(id, ir.BlockVarChange, 2, 2)
			b.Params["var"] = name.Name
			b.Params["amount"] = rhs
			return b
		}
		b := ir.NewBlock(id, ir.BlockVarSet, 2, 2)
		b.Params["var"] = name.Name
		b.Params["value"] = rhs
		return b

	case *ast.ExprStmt:
		call, ok := s.X.(*ast.CallExpr)
		if !ok {
			return nil
		}
		return callToBlock(call, id)

	case *ast.IfStmt:
		b := ir.NewBlock(id, ir.BlockControlIf, 2, 2)
		b.Params["condition"] = exprToValue(s.Cond)
		if s.Body != nil {
			innerID := 0
			var prevInner string
			for _, stmt := range s.Body.List {
				innerID++
				childID := fmt.Sprintf("%s_in%d", id, innerID)
				child := stmtToBlock(stmt, childID)
				if child == nil {
					continue
				}
				if prevInner != "" {
					innerBlock := findBlockByID([]*ir.Block{child}, prevInner)
					if innerBlock != nil {
						innerBlock.Next = childID
					}
				}
				b.Next = childID
				prevInner = childID
			}
		}
		return b

	case *ast.ForStmt:
		b := ir.NewBlock(id, ir.BlockControlRepeat, 2, 2)
		if s.Cond != nil {
			b.Params["count"] = exprToValue(s.Cond)
		} else {
			b.Params["count"] = float64(10)
		}
		return b

	case *ast.ReturnStmt:
		b := ir.NewBlock(id, ir.BlockFuncReturn, 2, 2)
		if len(s.Results) > 0 {
			b.Params["value"] = exprToValue(s.Results[0])
		}
		return b

	case *ast.IncDecStmt:
		if ident, ok := s.X.(*ast.Ident); ok {
			b := ir.NewBlock(id, ir.BlockVarChange, 2, 2)
			b.Params["var"] = ident.Name
			b.Params["amount"] = float64(1)
			return b
		}
		return nil

	default:
		return nil
	}
}

func callToBlock(call *ast.CallExpr, id string) *ir.Block {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok {
		return nil
	}

	switch pkg.Name + "." + sel.Sel.Name {
	case "fmt.Println":
		b := ir.NewBlock(id, ir.BlockIOPrint, 2, 2)
		if len(call.Args) > 0 {
			b.Params["message"] = exprToValue(call.Args[0])
		}
		return b

	case "fmt.Printf":
		b := ir.NewBlock(id, ir.BlockIOPrint, 2, 2)
		if len(call.Args) > 0 {
			b.Params["message"] = exprToValue(call.Args[0])
		}
		return b

	case "time.Sleep":
		b := ir.NewBlock(id, ir.BlockControlWait, 2, 2)
		if len(call.Args) > 0 {
			arg := call.Args[0]
			if bin, ok := arg.(*ast.BinaryExpr); ok && bin.Op.String() == "*" {
				if dur, ok := bin.X.(*ast.BasicLit); ok && dur.Kind == token.INT {
					n, _ := strconv.ParseFloat(dur.Value, 64)
					b.Params["seconds"] = n
				}
			}
		}
		if b.Params["seconds"] == nil {
			b.Params["seconds"] = float64(1)
		}
		return b

	case "os.Exit":
		b := ir.NewBlock(id, ir.BlockOSExit, 2, 2)
		if len(call.Args) > 0 {
			b.Params["code"] = exprToValue(call.Args[0])
		}
		return b

	case "strconv.Itoa":
		return nil
	case "strconv.Atoi":
		return nil
	}

	return nil
}

func exprToValue(expr ast.Expr) interface{} {
	if expr == nil {
		return nil
	}
	switch e := expr.(type) {
	case *ast.BasicLit:
		switch e.Kind {
		case token.INT:
			if n, err := strconv.ParseFloat(e.Value, 64); err == nil {
				return n
			}
			return float64(0)
		case token.FLOAT:
			if n, err := strconv.ParseFloat(e.Value, 64); err == nil {
				return n
			}
			return float64(0)
		case token.STRING:
			s, err := strconv.Unquote(e.Value)
			if err != nil {
				return e.Value
			}
			return s
		case token.CHAR:
			return string(e.Value)
		}
		return e.Value

	case *ast.Ident:
		if e.Name == "true" {
			return true
		}
		if e.Name == "false" {
			return false
		}
		return ir.VarValue(e.Name)

	case *ast.BinaryExpr:
		left := exprToValue(e.X)
		right := exprToValue(e.Y)
		if left == nil {
			left = float64(0)
		}
		if right == nil {
			right = float64(0)
		}
		if lv, ok := left.(*ir.Value); ok && lv.Type == ir.ValueVar {
		}
		if rv, ok := right.(*ir.Value); ok && rv.Type == ir.ValueVar {
		}
		if ll, lok := left.(float64); lok {
			if rl, rok := right.(float64); rok {
				return ir.BinaryOp(e.Op.String(), ir.NumberValue(ll), ir.NumberValue(rl))
			}
		}
		if ls, lok := left.(string); lok {
			if rs, rok := right.(string); rok {
				return ir.BinaryOp(e.Op.String(), ir.StringValue(ls), ir.StringValue(rs))
			}
		}
		lv := toIRValue(left)
		rv := toIRValue(right)
		return ir.BinaryOp(e.Op.String(), lv, rv)

	case *ast.ParenExpr:
		return exprToValue(e.X)

	case *ast.UnaryExpr:
		if e.Op.String() == "-" {
			val := exprToValue(e.X)
			if n, ok := val.(float64); ok {
				return -n
			}
		}
		return exprToValue(e.X)

	case *ast.CallExpr:
		if sel, ok := e.Fun.(*ast.SelectorExpr); ok {
			if pkg, ok := sel.X.(*ast.Ident); ok {
				full := pkg.Name + "." + sel.Sel.Name
				switch full {
				case "strconv.Atoi":
					if len(e.Args) > 0 {
						return exprToValue(e.Args[0])
					}
				}
			}
		}
		return float64(0)

	default:
		return float64(0)
	}
}

func toIRValue(val interface{}) *ir.Value {
	switch v := val.(type) {
	case float64:
		return ir.NumberValue(v)
	case string:
		return ir.StringValue(v)
	case bool:
		return ir.BoolValue(v)
	case *ir.Value:
		return v
	default:
		return ir.NumberValue(0)
	}
}

func findBlockByID(blocks []*ir.Block, id string) *ir.Block {
	for _, b := range blocks {
		if b.ID == id {
			return b
		}
	}
	return nil
}
