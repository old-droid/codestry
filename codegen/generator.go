package codegen

import (
	"fmt"
	"strings"

	"github.com/codestry/codestry/ir"
	"github.com/codestry/codestry/typeinfer"
)

type Generator struct {
	program   *ir.Program
	inferred  *typeinfer.InferenceResult
	imports   map[string]bool
	vars      map[string]bool
	generated map[string]bool
	indent    int
	sb        strings.Builder
}

func New(prog *ir.Program, inferred *typeinfer.InferenceResult) *Generator {
	return &Generator{
		program:   prog,
		inferred:  inferred,
		imports:   make(map[string]bool),
		vars:      make(map[string]bool),
		generated: make(map[string]bool),
	}
}

func (g *Generator) Generate() (string, error) {
	for _, block := range g.program.Blocks {
		g.collectImports(block)
	}

	g.sb.Reset()
	g.writeLine("package main")
	g.writeLine("")

	if len(g.imports) > 0 {
		g.writeLine("import (")
		g.indent++
		for imp := range g.imports {
			if imp == "fmt" {
				g.writeLine(`"fmt"`)
			} else {
				g.writeLine(fmt.Sprintf(`"%s"`, imp))
			}
		}
		g.indent--
		g.writeLine(")")
		g.writeLine("")
	}

	for name, info := range g.inferred.Variables {
		if info.Assigned {
			goType := string(info.GoType)
			if goType == "" {
				goType = "int"
			}
			if info.IsList {
				goType = "[]" + string(info.ListItem)
				if goType == "[]" {
					goType = "[]interface{}"
				}
			}
			g.writeLine(fmt.Sprintf("var %s %s", name, goType))
			g.vars[name] = true
		}
	}
	if len(g.inferred.Variables) > 0 {
		g.writeLine("")
	}

	g.writeLine("func main() {")
	g.indent++

	hatBlock := g.findHatBlock()
	if hatBlock != nil {
		g.generateBlockChain(hatBlock)
	} else {
		g.writeLine("// no event block found")
	}

	g.indent--
	g.writeLine("}")

	return g.sb.String(), nil
}

func (g *Generator) collectImports(b *ir.Block) {
	switch b.Type {
	case ir.BlockIOPrint, ir.BlockIOPrintVariable:
		g.imports["fmt"] = true
	case ir.BlockControlWait:
		g.imports["time"] = true
	case ir.BlockMathRandom:
		g.imports["math/rand"] = true
	case ir.BlockWebGet, ir.BlockWebPost, ir.BlockWebPut, ir.BlockWebDelete:
		g.imports["net/http"] = true
		g.imports["io/ioutil"] = true
	case ir.BlockWebFetch:
		g.imports["net/http"] = true
		g.imports["io/ioutil"] = true
	case ir.BlockFuncDefine:
		g.imports["fmt"] = true
	case ir.BlockWebRouteGet, ir.BlockWebRoutePost, ir.BlockWebRoutePut, ir.BlockWebRouteDelete:
		g.imports["net/http"] = true
		g.imports["encoding/json"] = true
	case ir.BlockWebSendJSON:
		g.imports["encoding/json"] = true
	case ir.BlockWebReadJSON:
		g.imports["encoding/json"] = true
	case ir.BlockWebStartServer:
		g.imports["net/http"] = true
		g.imports["log"] = true
	case ir.BlockWebServeStatic:
		g.imports["net/http"] = true
	case ir.BlockWebCORS:
		g.imports["net/http"] = true
	case ir.BlockWebDBQuery:
		g.imports["database/sql"] = true
	case ir.BlockWebSocket:
		g.imports["net/http"] = true
		g.imports["log"] = true

	case ir.BlockStringContains, ir.BlockStringReplace, ir.BlockStringSplit,
		ir.BlockStringJoin, ir.BlockStringUpper, ir.BlockStringLower,
		ir.BlockStringTrim, ir.BlockStringIndex:
		g.imports["strings"] = true

	case ir.BlockOSGetenv, ir.BlockOSSetenv, ir.BlockOSExit,
		ir.BlockOSFileRead, ir.BlockOSFileWrite, ir.BlockOSFileDel, ir.BlockOSMkdir:
		g.imports["os"] = true

	case ir.BlockConvIntToString, ir.BlockConvStringToInt, ir.BlockConvStringToBool:
		g.imports["strconv"] = true

	case ir.BlockTimeNow, ir.BlockTimeUnix, ir.BlockTimeFormat:
		g.imports["time"] = true

	case ir.BlockLogDebug, ir.BlockLogInfo, ir.BlockLogWarn, ir.BlockLogError:
		g.imports["log"] = true

	case ir.BlockSortList, ir.BlockSortListReverse:
		g.imports["sort"] = true

	case ir.BlockErrorNew:
		g.imports["errors"] = true

	case ir.BlockListNew, ir.BlockListPush, ir.BlockListPop,
		ir.BlockListFront, ir.BlockListBack:
		g.imports["container/list"] = true

	case ir.BlockSyncMutexNew, ir.BlockSyncMutexLock, ir.BlockSyncMutexUnlock,
		ir.BlockSyncWgNew, ir.BlockSyncWgAdd, ir.BlockSyncWgDone, ir.BlockSyncWgWait:
		g.imports["sync"] = true
	}
}

func (g *Generator) findHatBlock() *ir.Block {
	for _, b := range g.program.Blocks {
		switch b.Type {
		case ir.BlockEventProgramStart, ir.BlockEventKeyPressed,
			ir.BlockEventButtonClick, ir.BlockEventTimerTrigger,
			ir.BlockEventWebhook:
			return b
		}
	}
	return nil
}

func (g *Generator) generateBlockChain(b *ir.Block) {
	for b != nil {
		if g.generated[b.ID] {
			b = g.program.FindBlock(b.Next)
			continue
		}
		g.generateBlock(b)
		b = g.program.FindBlock(b.Next)
	}
}

func (g *Generator) generateBlock(b *ir.Block) {
	g.generated[b.ID] = true
	switch b.Type {
	case ir.BlockEventProgramStart, ir.BlockEventKeyPressed,
		ir.BlockEventButtonClick, ir.BlockEventTimerTrigger,
		ir.BlockEventWebhook:
		g.generateBlockChain(g.getNextBlock(b.Next))

	case ir.BlockVarSet:
		name, _ := b.Params["var"].(string)
		val := b.Params["value"]
		g.writeLine(fmt.Sprintf("%s = %s", name, g.renderValue(val)))
		g.vars[name] = true

	case ir.BlockVarChange:
		name, _ := b.Params["var"].(string)
		amount := b.Params["amount"]
		g.writeLine(fmt.Sprintf("%s += %s", name, g.renderValue(amount)))
		g.vars[name] = true

	case ir.BlockVarGet:
		name, _ := b.Params["var"].(string)
		g.writeLine(fmt.Sprintf("// get %s", name))

	case ir.BlockControlIf:
		cond := g.renderValue(b.Params["condition"])
		g.writeLine(fmt.Sprintf("if %s {", cond))
		g.indent++
		g.generateBlockChain(g.getNextBlock(b.Next))
		g.indent--
		g.writeLine("}")

	case ir.BlockControlIfElse:
		cond := g.renderValue(b.Params["condition"])
		g.writeLine(fmt.Sprintf("if %s {", cond))
		g.indent++
		g.generateBlockChain(g.getNextBlock(b.Next))
		g.indent--
		g.writeLine("} else {")
		g.indent++
		g.indent--
		g.writeLine("}")

	case ir.BlockControlRepeat:
		count := b.Params["count"]
		countStr := g.renderValue(count)
		g.writeLine(fmt.Sprintf("for i := 0; i < %s; i++ {", countStr))
		g.indent++
		g.generateBlockChain(g.getNextBlock(b.Next))
		g.indent--
		g.writeLine("}")

	case ir.BlockControlForever:
		g.writeLine("for {")
		g.indent++
		g.generateBlockChain(g.getNextBlock(b.Next))
		g.indent--
		g.writeLine("}")

	case ir.BlockControlWhile:
		cond := g.renderValue(b.Params["condition"])
		g.writeLine(fmt.Sprintf("for %s {", cond))
		g.indent++
		g.generateBlockChain(g.getNextBlock(b.Next))
		g.indent--
		g.writeLine("}")

	case ir.BlockControlForEach:
		item, _ := b.Params["item"].(string)
		list, _ := b.Params["list"].(string)
		g.writeLine(fmt.Sprintf("for _, %s := range %s {", item, list))
		g.indent++
		g.generateBlockChain(g.getNextBlock(b.Next))
		g.indent--
		g.writeLine("}")

	case ir.BlockControlWait:
		secs := b.Params["seconds"]
		g.writeLine(fmt.Sprintf("time.Sleep(%s * time.Second)", g.renderValue(secs)))

	case ir.BlockControlStop:
		g.writeLine("return")

	case ir.BlockIOPrint:
		msg := b.Params["message"]
		msgStr := g.renderValue(msg)
		g.writeLine(fmt.Sprintf("fmt.Println(%s)", msgStr))

	case ir.BlockIOPrintVariable:
		varName, _ := b.Params["var"].(string)
		g.writeLine(fmt.Sprintf("fmt.Println(%s)", varName))

	case ir.BlockDataAddItem:
		item := b.Params["item"]
		list, _ := b.Params["list"].(string)
		g.writeLine(fmt.Sprintf("%s = append(%s, %s)", list, list, g.renderValue(item)))

	case ir.BlockDataDeleteItem:
		list, _ := b.Params["list"].(string)
		g.writeLine(fmt.Sprintf("if len(%s) > 0 { %s = %s[:len(%s)-1] }", list, list, list, list))

	case ir.BlockFuncCall:
		name, _ := b.Params["name"].(string)
		g.writeLine(fmt.Sprintf("%s()", name))

	case ir.BlockFuncReturn:
		val := b.Params["value"]
		g.writeLine(fmt.Sprintf("return %s", g.renderValue(val)))

	case ir.BlockMathRandom:
		min := b.Params["min"]
		max := b.Params["max"]
		minStr := g.renderValue(min)
		maxStr := g.renderValue(max)
		g.writeLine(fmt.Sprintf("rand.Intn(%s-%s+1) + %s", maxStr, minStr, minStr))

	case ir.BlockWebGet:
		url, _ := b.Params["url"].(string)
		g.writeLine(fmt.Sprintf(`resp, err := http.Get("%s")`, url))
		g.writeLine("if err != nil {")
		g.indent++
		g.writeLine(`fmt.Println("Error:", err)`)
		g.indent--
		g.writeLine("}")
		g.writeLine("if resp != nil {")
		g.indent++
		g.writeLine("defer resp.Body.Close()")
		g.writeLine("body, _ := ioutil.ReadAll(resp.Body)")
		g.writeLine(`fmt.Println("Response:", string(body))`)
		g.indent--
		g.writeLine("}")

	case ir.BlockFuncDefine:
		g.indent--
		g.indent--
		name, _ := b.Params["name"].(string)
		paramsStr, _ := b.Params["params"].(string)
		params := ""
		if paramsStr != "" {
			pList := strings.Split(paramsStr, ",")
			var goParams []string
			for _, p := range pList {
				p = strings.TrimSpace(p)
				if p != "" {
					goParams = append(goParams, fmt.Sprintf("%s int", p))
				}
			}
			params = strings.Join(goParams, ", ")
		}
		g.writeLine("")
		g.writeLine(fmt.Sprintf("func %s(%s) {", name, params))
		g.indent++
		g.indent++

	case ir.BlockWebRouteGet, ir.BlockWebRoutePost, ir.BlockWebRoutePut, ir.BlockWebRouteDelete:
		g.writeLine(fmt.Sprintf("// route block: handled by project generator"))

	case ir.BlockWebSendJSON:
		data, _ := b.Params["data"].(string)
		if data == "" {
			data = `map[string]string{"status": "ok"}`
		}
		if strings.HasPrefix(data, "{") || strings.HasPrefix(data, "[") {
			g.writeLine(fmt.Sprintf("json.NewEncoder(w).Encode(%s)", data))
		} else {
			g.writeLine(fmt.Sprintf("json.NewEncoder(w).Encode(%s)", data))
		}

	case ir.BlockWebReadJSON:
		varName, _ := b.Params["variable"].(string)
		if varName == "" {
			varName = "data"
		}
		g.writeLine(fmt.Sprintf("var %s interface{}", varName))
		g.writeLine(fmt.Sprintf("if err := json.NewDecoder(r.Body).Decode(&%s); err != nil {", varName))
		g.indent++
		g.writeLine(`http.Error(w, "Bad request", http.StatusBadRequest)`)
		g.writeLine("return")
		g.indent--
		g.writeLine("}")

	case ir.BlockWebQueryParam:
		name, _ := b.Params["name"].(string)
		varName, _ := b.Params["variable"].(string)
		if varName == "" {
			varName = name
		}
		g.writeLine(fmt.Sprintf("%s := r.URL.Query().Get(\"%s\")", varName, name))

	case ir.BlockWebSetStatus:
		if code, ok := b.Params["code"].(float64); ok {
			g.writeLine(fmt.Sprintf("w.WriteHeader(%d)", int(code)))
		}

	case ir.BlockWebSetHeader:
		name, _ := b.Params["name"].(string)
		val, _ := b.Params["value"].(string)
		g.writeLine(fmt.Sprintf("w.Header().Set(\"%s\", \"%s\")", name, val))

	case ir.BlockWebStartServer:
		port := 8080
		if p, ok := b.Params["port"].(float64); ok {
			port = int(p)
		}
		g.writeLine(`port := os.Getenv("PORT")`)
		g.writeLine(`if port == "" {`)
		g.indent++
		g.writeLine(fmt.Sprintf(`port = "%d"`, port))
		g.indent--
		g.writeLine(`}`)
		g.writeLine(`log.Printf("Starting server on :%%s", port)`)
		g.writeLine(`log.Fatal(http.ListenAndServe(":"+port, nil))`)

	case ir.BlockWebServeStatic:
		dir, _ := b.Params["dir"].(string)
		path, _ := b.Params["path"].(string)
		if dir == "" {
			dir = "."
		}
		if path == "" {
			path = "/static/"
		}
		g.writeLine(fmt.Sprintf(`http.Handle("%s", http.StripPrefix("%s", http.FileServer(http.Dir("%s"))))`,
			path, path, dir))

	case ir.BlockWebCORS:
		g.writeLine("w.Header().Set(\"Access-Control-Allow-Origin\", \"*\")")
		g.writeLine("w.Header().Set(\"Access-Control-Allow-Methods\", \"GET, POST, PUT, DELETE, OPTIONS\")")
		g.writeLine("w.Header().Set(\"Access-Control-Allow-Headers\", \"Content-Type, Authorization\")")

	case ir.BlockWebDBQuery:
		sql, _ := b.Params["sql"].(string)
		g.writeLine(fmt.Sprintf("// DB query: %s", sql))
		g.writeLine(`rows, err := db.Query("` + sql + `")`)
		g.writeLine("if err != nil {")
		g.indent++
		g.writeLine(`log.Printf("query error: %%v", err)`)
		g.indent--
		g.writeLine("}")
		g.writeLine("defer rows.Close()")

	case ir.BlockWebSocket:
		path, _ := b.Params["path"].(string)
		g.writeLine(fmt.Sprintf(`http.HandleFunc("%s", func(w http.ResponseWriter, r *http.Request) {`, path))
		g.indent++
		g.writeLine(`log.Println("WebSocket connection")`)
		g.indent--
		g.writeLine(`})`)

	case ir.BlockWebPut:
		url, _ := b.Params["url"].(string)
		g.writeLine(fmt.Sprintf(`req, _ := http.NewRequest("PUT", "%s", nil)`, url))
		g.writeLine("resp, err := http.DefaultClient.Do(req)")
		g.writeLine("if err != nil {")
		g.indent++
		g.writeLine(`fmt.Println("Error:", err)`)
		g.indent--
		g.writeLine("}")
		g.writeLine("if resp != nil {")
		g.indent++
		g.writeLine("defer resp.Body.Close()")
		g.indent--
		g.writeLine("}")

	case ir.BlockWebDelete:
		url, _ := b.Params["url"].(string)
		g.writeLine(fmt.Sprintf(`req, _ := http.NewRequest("DELETE", "%s", nil)`, url))
		g.writeLine("resp, err := http.DefaultClient.Do(req)")
		g.writeLine("if err != nil {")
		g.indent++
		g.writeLine(`fmt.Println("Error:", err)`)
		g.indent--
		g.writeLine("}")
		g.writeLine("if resp != nil {")
		g.indent++
		g.writeLine("defer resp.Body.Close()")
		g.indent--
		g.writeLine("}")

	case ir.BlockStringLength:
		str := g.renderValue(b.Params["str"])
		g.writeLine(fmt.Sprintf("len(%s)", str))

	case ir.BlockStringContains:
		str := g.renderValue(b.Params["str"])
		sub := g.renderValue(b.Params["substr"])
		g.writeLine(fmt.Sprintf("strings.Contains(%s, %s)", str, sub))

	case ir.BlockStringReplace:
		str := g.renderValue(b.Params["str"])
		old := g.renderValue(b.Params["old"])
		neu := g.renderValue(b.Params["new"])
		g.writeLine(fmt.Sprintf("strings.Replace(%s, %s, %s, -1)", str, old, neu))

	case ir.BlockStringSplit:
		str := g.renderValue(b.Params["str"])
		del := g.renderValue(b.Params["delimiter"])
		g.writeLine(fmt.Sprintf("strings.Split(%s, %s)", str, del))

	case ir.BlockStringJoin:
		list := g.renderValue(b.Params["list"])
		del := g.renderValue(b.Params["delimiter"])
		g.writeLine(fmt.Sprintf("strings.Join(%s, %s)", list, del))

	case ir.BlockStringUpper:
		str := g.renderValue(b.Params["str"])
		g.writeLine(fmt.Sprintf("strings.ToUpper(%s)", str))

	case ir.BlockStringLower:
		str := g.renderValue(b.Params["str"])
		g.writeLine(fmt.Sprintf("strings.ToLower(%s)", str))

	case ir.BlockStringTrim:
		str := g.renderValue(b.Params["str"])
		g.writeLine(fmt.Sprintf("strings.TrimSpace(%s)", str))

	case ir.BlockStringSubstring:
		str := g.renderValue(b.Params["str"])
		start := g.renderValue(b.Params["start"])
		end := g.renderValue(b.Params["end"])
		g.writeLine(fmt.Sprintf("%s[%s:%s]", str, start, end))

	case ir.BlockStringIndex:
		str := g.renderValue(b.Params["str"])
		sub := g.renderValue(b.Params["substr"])
		g.writeLine(fmt.Sprintf("strings.Index(%s, %s)", str, sub))

	case ir.BlockOSGetenv:
		name := g.renderValue(b.Params["name"])
		g.writeLine(fmt.Sprintf("os.Getenv(%s)", name))

	case ir.BlockOSSetenv:
		name := g.renderValue(b.Params["name"])
		val := g.renderValue(b.Params["value"])
		g.writeLine(fmt.Sprintf("os.Setenv(%s, %s)", name, val))

	case ir.BlockOSArgs:
		g.writeLine("os.Args")

	case ir.BlockOSExit:
		code := g.renderValue(b.Params["code"])
		g.writeLine(fmt.Sprintf("os.Exit(%s)", code))

	case ir.BlockOSFileRead:
		path := g.renderValue(b.Params["path"])
		g.writeLine(fmt.Sprintf("os.ReadFile(%s)", path))

	case ir.BlockOSFileWrite:
		content := g.renderValue(b.Params["content"])
		path := g.renderValue(b.Params["path"])
		g.writeLine(fmt.Sprintf("os.WriteFile(%s, []byte(%s), 0644)", path, content))

	case ir.BlockOSFileDel:
		path := g.renderValue(b.Params["path"])
		g.writeLine(fmt.Sprintf("os.Remove(%s)", path))

	case ir.BlockOSMkdir:
		path := g.renderValue(b.Params["path"])
		g.writeLine(fmt.Sprintf("os.MkdirAll(%s, 0755)", path))

	case ir.BlockConvIntToString:
		val := g.renderValue(b.Params["value"])
		g.writeLine(fmt.Sprintf("strconv.Itoa(%s)", val))

	case ir.BlockConvStringToInt:
		val := g.renderValue(b.Params["value"])
		g.writeLine(fmt.Sprintf("strconv.Atoi(%s)", val))

	case ir.BlockConvFloatToInt:
		val := g.renderValue(b.Params["value"])
		g.writeLine(fmt.Sprintf("int(%s)", val))

	case ir.BlockConvStringToBool:
		val := g.renderValue(b.Params["value"])
		g.writeLine(fmt.Sprintf("strconv.ParseBool(%s)", val))

	case ir.BlockTimeNow:
		g.writeLine("time.Now().String()")

	case ir.BlockTimeUnix:
		g.writeLine("time.Now().Unix()")

	case ir.BlockTimeFormat:
		t := g.renderValue(b.Params["time"])
		f := g.renderValue(b.Params["format"])
		g.writeLine(fmt.Sprintf("time.Now().Format(%s)", f))
		g.writeLine(fmt.Sprintf("_ = %s", t))

	case ir.BlockLogDebug:
		msg := g.renderValue(b.Params["message"])
		g.writeLine(fmt.Sprintf("log.Printf(\"DEBUG: %%v\", %s)", msg))

	case ir.BlockLogInfo:
		msg := g.renderValue(b.Params["message"])
		g.writeLine(fmt.Sprintf("log.Printf(\"INFO: %%v\", %s)", msg))

	case ir.BlockLogWarn:
		msg := g.renderValue(b.Params["message"])
		g.writeLine(fmt.Sprintf("log.Printf(\"WARN: %%v\", %s)", msg))

	case ir.BlockLogError:
		msg := g.renderValue(b.Params["message"])
		g.writeLine(fmt.Sprintf("log.Printf(\"ERROR: %%v\", %s)", msg))

	case ir.BlockSortList:
		list, _ := b.Params["list"].(string)
		g.writeLine(fmt.Sprintf("sort.Slice(%s, func(i, j int) bool { return %s[i] < %s[j] })", list, list, list))

	case ir.BlockSortListReverse:
		list, _ := b.Params["list"].(string)
		g.writeLine(fmt.Sprintf("sort.Slice(%s, func(i, j int) bool { return %s[i] > %s[j] })", list, list, list))

	case ir.BlockErrorNew:
		msg := g.renderValue(b.Params["message"])
		g.writeLine(fmt.Sprintf("errors.New(%s)", msg))

	case ir.BlockErrorCheck:
		if b.Params["err"] != nil {
			g.writeLine("if err != nil {")
			g.indent++
			g.writeLine("// error occurred")
			g.indent--
			g.writeLine("}")
		}

	case ir.BlockListNew:
		g.writeLine("// list: container/list.New()")

	case ir.BlockListPop:
		list, _ := b.Params["list"].(string)
		g.writeLine(fmt.Sprintf("func() interface{} { e := %s.Back(); if e == nil { return nil }; %s.Remove(e); return e.Value }()", list, list))

	case ir.BlockListFront:
		list, _ := b.Params["list"].(string)
		g.writeLine(fmt.Sprintf("%s.Front().Value", list))

	case ir.BlockListBack:
		list, _ := b.Params["list"].(string)
		g.writeLine(fmt.Sprintf("%s.Back().Value", list))

	case ir.BlockSyncMutexNew:
		g.writeLine("&sync.Mutex{}")

	case ir.BlockSyncMutexLock:
		mutex, _ := b.Params["mutex"].(string)
		g.writeLine(fmt.Sprintf("%s.Lock()", mutex))

	case ir.BlockSyncMutexUnlock:
		mutex, _ := b.Params["mutex"].(string)
		g.writeLine(fmt.Sprintf("%s.Unlock()", mutex))

	case ir.BlockSyncWgNew:
		g.writeLine("&sync.WaitGroup{}")

	case ir.BlockSyncWgAdd:
		wg, _ := b.Params["wg"].(string)
		delta := g.renderValue(b.Params["delta"])
		g.writeLine(fmt.Sprintf("%s.Add(%s)", wg, delta))

	case ir.BlockSyncWgDone:
		wg, _ := b.Params["wg"].(string)
		g.writeLine(fmt.Sprintf("%s.Done()", wg))

	case ir.BlockSyncWgWait:
		wg, _ := b.Params["wg"].(string)
		g.writeLine(fmt.Sprintf("%s.Wait()", wg))

	default:
		g.writeLine(fmt.Sprintf("// custom block: %s", b.Type))
		for name, val := range b.Params {
			g.writeLine(fmt.Sprintf("_ = %s", g.renderValue(val)))
			g.vars[name] = true
		}
	}
}

func (g *Generator) getNextBlock(nextID string) *ir.Block {
	if nextID == "" {
		return nil
	}
	return g.program.FindBlock(nextID)
}

func (g *Generator) renderValue(val interface{}) string {
	if val == nil {
		return "0"
	}

	switch v := val.(type) {
	case float64:
		if v == float64(int64(v)) {
			return fmt.Sprintf("%d", int64(v))
		}
		return fmt.Sprintf("%f", v)
	case string:
		return fmt.Sprintf(`"%s"`, v)
	case bool:
		if v {
			return "true"
		}
		return "false"
	case map[string]interface{}:
		return g.renderValueMap(v)
	case *ir.Value:
		return g.renderIRValue(v)
	default:
		return fmt.Sprintf("%v", val)
	}
}

func (g *Generator) renderIRValue(v *ir.Value) string {
	if v == nil {
		return "0"
	}
	switch v.Type {
	case ir.ValueNumber:
		if n, ok := v.Value.(float64); ok {
			return g.renderValue(n)
		}
		return "0"
	case ir.ValueString:
		if s, ok := v.Value.(string); ok {
			return g.renderValue(s)
		}
		return `""`
	case ir.ValueBool:
		if b, ok := v.Value.(bool); ok {
			return g.renderValue(b)
		}
		return "false"
	case ir.ValueVar:
		return v.Name
	case ir.ValueBinary:
		op := v.Op
		left := g.renderValueMapValue(v.Left)
		right := g.renderValueMapValue(v.Right)
		switch op {
		case "+":
			return fmt.Sprintf("(%s + %s)", left, right)
		case "-":
			return fmt.Sprintf("(%s - %s)", left, right)
		case "*", "×":
			return fmt.Sprintf("(%s * %s)", left, right)
		case "/", "÷":
			return fmt.Sprintf("(%s / %s)", left, right)
		case "=", "==":
			return fmt.Sprintf("(%s == %s)", left, right)
		case ">":
			return fmt.Sprintf("(%s > %s)", left, right)
		case "<":
			return fmt.Sprintf("(%s < %s)", left, right)
		case ">=":
			return fmt.Sprintf("(%s >= %s)", left, right)
		case "<=":
			return fmt.Sprintf("(%s <= %s)", left, right)
		default:
			return fmt.Sprintf("(%s %s %s)", left, op, right)
		}
	case "func_call_value":
		return fmt.Sprintf("%s()", v.Name)
	default:
		return "0"
	}
}

func (g *Generator) renderValueMap(m map[string]interface{}) string {
	if m == nil {
		return "0"
	}

	t, _ := m["type"].(string)
	switch t {
	case "number":
		if n, ok := m["value"].(float64); ok {
			return g.renderValue(n)
		}
		return "0"
	case "string":
		if s, ok := m["value"].(string); ok {
			return g.renderValue(s)
		}
		return `""`
	case "bool":
		if b, ok := m["value"].(bool); ok {
			return g.renderValue(b)
		}
		return "false"
	case "var":
		name, _ := m["name"].(string)
		return name
	case "binary_op":
		op, _ := m["op"].(string)
		left := g.renderValueMapValue(m["left"])
		right := g.renderValueMapValue(m["right"])
		switch op {
		case "+":
			return fmt.Sprintf("(%s + %s)", left, right)
		case "-":
			return fmt.Sprintf("(%s - %s)", left, right)
		case "*", "×":
			return fmt.Sprintf("(%s * %s)", left, right)
		case "/", "÷":
			return fmt.Sprintf("(%s / %s)", left, right)
		case "=", "==":
			return fmt.Sprintf("(%s == %s)", left, right)
		case ">":
			return fmt.Sprintf("(%s > %s)", left, right)
		case "<":
			return fmt.Sprintf("(%s < %s)", left, right)
		case ">=":
			return fmt.Sprintf("(%s >= %s)", left, right)
		case "<=":
			return fmt.Sprintf("(%s <= %s)", left, right)
		default:
			return fmt.Sprintf("(%s %s %s)", left, op, right)
		}
	case "func_call_value":
		name, _ := m["name"].(string)
		return fmt.Sprintf("%s()", name)
	default:
		return "0"
	}
}

func (g *Generator) renderValueMapValue(val interface{}) string {
	if val == nil {
		return "0"
	}
	switch v := val.(type) {
	case float64:
		return g.renderValue(v)
	case string:
		return g.renderValue(v)
	case map[string]interface{}:
		return g.renderValueMap(v)
	case *ir.Value:
		return g.renderIRValue(v)
	default:
		return fmt.Sprintf("%v", val)
	}
}

func (g *Generator) writeLine(s string) {
	g.sb.WriteString(strings.Repeat("\t", g.indent))
	g.sb.WriteString(s)
	g.sb.WriteString("\n")
}
