package tui

import (
	"fmt"
	"strings"

	"github.com/codestry/codestry/blocks"
	"github.com/codestry/codestry/engine"
	"github.com/codestry/codestry/ir"
)

type Renderer struct {
	lines  []string
	w, h   int
	scroll int
}

func NewRenderer(w, h int) *Renderer {
	return &Renderer{w: w, h: h}
}

func (r *Renderer) SetScroll(s int) {
	if s < 0 {
		s = 0
	}
	r.scroll = s
}

func (r *Renderer) WriteLine(s string) {
	r.lines = append(r.lines, s)
}

func (r *Renderer) WriteBold(s string) {
	r.WriteLine(SetBold() + s + ResetStyle())
}

func (r *Renderer) WriteDim(s string) {
	r.WriteLine(SetDim() + s + ResetStyle())
}

func (r *Renderer) WriteGap() {
	r.WriteLine("")
}

func (r *Renderer) Header(speed float64, running bool, nblocks int, errMsg, sel string, vr *engine.ValidationResult, inspectMode bool) {
	var sb strings.Builder
	sb.WriteString(SetBold())
	sb.WriteString(" ◆ Codestry ")
	if running {
		sb.WriteString(SetFG(2) + "▶ RUNNING")
	} else {
		sb.WriteString(SetFG(8) + "⏹ STOPPED")
	}
	sb.WriteString(ResetStyle())
	if inspectMode {
		sb.WriteString(" " + SetFG(3) + SetBold() + "INSPECT" + ResetStyle())
	}
	sb.WriteString(fmt.Sprintf("  %d blocks  speed ", nblocks))
	sp := int(speed)
	sb.WriteString(strings.Repeat("█", sp) + strings.Repeat("░", 10-sp))
	if sel != "" {
		sb.WriteString(fmt.Sprintf("  sel: %s", sel))
	}
	if vr != nil {
		if vr.Valid {
			sb.WriteString("  " + SetFG(2) + "✓ valid" + ResetStyle())
		} else {
			sb.WriteString("  " + SetFG(1) + "✗ " + fmt.Sprintf("%d error(s)", len(vr.Errors)) + ResetStyle())
		}
	}
	r.WriteLine(sb.String())
	if errMsg != "" {
		r.WriteLine(SetFG(1) + errMsg + ResetStyle())
	}
	if vr != nil && !vr.Valid {
		for _, e := range vr.TopErrors(3) {
			r.WriteLine("  " + SetFG(1) + "• " + e + ResetStyle())
		}
		if len(vr.Errors) > 3 {
			r.WriteLine(SetDim() + fmt.Sprintf("  ... and %d more", len(vr.Errors)-3) + ResetStyle())
		}
	}
}

func (r *Renderer) ShowPalette(items []paletteEntry, input string) {
	r.WriteBold(fmt.Sprintf("Block Palette (%d blocks available)", len(items)))
	r.WriteDim(" Type digits + Enter to add block. Esc to close. ↑↓ scroll.")
	r.WriteGap()
	r.WriteLine(SetBold() + "  > " + input + "█" + ResetStyle())
	r.WriteGap()

	prevCat := ir.Category("")
	for _, entry := range items {
		if entry.cat != prevCat {
			color := blocks.GetCategoryColor(entry.cat)
			cc := ansiColor(color)
			r.WriteLine(fmt.Sprintf(" %s%s%s:", cc, entry.cat, ResetStyle()))
			prevCat = entry.cat
		}
		r.WriteDim(fmt.Sprintf("   %2d  %s", entry.idx, entry.info.Label))
	}
}

func (r *Renderer) BlockLine(b *ir.Block, id string, selected, highlighted bool) {
	info := blocks.FindBlockInfo(b.Type)
	if info == nil {
		r.WriteLine(fmt.Sprintf("  %s", id))
		return
	}
	prefix := "  "
	if selected {
		prefix = SetFG(3) + "▸ " + ResetStyle()
	} else if highlighted {
		prefix = SetFG(2) + "▸ " + ResetStyle()
	}
	color := blocks.GetCategoryColor(info.Category)
	cc := ansiColor(color)
	label := BlockLabel(b, info)
	r.WriteLine(fmt.Sprintf("%s%s%s %s%s", prefix, cc, info.Icon, label, ResetStyle()))
}

func (r *Renderer) Flush() {
	total := len(r.lines)
	rows := r.h
	if total <= rows {
		r.scroll = 0
	}

	if r.scroll > total-rows {
		r.scroll = total - rows
	}
	if r.scroll < 0 {
		r.scroll = 0
	}

	ClearScreen()
	MoveTo(1, 1)

	visible := 0
	for i := r.scroll; i < total && visible < rows; i++ {
		l := r.lines[i]
		s := stripANSI(l)
		if len(s) > r.w {
			l = trimANSI(l, r.w)
		}
		fmt.Println(l)
		visible++
	}

	for visible < rows {
		fmt.Println()
		visible++
	}

	if r.scroll > 0 {
		MoveTo(1, 1)
		fmt.Print(SetDim() + fmt.Sprintf(" ▲ %d more ", r.scroll) + ResetStyle())
	}
	if r.scroll+rows < total {
		MoveTo(rows, 1)
		fmt.Print(SetDim() + fmt.Sprintf(" ▼ %d more ", total-(r.scroll+rows)) + ResetStyle())
	}
}

func (r *Renderer) ScrollUp(n int) {
	r.scroll -= n
	if r.scroll < 0 {
		r.scroll = 0
	}
}

func (r *Renderer) ScrollDown(n int) {
	r.scroll += n
	total := len(r.lines)
	if r.scroll >= total-r.h {
		r.scroll = total - r.h
	}
	if r.scroll < 0 {
		r.scroll = 0
	}
}

func trimANSI(s string, max int) string {
	var out strings.Builder
	visible := 0
	in := false
	for _, c := range s {
		if c == 27 {
			in = true
			out.WriteRune(c)
			continue
		}
		if in {
			out.WriteRune(c)
			if c == 'm' {
				in = false
			}
			continue
		}
		if visible < max {
			out.WriteRune(c)
			visible++
		}
	}
	return out.String()
}

func BlockLabel(b *ir.Block, info *blocks.BlockInfo) string {
	if info == nil {
		return string(b.Type)
	}
	switch b.Type {
	case ir.BlockVarSet:
		return fmt.Sprintf("set %s to %s", fmtP(b.Params["var"]), fmtP(b.Params["value"]))
	case ir.BlockVarChange:
		return fmt.Sprintf("change %s by %s", fmtP(b.Params["var"]), fmtP(b.Params["amount"]))
	case ir.BlockVarGet:
		return fmt.Sprintf("get %s", fmtP(b.Params["var"]))
	case ir.BlockIOPrint:
		return fmt.Sprintf("print %s", fmtP(b.Params["message"]))
	case ir.BlockIOPrintVariable:
		return fmt.Sprintf("print variable %s", fmtP(b.Params["var"]))
	case ir.BlockControlWait:
		return fmt.Sprintf("wait %s seconds", fmtP(b.Params["seconds"]))
	case ir.BlockControlRepeat:
		return fmt.Sprintf("repeat %s times", fmtP(b.Params["count"]))
	case ir.BlockControlIf:
		return "if ◌ then"
	case ir.BlockControlIfElse:
		return "if ◌ then ... else ..."
	case ir.BlockControlForever:
		return "forever"
	case ir.BlockControlWhile:
		return "while ◌"
	case ir.BlockMathAdd:
		return fmt.Sprintf("%s + %s", fmtP(b.Params["left"]), fmtP(b.Params["right"]))
	case ir.BlockMathSubtract:
		return fmt.Sprintf("%s - %s", fmtP(b.Params["left"]), fmtP(b.Params["right"]))
	case ir.BlockWebRouteGet:
		return fmt.Sprintf("GET %s", fmtP(b.Params["path"]))
	case ir.BlockWebRoutePost:
		return fmt.Sprintf("POST %s", fmtP(b.Params["path"]))
	case ir.BlockWebRoutePut:
		return fmt.Sprintf("PUT %s", fmtP(b.Params["path"]))
	case ir.BlockWebRouteDelete:
		return fmt.Sprintf("DELETE %s", fmtP(b.Params["path"]))
	case ir.BlockWebSendJSON:
		return fmt.Sprintf("send JSON %s", fmtP(b.Params["data"]))
	case ir.BlockWebReadJSON:
		return fmt.Sprintf("read request JSON → %s", fmtP(b.Params["variable"]))
	case ir.BlockWebSetStatus:
		return fmt.Sprintf("set status %s", fmtP(b.Params["code"]))
	case ir.BlockWebSetHeader:
		return fmt.Sprintf("set header %s: %s", fmtP(b.Params["name"]), fmtP(b.Params["value"]))
	case ir.BlockWebStartServer:
		return fmt.Sprintf("start server on port %s", fmtP(b.Params["port"]))
	case ir.BlockWebCORS:
		return fmt.Sprintf("enable CORS: %s", fmtP(b.Params["origin"]))
	case ir.BlockWebDBQuery:
		return fmt.Sprintf("DB: %s", truncStr(fmtP(b.Params["sql"]), 30))
	case ir.BlockWebSocket:
		return fmt.Sprintf("WebSocket %s", fmtP(b.Params["path"]))
	case ir.BlockWebGet:
		return fmt.Sprintf("GET %s", fmtP(b.Params["url"]))
	case ir.BlockWebPost:
		return fmt.Sprintf("POST %s", fmtP(b.Params["url"]))
	case ir.BlockWebFetch:
		return fmt.Sprintf("fetch %s", fmtP(b.Params["url"]))
	case ir.BlockEventProgramStart:
		return "when program starts"
	case ir.BlockEventKeyPressed:
		return fmt.Sprintf("when key %s pressed", fmtP(b.Params["key"]))
	case ir.BlockEventButtonClick:
		return fmt.Sprintf("when %s clicked", fmtP(b.Params["button"]))
	case ir.BlockFuncCall:
		return fmt.Sprintf("call %s", fmtP(b.Params["name"]))
	case ir.BlockFuncReturn:
		return fmt.Sprintf("return %s", fmtP(b.Params["value"]))
	case ir.BlockDataAddItem:
		return fmt.Sprintf("add %s to %s", fmtP(b.Params["item"]), fmtP(b.Params["list"]))
	case ir.BlockDataLength:
		return fmt.Sprintf("length of %s", fmtP(b.Params["list"]))
	case ir.BlockMathRandom:
		return fmt.Sprintf("random %s to %s", fmtP(b.Params["min"]), fmtP(b.Params["max"]))
	default:
		return info.Label
	}
}

func fmtP(val interface{}) string {
	if val == nil {
		return "?"
	}
	switch v := val.(type) {
	case float64:
		if v == float64(int64(v)) {
			return fmt.Sprintf("%d", int64(v))
		}
		return fmt.Sprintf("%.1f", v)
	case string:
		if v == "" {
			return `""`
		}
		return v
	case bool:
		if v {
			return "true"
		}
		return "false"
	case map[string]interface{}:
		t, _ := v["type"].(string)
		switch t {
		case "var":
			name, _ := v["name"].(string)
			if name != "" {
				return name
			}
		case "number":
			if n, ok := v["value"].(float64); ok {
				return fmtP(n)
			}
		case "string":
			if s, ok := v["value"].(string); ok {
				return s
			}
		}
		return "?"
	case *ir.Value:
		switch v.Type {
		case ir.ValueVar:
			if v.Name != "" {
				return v.Name
			}
		case ir.ValueNumber:
			return fmtP(v.Value)
		case ir.ValueString:
			if s, ok := v.Value.(string); ok {
				return s
			}
		case ir.ValueBool:
			return fmtP(v.Value)
		}
		return "?"
	default:
		return fmt.Sprintf("%v", val)
	}
}

func truncStr(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-3] + "..."
}

func ansiColor(hex string) string {
	if hex == "" || hex[0] != '#' {
		return ""
	}
	var r, g, b int
	fmt.Sscanf(hex[1:3], "%x", &r)
	fmt.Sscanf(hex[3:5], "%x", &g)
	fmt.Sscanf(hex[5:7], "%x", &b)
	idx := 16 + 36*(r/43) + 6*(g/43) + (b / 43)
	return SetFG(idx)
}

func stripANSI(s string) string {
	var out strings.Builder
	in := false
	for _, c := range s {
		if c == 27 {
			in = true
			continue
		}
		if in {
			if c == 'm' {
				in = false
			}
			continue
		}
		out.WriteRune(c)
	}
	return out.String()
}
