package tui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/codestry/codestry/blocks"
	"github.com/codestry/codestry/codegen"
	"github.com/codestry/codestry/engine"
	"github.com/codestry/codestry/formatter"
	"github.com/codestry/codestry/importer"
	"github.com/codestry/codestry/ir"
	"github.com/codestry/codestry/typeinfer"
)

type blockConfig struct {
	Type   string            `json:"type"`
	Label  string            `json:"label"`
	Params []paramConfig     `json:"params"`
	Shape  string            `json:"shape,omitempty"`
}

type paramConfig struct {
	Name     string      `json:"name"`
	Type     string      `json:"type"`
	Default  interface{} `json:"default,omitempty"`
	Required bool        `json:"required,omitempty"`
}

type App struct {
	prog         *ir.Program
	exec         *engine.Executor
	console      *PreviewPanel
	canvas       *Canvas
	blockCounter int
	sel          string
	speed        float64
	running      bool
	errMsg       string
	mode         string
	showPalette  bool
	inspectMode  bool
	w, h         int

	paletteItems  []paletteEntry
	paletteInput string
	lastValidate  *engine.ValidationResult
	lastCompile   *formatter.CompileResult

	scroll int
}

type paletteEntry struct {
	idx  int
	cat  ir.Category
	info blocks.BlockInfo
}

func NewApp() *App {
	prog := ir.NewProgram("untitled")
	canvas := NewCanvas()
	console := NewPreviewPanel()
	exec := engine.New(prog)

	a := &App{
		prog:    prog,
		exec:    exec,
		console: console,
		canvas:  canvas,
		speed:   5,
	}

	exec.OnDone(func() { a.running = false })

	loadCustomBlocks("blocks")
	a.refreshPalette()

	return a
}

func loadCustomBlocks(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		var cfg blockConfig
		if err := json.Unmarshal(data, &cfg); err != nil {
			continue
		}
		if cfg.Type == "" || cfg.Label == "" {
			continue
		}
		info := blocks.BlockInfo{
			Type:       ir.BlockType(cfg.Type),
			Label:      cfg.Label,
			Category:   ir.Category("custom"),
			Color:      "#AAAAAA",
			ParamSlots: make([]blocks.ParamSlot, len(cfg.Params)),
			Shape:      cfg.Shape,
		}
		for i, p := range cfg.Params {
			ptype := p.Type
			switch ptype {
			case "num", "number", "int", "float":
				ptype = "number"
			case "str", "string":
				ptype = "string"
			case "bool", "boolean":
				ptype = "bool"
			case "any":
				ptype = "any"
			default:
				ptype = "string"
			}
			def := p.Default
			if def == nil {
				switch ptype {
				case "number":
					def = float64(0)
				case "bool":
					def = false
				default:
					def = ""
				}
			}
			info.ParamSlots[i] = blocks.ParamSlot{
				Name:     p.Name,
				Type:     ptype,
				Label:    p.Name,
				Default:  def,
				Required: p.Required,
			}
		}
		blocks.RegisterCustomBlock(info)
	}
}

func (a *App) refreshPalette() {
	a.paletteItems = nil
	idx := 1
	for _, cat := range blocks.PaletteWithCustom() {
		for _, b := range cat.Blocks {
			a.paletteItems = append(a.paletteItems, paletteEntry{idx: idx, cat: cat.Category, info: b})
			idx++
		}
	}
}

func (a *App) Run() {
	EnableRawMode()
	HideCursor()
	defer ShowCursor()
	defer DisableRawMode()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	go func() { <-sig; DisableRawMode(); ShowCursor(); os.Exit(0) }()

	a.w, a.h = GetTermSize()
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()

	a.render()
	for {
		select {
		case <-tick.C:
			if a.running || a.exec.CurrentBlockID() != "" {
				a.syncHighlight()
				a.render()
			}
		default:
		}
		key, ok := ReadKey()
		if !ok {
			time.Sleep(10 * time.Millisecond)
			continue
		}
		if !a.handleKey(key) {
			break
		}
		a.render()
	}
}

func (a *App) syncHighlight() {
	if !a.exec.Running {
		return
	}
	hl := a.exec.CurrentBlockID()
	if hl != "" {
		a.canvas.ClearHighlight()
		a.canvas.HighlightBlock(hl)
	}
	echo := a.exec.ConsoleText()
	if echo != "" {
		for _, line := range strings.Split(echo, "\n") {
			if line != "" {
				a.console.Log(line)
			}
		}
	}
}

func (a *App) handleKey(key string) bool {
	switch key {
	case "q", "ctrl+c":
		return false

	case "s":
		a.exec.Stop()
		a.running = false

	case "R":
		a.exec.Reset()
		a.console.ClearLog()
		a.canvas.ClearHighlight()
		a.running = false
		a.errMsg = ""
		a.lastValidate = nil
		a.lastCompile = nil
		a.scroll = 0

	case "enter":
		if a.showPalette {
			if n, err := strconv.Atoi(a.paletteInput); err == nil && n >= 1 && n <= len(a.paletteItems) {
				a.addBlockFromPalette(n - 1)
			}
			a.paletteInput = ""
			a.showPalette = false
			return true
		}
		if a.inspectMode {
			if a.sel != "" {
				a.editBlock(a.sel)
			}
			return true
		}
		if a.running {
			go a.exec.Step()
		} else {
			// Clear console and reset state
			a.exec.Reset()
			a.console.ClearLog()
			a.exec.Start()
			a.running = a.exec.Running
		}

	case "+", "=":
		if a.speed < 10 {
			a.speed++
			a.exec.SetSpeed(a.speed)
		}
	case "-", "_":
		if a.speed > 1 {
			a.speed--
			a.exec.SetSpeed(a.speed)
		}

	case "up":
		if a.showPalette {
			a.scroll--
			if a.scroll < 0 {
				a.scroll = 0
			}
		} else {
			a.selectNext(-1)
		}
		return true

	case "down":
		if a.showPalette {
			a.scroll++
		} else {
			a.selectNext(1)
		}
		return true

	case "backspace", "delete":
		if a.showPalette {
			if len(a.paletteInput) > 0 {
				a.paletteInput = a.paletteInput[:len(a.paletteInput)-1]
			}
			return true
		}
		a.deleteSelected()

	case "e", "E":
		a.showCode()
		return true

	case "g", "G":
		a.importGoFile()
		return true

	case "p", "P":
		a.showPalette = !a.showPalette
		if a.showPalette {
			a.paletteInput = ""
			a.scroll = 0
		}
		return true

	case "l", "L":
		loadCustomBlocks("blocks")
		a.refreshPalette()
		a.errMsg = "reloaded custom blocks from blocks/"
		return true

	case "o", "O":
		a.importFile()
		return true

	case "i", "I":
		if a.showPalette {
			return true
		}
		a.inspectMode = !a.inspectMode
		if a.inspectMode {
			a.scroll = 0
		}
		if a.inspectMode && a.sel == "" && len(a.canvas.order) > 0 {
			a.sel = a.canvas.order[0]
			a.canvas.SelectBlock(a.sel)
		}
		return true

	case "escape":
		if a.inspectMode {
			a.inspectMode = false
			return true
		}
		if a.showPalette {
			a.showPalette = false
			a.paletteInput = ""
			return true
		}

	case "pageup":
		a.scroll -= a.h / 2
		if a.scroll < 0 {
			a.scroll = 0
		}
		return true

	case "pagedown":
		a.scroll += a.h / 2
		return true

	case "home":
		a.scroll = 0
		return true

	case "end":
		a.scroll = 999999
		return true

	default:
		if a.showPalette {
			// only digits reach here (enter/backspace/escape handled above)
			if n, err := strconv.Atoi(key); err == nil && n >= 0 && n <= 9 {
				a.paletteInput += key
			} else {
				a.showPalette = false
				a.paletteInput = ""
			}
			return true
		}
	}

	return true
}


func (a *App) addBlockFromPalette(idx int) {
	entry := a.paletteItems[idx]
	a.blockCounter++
	id := fmt.Sprintf("b%d", a.blockCounter)
	b := ir.NewBlock(id, entry.info.Type, 2, 2+(a.blockCounter*2))
	for _, slot := range entry.info.ParamSlots {
		if slot.Default != nil {
			b.Params[slot.Name] = slot.Default
		} else if slot.Type == "string" {
			b.Params[slot.Name] = slot.Name
		} else if slot.Type == "number" {
			b.Params[slot.Name] = float64(0)
		} else if slot.Type == "bool" {
			b.Params[slot.Name] = false
		} else if slot.Type == "any" {
			b.Params[slot.Name] = ""
		} else {
			b.Params[slot.Name] = fmt.Sprintf("[%s]", slot.Name)
		}
	}
	a.prog.AddBlock(b)
	a.canvas.AddBlock(b)
	a.canvas.SelectBlock(id)
	a.sel = id
}

func (a *App) selectNext(dir int) {
	if len(a.canvas.order) == 0 {
		return
	}
	idx := -1
	for i, id := range a.canvas.order {
		if id == a.sel {
			idx = i
			break
		}
	}
	if idx == -1 {
		a.sel = a.canvas.order[0]
	} else {
		nidx := (idx + dir + len(a.canvas.order)) % len(a.canvas.order)
		a.sel = a.canvas.order[nidx]
	}
	a.canvas.SelectBlock(a.sel)
}

func (a *App) deleteSelected() {
	if a.sel == "" {
		return
	}
	a.canvas.RemoveBlock(a.sel)
	var kept []*ir.Block
	for _, b := range a.prog.Blocks {
		if b.ID != a.sel {
			kept = append(kept, b)
		}
	}
	a.prog.Blocks = kept
	if len(a.canvas.order) > 0 {
		a.sel = a.canvas.order[0]
		a.canvas.SelectBlock(a.sel)
	} else {
		a.sel = ""
	}
}

func (a *App) editBlock(id string) {
	block := a.prog.FindBlock(id)
	if block == nil {
		return
	}
	info := blocks.FindBlockInfo(block.Type)
	if info == nil || len(info.ParamSlots) == 0 {
		a.errMsg = "this block has no editable fields"
		return
	}

	if block.Type == ir.BlockEventKeyPressed {
		a.editKeyCapture(block, info)
		return
	}

	DisableRawMode()
	ShowCursor()

	fmt.Println(SetBold() + "Editing block: " + info.Label + ResetStyle())
	fmt.Println()

	for _, slot := range info.ParamSlots {
		cur := block.Params[slot.Name]
		prompt := fmt.Sprintf("  %s [%s", slot.Name, slot.Type)
		if cur != nil {
			prompt += fmt.Sprintf(": %v", cur)
		}
		prompt += "]: "

		val, ok := ReadLine(prompt)
		if !ok {
			fmt.Println(SetDim() + "  (cancelled)" + ResetStyle())
			EnableRawMode()
			HideCursor()
			return
		}
		if val == "" && cur != nil {
			continue
		}
		parsed := a.parseParamValue(val, slot.Type, slot.Name)
		if parsed != nil {
			block.Params[slot.Name] = parsed
		}
	}

	fmt.Println(SetFG(2) + "  ✓ updated" + ResetStyle())
	fmt.Println()

	EnableRawMode()
	HideCursor()

	fmt.Println(SetDim() + "Press any key to continue..." + ResetStyle())
	for {
		k, ok := ReadKey()
		if ok && k != "" {
			break
		}
	}
	a.w, a.h = GetTermSize()
}



func (a *App) editKeyCapture(block *ir.Block, info *blocks.BlockInfo) {
	fmt.Print("\r\n" + SetBold() + "Editing block: " + info.Label + ResetStyle() + "\r\n")
	fmt.Print("\r\n")

	cur := "space"
	if block.Params["key"] != nil {
		cur = fmt.Sprintf("%v", block.Params["key"])
	}
	fmt.Print("  Current: " + SetBold() + cur + ResetStyle() + "\r\n")
	fmt.Print("  " + SetDim() + "Press the key to bind..." + ResetStyle())

	for {
		k, ok := ReadKey()
		if ok && k != "" {
			block.Params["key"] = k
			fmt.Print("\r  " + SetFG(2) + "✓ bound to: " + SetBold() + k + ResetStyle() + "\r\n")
			break
		}
	}

	fmt.Print("\r\n")
	fmt.Print(SetDim() + "Press any key to continue..." + ResetStyle())
	for {
		k, ok := ReadKey()
		if ok && k != "" {
			break
		}
	}
	a.w, a.h = GetTermSize()
}

func (a *App) parseParamValue(s string, t string, slotName string) interface{} {
	if s == "" {
		return nil
	}

	switch t {
	case "number":
		f, err := strconv.ParseFloat(s, 64)
		if err == nil {
			return ir.NumberValue(f)
		}
		return ir.NumberValue(0)
	case "bool":
		b, err := strconv.ParseBool(s)
		if err == nil {
			return ir.BoolValue(b)
		}
		return ir.BoolValue(false)
	case "string":
		return s
	default:
		if slotName != "var" && slotName != "name" && slotName != "list" && slotName != "variable" {
			if f, err := strconv.ParseFloat(s, 64); err == nil {
				return ir.NumberValue(f)
			}
			if b, err := strconv.ParseBool(s); err == nil {
				return ir.BoolValue(b)
			}
			_, inExec := a.exec.Variables[s]
			_, inProg := a.prog.Variables[s]
			if inExec || inProg {
				return ir.VarValue(s)
			}
		}
		return ir.StringValue(s)
	}
}

func (a *App) showCode() {
	inferred := typeinfer.New(a.prog).Infer()
	gen := codegen.New(a.prog, inferred)
	raw, err := gen.Generate()
	if err != nil {
		a.errMsg = fmt.Sprintf("codegen: %v", err)
		return
	}

	cr := formatter.FormatAndCompile(raw)

	DisableRawMode()
	ShowCursor()

	outDir := "codestry_out"
	os.MkdirAll(outDir, 0755)

	mainPath := filepath.Join(outDir, "main.go")
	os.WriteFile(mainPath, []byte(cr.Formatted), 0644)

	modPath := filepath.Join(outDir, "go.mod")
	os.WriteFile(modPath, []byte("module codestry_program\n\ngo 1.25\n"), 0644)

	binaryPath := filepath.Join(outDir, "codestry_program")
	buildCmd := exec.Command("go", "build", "-o", "codestry_program", ".")
	buildCmd.Dir = outDir
	var buildOut bytes.Buffer
	buildCmd.Stderr = &buildOut

	ClearScreen()
	fmt.Println(SetBold() + "Generated Go Code:" + ResetStyle())
	fmt.Println()
	fmt.Println(cr.Formatted)
	fmt.Println()

	if buildCmd.Run() == nil {
		fmt.Println(SetFG(2) + "✓ Compiled successfully" + ResetStyle())
		absPath, _ := filepath.Abs(binaryPath)
		fmt.Printf("  Binary: %s\n", absPath)
	} else {
		fmt.Println(SetFG(1) + "✗ Compilation error:" + ResetStyle())
		for _, line := range strings.Split(buildOut.String(), "\n") {
			line = strings.TrimSpace(line)
			if line != "" {
				fmt.Println("  " + SetFG(1) + line + ResetStyle())
			}
		}
	}

	fmt.Println()
	fmt.Printf("  Files: %s\n", filepath.Join(outDir, "main.go"))

	EnableRawMode()
	HideCursor()

	fmt.Println(SetDim() + "Press any key to return..." + ResetStyle())
	for {
		k, ok := ReadKey()
		if ok && k != "" {
			break
		}
	}
	a.w, a.h = GetTermSize()
}

func (a *App) importFile() {
	DisableRawMode()
	ShowCursor()

	fmt.Println(SetBold() + "Import project" + ResetStyle())
	path, ok := ReadLine("File path: ")
	if !ok || strings.TrimSpace(path) == "" {
		fmt.Println(SetDim() + "  (cancelled)" + ResetStyle())
		EnableRawMode()
		HideCursor()
		fmt.Println(SetDim() + "Press any key to continue..." + ResetStyle())
		for {
			k, ok := ReadKey()
			if ok && k != "" {
				break
			}
		}
		a.w, a.h = GetTermSize()
		return
	}

	data, err := os.ReadFile(strings.TrimSpace(path))
	if err != nil {
		fmt.Println(SetFG(1) + "Error: " + err.Error() + ResetStyle())
		EnableRawMode()
		HideCursor()
		fmt.Println(SetDim() + "Press any key to continue..." + ResetStyle())
		for {
			k, ok := ReadKey()
			if ok && k != "" {
				break
			}
		}
		a.w, a.h = GetTermSize()
		return
	}

	prog := ir.NewProgram("imported")
	if err := prog.FromJSON(string(data)); err != nil {
		fmt.Println(SetFG(1) + "Error parsing JSON: " + err.Error() + ResetStyle())
		EnableRawMode()
		HideCursor()
		fmt.Println(SetDim() + "Press any key to continue..." + ResetStyle())
		for {
			k, ok := ReadKey()
			if ok && k != "" {
				break
			}
		}
		a.w, a.h = GetTermSize()
		return
	}

	a.prog = prog
	a.exec = engine.New(prog)
	a.exec.OnDone(func() { a.running = false })
	a.canvas.ClearAll()
	for _, b := range prog.Blocks {
		a.canvas.AddBlock(b)
	}
	maxID := 0
	for _, b := range prog.Blocks {
		var parsed int
		if _, err := fmt.Sscanf(b.ID, "b%d", &parsed); err == nil && parsed > maxID {
			maxID = parsed
		}
	}
	a.blockCounter = maxID
	a.console.ClearLog()
	a.sel = ""
	a.errMsg = ""
	a.lastValidate = nil
	a.lastCompile = nil
	if len(a.canvas.order) > 0 {
		a.sel = a.canvas.order[0]
		a.canvas.SelectBlock(a.sel)
	}

	fmt.Println(SetFG(2) + "✓ imported " + fmt.Sprintf("%d blocks", len(prog.Blocks)) + ResetStyle())
	fmt.Println()

	EnableRawMode()
	HideCursor()

	fmt.Println(SetDim() + "Press any key to continue..." + ResetStyle())
	for {
		k, ok := ReadKey()
		if ok && k != "" {
			break
		}
	}
	a.w, a.h = GetTermSize()
}

func (a *App) importGoFile() {
	DisableRawMode()
	ShowCursor()

	fmt.Println(SetBold() + "Import Go source to blocks" + ResetStyle())
	path, ok := ReadLine("Go file path: ")
	if !ok || strings.TrimSpace(path) == "" {
		fmt.Println(SetDim() + "  (cancelled)" + ResetStyle())
		EnableRawMode()
		HideCursor()
		fmt.Println(SetDim() + "Press any key to continue..." + ResetStyle())
		for {
			k, ok := ReadKey()
			if ok && k != "" {
				break
			}
		}
		a.w, a.h = GetTermSize()
		return
	}

	data, err := os.ReadFile(strings.TrimSpace(path))
	if err != nil {
		fmt.Println(SetFG(1) + "Error: " + err.Error() + ResetStyle())
		EnableRawMode()
		HideCursor()
		fmt.Println(SetDim() + "Press any key to continue..." + ResetStyle())
		for {
			k, ok := ReadKey()
			if ok && k != "" {
				break
			}
		}
		a.w, a.h = GetTermSize()
		return
	}

	blocks, err := importer.GoToBlocks(string(data))
	if err != nil {
		fmt.Println(SetFG(1) + "Error: " + err.Error() + ResetStyle())
		EnableRawMode()
		HideCursor()
		fmt.Println(SetDim() + "Press any key to continue..." + ResetStyle())
		for {
			k, ok := ReadKey()
			if ok && k != "" {
				break
			}
		}
		a.w, a.h = GetTermSize()
		return
	}

	if len(blocks) == 0 {
		fmt.Println(SetFG(1) + "No blocks could be extracted from this Go source." + ResetStyle())
		EnableRawMode()
		HideCursor()
		fmt.Println(SetDim() + "Press any key to continue..." + ResetStyle())
		for {
			k, ok := ReadKey()
			if ok && k != "" {
				break
			}
		}
		a.w, a.h = GetTermSize()
		return
	}

	prog := ir.NewProgram("imported")
	for _, b := range blocks {
		prog.AddBlock(b)
	}

	a.prog = prog
	a.exec = engine.New(prog)
	a.exec.OnDone(func() { a.running = false })
	a.canvas.ClearAll()
	for _, b := range prog.Blocks {
		a.canvas.AddBlock(b)
	}
	maxID := 0
	for _, b := range prog.Blocks {
		var parsed int
		if _, err := fmt.Sscanf(b.ID, "b%d", &parsed); err == nil && parsed > maxID {
			maxID = parsed
		}
	}
	a.blockCounter = maxID
	a.console.ClearLog()
	a.sel = ""
	a.errMsg = ""
	a.lastValidate = nil
	a.lastCompile = nil
	if len(a.canvas.order) > 0 {
		a.sel = a.canvas.order[0]
		a.canvas.SelectBlock(a.sel)
	}

	fmt.Println(SetFG(2) + "✓ imported " + fmt.Sprintf("%d blocks from Go source", len(prog.Blocks)) + ResetStyle())
	fmt.Println()

	EnableRawMode()
	HideCursor()

	fmt.Println(SetDim() + "Press any key to continue..." + ResetStyle())
	for {
		k, ok := ReadKey()
		if ok && k != "" {
			break
		}
	}
	a.w, a.h = GetTermSize()
}

func (a *App) revalidate() {
	a.lastValidate = engine.ValidateProgram(a.prog)
	if !a.lastValidate.Valid {
		code, _ := codegen.New(a.prog, typeinfer.New(a.prog).Infer()).Generate()
		a.lastCompile = formatter.FormatAndCompile(code)
	} else {
		code, _ := codegen.New(a.prog, typeinfer.New(a.prog).Infer()).Generate()
		cr := formatter.FormatAndCompile(code)
		if !cr.Compiles {
			a.lastValidate.Valid = false
			for _, e := range cr.Errors {
				a.lastValidate.Errors = append(a.lastValidate.Errors, engine.ValidationError{BlockID: "compile", Message: e})
			}
		}
		a.lastCompile = cr
	}
}

func (a *App) render() {
	a.w, a.h = GetTermSize()

	if a.showPalette {
		r := NewRenderer(a.w, a.h)
		r.SetScroll(a.scroll)
		r.Header(a.speed, a.running, len(a.prog.Blocks), a.errMsg, a.sel, a.lastValidate, false)
		a.errMsg = ""
		r.ShowPalette(a.paletteItems, a.paletteInput)
		r.Flush()
		return
	}

	a.canvas.AutoSnap()
	a.revalidate()

	r := NewRenderer(a.w, a.h)
	r.SetScroll(a.scroll)

	r.Header(a.speed, a.running, len(a.prog.Blocks), a.errMsg, a.sel, a.lastValidate, a.inspectMode)
	a.errMsg = ""
	r.WriteGap()

	r.WriteBold("Your Blocks:")
	if len(a.canvas.order) == 0 {
		r.WriteDim("  (empty — press a number to add a block from the list above)")
	}
	for _, id := range a.canvas.order {
		cb := a.canvas.Blocks[id]
		if cb == nil {
			continue
		}
		isSel := a.sel == id
		isHL := a.canvas.highlighted == id
		r.BlockLine(cb.block, id, isSel, isHL)
	}

	r.WriteGap()
	r.WriteBold("Console:")
	for i := max(0, a.console.Len()-8); i < a.console.Len(); i++ {
		r.WriteLine("  " + a.console.Line(i))
	}
	if a.console.Len() == 0 {
		r.WriteDim("  (press [s] to step)")
	}

	r.WriteGap()
	r.WriteDim(strings.Repeat("─", min(r.w, 60)))
	r.WriteDim(" [s]top [R]eset [+/-]speed  ↑↓:select/scroll  [d]elete  [i]nspect  [e]xport  [g]o imp  [p]alette  [l]oad  [o]json  PgUp/PgDn  [q]uit")
	r.Flush()
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
