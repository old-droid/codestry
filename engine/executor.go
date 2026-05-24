package engine

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/codestry/codestry/blocks"
	"github.com/codestry/codestry/ir"
)

type Executor struct {
	program *ir.Program
	mu      sync.Mutex

	Variables map[string]interface{}
	Lists     map[string][]interface{}
	Console   []string
	Running   bool
	Paused    bool
	Speed     time.Duration

	currentBlockID string
	highlightBlock string
	stepMode       bool
	blockIndex     int
	blockOrder     []string

	onStep func(blockID string)
	onDone func()
	onLog  func(msg string)
}

func New(prog *ir.Program) *Executor {
	e := &Executor{
		program:      prog,
		Variables:    make(map[string]interface{}),
		Lists:        make(map[string][]interface{}),
		Console:      make([]string, 0),
		Speed:        0,
		blockOrder:   make([]string, 0),
	}

	for name, v := range prog.Variables {
		if v.DefaultValue != nil {
			e.Variables[name] = v.DefaultValue.Value
		}
	}

	return e
}

func (e *Executor) OnStep(fn func(blockID string)) {
	e.onStep = fn
}

func (e *Executor) OnDone(fn func()) {
	e.onDone = fn
}

func (e *Executor) OnLog(fn func(msg string)) {
	e.onLog = fn
}

func (e *Executor) Start() {
	e.mu.Lock()
	e.Running = true
	e.Paused = false
	e.Console = nil
	e.blockIndex = 0
	e.mu.Unlock()

	hat := e.findHatBlock()
	if hat == nil {
		e.log("No starting block found")
		e.stop()
		return
	}

	e.blockOrder = e.flattenBlockChain(hat)
	e.blockIndex = 0
	go e.execute()
}

func (e *Executor) Pause() {
	e.mu.Lock()
	e.Paused = true
	e.mu.Unlock()
}

func (e *Executor) Resume() {
	e.mu.Lock()
	e.Paused = false
	e.mu.Unlock()
}

func (e *Executor) Step() {
	e.mu.Lock()
	e.stepMode = true
	e.Paused = false
	e.mu.Unlock()
}

func (e *Executor) Stop() {
	e.mu.Lock()
	e.Running = false
	e.Paused = false
	e.mu.Unlock()
}

func (e *Executor) Reset() {
	e.mu.Lock()
	e.Running = false
	e.Paused = false
	e.blockIndex = 0
	e.currentBlockID = ""
	e.highlightBlock = ""
	e.Console = nil
	e.Variables = make(map[string]interface{})
	e.Lists = make(map[string][]interface{})
	e.stepMode = false

	for name, v := range e.program.Variables {
		if v.DefaultValue != nil {
			e.Variables[name] = v.DefaultValue.Value
		}
	}
	e.mu.Unlock()
}

func (e *Executor) CurrentBlockID() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.highlightBlock
}

func (e *Executor) findHatBlock() *ir.Block {
	for _, b := range e.program.Blocks {
		switch b.Type {
		case ir.BlockEventProgramStart, ir.BlockEventKeyPressed,
			ir.BlockEventButtonClick, ir.BlockEventTimerTrigger,
			ir.BlockEventWebhook:
			return b
		}
	}
	return nil
}

func (e *Executor) flattenBlockChain(b *ir.Block) []string {
	var ids []string
	for b != nil {
		ids = append(ids, b.ID)
		b = e.program.FindBlock(b.Next)
	}
	return ids
}

func (e *Executor) execute() {
	for e.blockIndex < len(e.blockOrder) && e.Running {
		e.mu.Lock()
		if e.Paused && !e.stepMode {
			e.mu.Unlock()
			time.Sleep(50 * time.Millisecond)
			continue
		}
		e.stepMode = false
		blockID := e.blockOrder[e.blockIndex]
		e.highlightBlock = blockID
		e.currentBlockID = blockID
		e.mu.Unlock()

		if e.onStep != nil {
			e.onStep(blockID)
		}

		block := e.program.FindBlock(blockID)
		if block != nil {
			e.executeBlock(block)
		}

		if e.Speed > 0 {
			time.Sleep(e.Speed)
		}

		e.blockIndex++
	}
	e.stop()
}

func (e *Executor) executeBlock(b *ir.Block) {
	switch b.Type {
	case ir.BlockVarSet:
		name, _ := b.Params["var"].(string)
		val := e.resolveValue(b.Params["value"])
		e.mu.Lock()
		e.Variables[name] = val
		e.mu.Unlock()

	case ir.BlockVarChange:
		name, _ := b.Params["var"].(string)
		amount := toFloat64(e.resolveValue(b.Params["amount"]))
		e.mu.Lock()
		current := toFloat64(e.Variables[name])
		e.Variables[name] = current + amount
		e.mu.Unlock()

	case ir.BlockIOPrint:
		msg := e.resolveValue(b.Params["message"])
		msgStr := fmt.Sprintf("%v", msg)
		e.mu.Lock()
		e.Console = append(e.Console, msgStr)
		e.mu.Unlock()
		e.log(msgStr)

	case ir.BlockIOPrintVariable:
		name, _ := b.Params["var"].(string)
		e.mu.Lock()
		val := e.Variables[name]
		e.mu.Unlock()
		msgStr := fmt.Sprintf("%v", val)
		e.mu.Lock()
		e.Console = append(e.Console, msgStr)
		e.mu.Unlock()
		e.log(msgStr)

	case ir.BlockControlWait:
		secs := toFloat64(e.resolveValue(b.Params["seconds"]))
		time.Sleep(time.Duration(secs * float64(time.Second)))

	case ir.BlockControlRepeat:
		count := int(toFloat64(e.resolveValue(b.Params["count"])))
		innerIDs := e.collectInnerBlocks(b.Next)
		for i := 0; i < count && e.Running; i++ {
			for _, id := range innerIDs {
				if !e.Running {
					return
				}
				e.mu.Lock()
				e.highlightBlock = id
				e.mu.Unlock()
				if e.onStep != nil {
					e.onStep(id)
				}
				innerBlock := e.program.FindBlock(id)
				if innerBlock != nil {
					e.executeBlock(innerBlock)
				}
				if e.Speed > 0 {
					time.Sleep(e.Speed)
				}
			}
		}

	case ir.BlockControlIf:
		cond := toBool(e.resolveValue(b.Params["condition"]))
		if cond {
			innerIDs := e.collectInnerBlocks(b.Next)
			for _, id := range innerIDs {
				e.highlightBlock = id
				if e.onStep != nil {
					e.onStep(id)
				}
				innerBlock := e.program.FindBlock(id)
				if innerBlock != nil {
					e.executeBlock(innerBlock)
				}
			}
		}

	case ir.BlockControlIfElse:
		cond := toBool(e.resolveValue(b.Params["condition"]))
		innerIDs := e.collectInnerBlocks(b.Next)
		if cond {
			for _, id := range innerIDs {
				e.highlightBlock = id
				if e.onStep != nil {
					e.onStep(id)
				}
				innerBlock := e.program.FindBlock(id)
				if innerBlock != nil {
					e.executeBlock(innerBlock)
				}
			}
		}

	case ir.BlockControlForever:
		for e.Running {
			innerIDs := e.collectInnerBlocks(b.Next)
			for _, id := range innerIDs {
				if !e.Running {
					return
				}
				e.highlightBlock = id
				if e.onStep != nil {
					e.onStep(id)
				}
				innerBlock := e.program.FindBlock(id)
				if innerBlock != nil {
					e.executeBlock(innerBlock)
				}
				if e.Speed > 0 {
					time.Sleep(e.Speed)
				}
			}
		}

	case ir.BlockMathRandom:
		min := toFloat64(e.resolveValue(b.Params["min"]))
		max := toFloat64(e.resolveValue(b.Params["max"]))
		result := min + rand.Float64()*(max-min)
		e.mu.Lock()
		e.Variables["__last_random"] = result
		e.mu.Unlock()

	case ir.BlockWebRouteGet, ir.BlockWebRoutePost, ir.BlockWebRoutePut, ir.BlockWebRouteDelete:
		e.log("registered route handler")

	case ir.BlockWebSendJSON:
		data, _ := b.Params["data"].(string)
		e.log(fmt.Sprintf("send JSON: %s", data))

	case ir.BlockWebReadJSON:
		varName, _ := b.Params["variable"].(string)
		e.log(fmt.Sprintf("read request JSON → %s", varName))

	case ir.BlockWebQueryParam:
		name, _ := b.Params["name"].(string)
		e.log(fmt.Sprintf("read query param: %s", name))

	case ir.BlockWebSetStatus:
		if code, ok := b.Params["code"].(float64); ok {
			e.log(fmt.Sprintf("set status: %d", int(code)))
		}

	case ir.BlockWebSetHeader:
		name, _ := b.Params["name"].(string)
		val, _ := b.Params["value"].(string)
		e.log(fmt.Sprintf("set header: %s = %s", name, val))

	case ir.BlockWebStartServer:
		port := 8080
		if p, ok := b.Params["port"].(float64); ok {
			port = int(p)
		}
		e.log(fmt.Sprintf("starting server on port %d (simulation)", port))

	case ir.BlockWebServeStatic:
		dir, _ := b.Params["dir"].(string)
		path, _ := b.Params["path"].(string)
		e.log(fmt.Sprintf("serve static: %s at %s", dir, path))

	case ir.BlockWebCORS:
		origin, _ := b.Params["origin"].(string)
		e.log(fmt.Sprintf("enable CORS: %s", origin))

	case ir.BlockWebDBQuery:
		sql, _ := b.Params["sql"].(string)
		e.log(fmt.Sprintf("DB query: %s", sql))
		e.mu.Lock()
		e.Variables["__last_query"] = sql
		e.mu.Unlock()

	case ir.BlockWebSocket:
		path, _ := b.Params["path"].(string)
		e.log(fmt.Sprintf("WebSocket on %s", path))

	case ir.BlockWebPut, ir.BlockWebDelete:
		url, _ := b.Params["url"].(string)
		e.log(fmt.Sprintf("HTTP request to: %s", url))

	// ── String blocks ──
	case ir.BlockStringLength:
		s := fmt.Sprintf("%v", e.resolveValue(b.Params["string"]))
		e.mu.Lock()
		e.Variables["__result"] = len(s)
		e.mu.Unlock()
		e.log(fmt.Sprintf("string length: %d", len(s)))

	case ir.BlockStringContains:
		s := fmt.Sprintf("%v", e.resolveValue(b.Params["string"]))
		sub := fmt.Sprintf("%v", e.resolveValue(b.Params["substring"]))
		ok := strings.Contains(s, sub)
		e.mu.Lock()
		e.Variables["__result"] = ok
		e.mu.Unlock()
		e.log(fmt.Sprintf("string contains %q: %v", sub, ok))

	case ir.BlockStringReplace:
		s := fmt.Sprintf("%v", e.resolveValue(b.Params["string"]))
		old := fmt.Sprintf("%v", e.resolveValue(b.Params["old"]))
		new := fmt.Sprintf("%v", e.resolveValue(b.Params["new"]))
		result := strings.ReplaceAll(s, old, new)
		e.mu.Lock()
		e.Variables["__result"] = result
		e.mu.Unlock()
		e.log(fmt.Sprintf("string replace: %q", result))

	case ir.BlockStringSplit:
		s := fmt.Sprintf("%v", e.resolveValue(b.Params["string"]))
		sep := fmt.Sprintf("%v", e.resolveValue(b.Params["separator"]))
		parts := strings.Split(s, sep)
		listVar, _ := b.Params["var"].(string)
		e.mu.Lock()
		e.Lists[listVar] = make([]interface{}, len(parts))
		for i, p := range parts {
			e.Lists[listVar][i] = p
		}
		e.mu.Unlock()
		e.log(fmt.Sprintf("split into %d parts", len(parts)))

	case ir.BlockStringJoin:
		listVar, _ := b.Params["list"].(string)
		sep := fmt.Sprintf("%v", e.resolveValue(b.Params["separator"]))
		e.mu.Lock()
		items := e.Lists[listVar]
		e.mu.Unlock()
		strs := make([]string, len(items))
		for i, item := range items {
			strs[i] = fmt.Sprintf("%v", item)
		}
		result := strings.Join(strs, sep)
		e.mu.Lock()
		e.Variables["__result"] = result
		e.mu.Unlock()
		e.log(fmt.Sprintf("join: %q", result))

	case ir.BlockStringUpper:
		s := fmt.Sprintf("%v", e.resolveValue(b.Params["string"]))
		result := strings.ToUpper(s)
		e.mu.Lock()
		e.Variables["__result"] = result
		e.mu.Unlock()
		e.log(fmt.Sprintf("upper: %q", result))

	case ir.BlockStringLower:
		s := fmt.Sprintf("%v", e.resolveValue(b.Params["string"]))
		result := strings.ToLower(s)
		e.mu.Lock()
		e.Variables["__result"] = result
		e.mu.Unlock()
		e.log(fmt.Sprintf("lower: %q", result))

	case ir.BlockStringTrim:
		s := fmt.Sprintf("%v", e.resolveValue(b.Params["string"]))
		result := strings.TrimSpace(s)
		e.mu.Lock()
		e.Variables["__result"] = result
		e.mu.Unlock()
		e.log(fmt.Sprintf("trim: %q", result))

	case ir.BlockStringSubstring:
		s := fmt.Sprintf("%v", e.resolveValue(b.Params["string"]))
		start := int(toFloat64(e.resolveValue(b.Params["start"])))
		end := int(toFloat64(e.resolveValue(b.Params["end"])))
		if start < 0 {
			start = 0
		}
		if end > len(s) {
			end = len(s)
		}
		if start > end {
			start = end
		}
		result := s[start:end]
		e.mu.Lock()
		e.Variables["__result"] = result
		e.mu.Unlock()
		e.log(fmt.Sprintf("substring: %q", result))

	case ir.BlockStringIndex:
		s := fmt.Sprintf("%v", e.resolveValue(b.Params["string"]))
		sub := fmt.Sprintf("%v", e.resolveValue(b.Params["substring"]))
		idx := strings.Index(s, sub)
		e.mu.Lock()
		e.Variables["__result"] = idx
		e.mu.Unlock()
		e.log(fmt.Sprintf("index of %q: %d", sub, idx))

	// ── OS blocks ──
	case ir.BlockOSGetenv:
		key := fmt.Sprintf("%v", e.resolveValue(b.Params["key"]))
		val := os.Getenv(key)
		e.mu.Lock()
		e.Variables["__result"] = val
		e.mu.Unlock()
		e.log(fmt.Sprintf("getenv %s = %s", key, val))

	case ir.BlockOSSetenv:
		key := fmt.Sprintf("%v", e.resolveValue(b.Params["key"]))
		val := fmt.Sprintf("%v", e.resolveValue(b.Params["value"]))
		os.Setenv(key, val)
		e.log(fmt.Sprintf("setenv %s = %s", key, val))

	case ir.BlockOSArgs:
		e.mu.Lock()
		e.Variables["__result"] = os.Args
		e.mu.Unlock()
		e.log(fmt.Sprintf("os args: %v", os.Args))

	case ir.BlockOSExit:
		code := int(toFloat64(e.resolveValue(b.Params["code"])))
		e.log(fmt.Sprintf("exiting with code %d", code))

	case ir.BlockOSFileRead:
		path := fmt.Sprintf("%v", e.resolveValue(b.Params["path"]))
		data, err := os.ReadFile(path)
		if err != nil {
			e.log(fmt.Sprintf("read file error: %s", err))
			break
		}
		e.mu.Lock()
		e.Variables["__result"] = string(data)
		e.mu.Unlock()
		e.log(fmt.Sprintf("read file %s (%d bytes)", path, len(data)))

	case ir.BlockOSFileWrite:
		path := fmt.Sprintf("%v", e.resolveValue(b.Params["path"]))
		data := fmt.Sprintf("%v", e.resolveValue(b.Params["data"]))
		err := os.WriteFile(path, []byte(data), 0644)
		if err != nil {
			e.log(fmt.Sprintf("write file error: %s", err))
			break
		}
		e.log(fmt.Sprintf("wrote %d bytes to %s", len(data), path))

	case ir.BlockOSFileDel:
		path := fmt.Sprintf("%v", e.resolveValue(b.Params["path"]))
		err := os.Remove(path)
		if err != nil {
			e.log(fmt.Sprintf("delete file error: %s", err))
			break
		}
		e.log(fmt.Sprintf("deleted file %s", path))

	case ir.BlockOSMkdir:
		path := fmt.Sprintf("%v", e.resolveValue(b.Params["path"]))
		err := os.MkdirAll(path, 0755)
		if err != nil {
			e.log(fmt.Sprintf("mkdir error: %s", err))
			break
		}
		e.log(fmt.Sprintf("created directory %s", path))

	case ir.BlockOSListDir:
		path := fmt.Sprintf("%v", e.resolveValue(b.Params["path"]))
		entries, err := os.ReadDir(path)
		if err != nil {
			e.log(fmt.Sprintf("list dir error: %s", err))
			break
		}
		names := make([]string, len(entries))
		for i, entry := range entries {
			names[i] = entry.Name()
		}
		e.mu.Lock()
		e.Variables["__result"] = names
		e.mu.Unlock()
		e.log(fmt.Sprintf("listed dir %s (%d entries)", path, len(names)))

	// ── Log blocks ──
	case ir.BlockLogDebug:
		msg := fmt.Sprintf("%v", e.resolveValue(b.Params["message"]))
		e.log("[DEBUG] " + msg)

	case ir.BlockLogInfo:
		msg := fmt.Sprintf("%v", e.resolveValue(b.Params["message"]))
		e.log("[INFO] " + msg)

	case ir.BlockLogWarn:
		msg := fmt.Sprintf("%v", e.resolveValue(b.Params["message"]))
		e.log("[WARN] " + msg)

	case ir.BlockLogError:
		msg := fmt.Sprintf("%v", e.resolveValue(b.Params["message"]))
		e.log("[ERROR] " + msg)

	// ── Conversion blocks ──
	case ir.BlockConvIntToString:
		n := int64(toFloat64(e.resolveValue(b.Params["value"])))
		result := strconv.FormatInt(n, 10)
		e.mu.Lock()
		e.Variables["__result"] = result
		e.mu.Unlock()
		e.log(fmt.Sprintf("int to string: %q", result))

	case ir.BlockConvStringToInt:
		s := fmt.Sprintf("%v", e.resolveValue(b.Params["value"]))
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			e.log(fmt.Sprintf("string to int error: %s", err))
			break
		}
		e.mu.Lock()
		e.Variables["__result"] = float64(n)
		e.mu.Unlock()
		e.log(fmt.Sprintf("string to int: %d", n))

	case ir.BlockConvFloatToInt:
		f := toFloat64(e.resolveValue(b.Params["value"]))
		result := float64(int64(f))
		e.mu.Lock()
		e.Variables["__result"] = result
		e.mu.Unlock()
		e.log(fmt.Sprintf("float to int: %v", result))

	case ir.BlockConvStringToBool:
		s := fmt.Sprintf("%v", e.resolveValue(b.Params["value"]))
		b, err := strconv.ParseBool(s)
		if err != nil {
			e.log(fmt.Sprintf("string to bool error: %s", err))
			break
		}
		e.mu.Lock()
		e.Variables["__result"] = b
		e.mu.Unlock()
		e.log(fmt.Sprintf("string to bool: %v", b))

	// ── Time blocks ──
	case ir.BlockTimeNow:
		now := time.Now()
		layout, ok := b.Params["format"].(string)
		var result string
		if ok && layout != "" {
			result = now.Format(layout)
		} else {
			result = now.Format(time.RFC3339)
		}
		e.mu.Lock()
		e.Variables["__result"] = result
		e.mu.Unlock()
		e.log(fmt.Sprintf("time now: %s", result))

	case ir.BlockTimeFormat:
		t := time.Now()
		layout, _ := b.Params["format"].(string)
		if layout == "" {
			layout = time.RFC3339
		}
		result := t.Format(layout)
		e.mu.Lock()
		e.Variables["__result"] = result
		e.mu.Unlock()
		e.log(fmt.Sprintf("time format: %s", result))

	case ir.BlockTimeUnix:
		now := time.Now().Unix()
		e.mu.Lock()
		e.Variables["__result"] = float64(now)
		e.mu.Unlock()
		e.log(fmt.Sprintf("unix time: %d", now))

	// ── Sort blocks ──
	case ir.BlockSortList:
		listVar, _ := b.Params["list"].(string)
		e.log(fmt.Sprintf("sort %s", listVar))

	case ir.BlockSortListReverse:
		listVar, _ := b.Params["list"].(string)
		e.log(fmt.Sprintf("sort reverse %s", listVar))

	// ── Error blocks ──
	case ir.BlockErrorNew:
		msg := fmt.Sprintf("%v", e.resolveValue(b.Params["message"]))
		e.mu.Lock()
		e.Variables["__result"] = msg
		e.mu.Unlock()
		e.log(fmt.Sprintf("new error: %s", msg))

	case ir.BlockErrorCheck:
		e.log("checking error")

	// ── List blocks ──
	case ir.BlockListNew:
		listVar, _ := b.Params["var"].(string)
		e.mu.Lock()
		e.Lists[listVar] = make([]interface{}, 0)
		e.mu.Unlock()
		e.log(fmt.Sprintf("new list: %s", listVar))

	case ir.BlockListPush:
		listVar, _ := b.Params["var"].(string)
		val := e.resolveValue(b.Params["value"])
		e.mu.Lock()
		e.Lists[listVar] = append(e.Lists[listVar], val)
		e.mu.Unlock()
		e.log(fmt.Sprintf("push to %s: %v", listVar, val))

	case ir.BlockListPop:
		listVar, _ := b.Params["var"].(string)
		e.mu.Lock()
		l := e.Lists[listVar]
		if len(l) > 0 {
			popped := l[len(l)-1]
			e.Lists[listVar] = l[:len(l)-1]
			e.Variables["__result"] = popped
			e.mu.Unlock()
			e.log(fmt.Sprintf("pop from %s: %v", listVar, popped))
		} else {
			e.mu.Unlock()
			e.log(fmt.Sprintf("pop from %s: empty list", listVar))
		}

	case ir.BlockListFront:
		listVar, _ := b.Params["var"].(string)
		e.mu.Lock()
		l := e.Lists[listVar]
		if len(l) > 0 {
			e.Variables["__result"] = l[0]
		}
		e.mu.Unlock()
		e.log(fmt.Sprintf("front of %s", listVar))

	case ir.BlockListBack:
		listVar, _ := b.Params["var"].(string)
		e.mu.Lock()
		l := e.Lists[listVar]
		if len(l) > 0 {
			e.Variables["__result"] = l[len(l)-1]
		}
		e.mu.Unlock()
		e.log(fmt.Sprintf("back of %s", listVar))

	// ── Sync blocks ──
	case ir.BlockSyncMutexNew:
		name, _ := b.Params["name"].(string)
		e.log(fmt.Sprintf("new mutex: %s", name))

	case ir.BlockSyncMutexLock:
		name, _ := b.Params["name"].(string)
		e.log(fmt.Sprintf("lock mutex: %s", name))

	case ir.BlockSyncMutexUnlock:
		name, _ := b.Params["name"].(string)
		e.log(fmt.Sprintf("unlock mutex: %s", name))

	case ir.BlockSyncWgNew:
		name, _ := b.Params["name"].(string)
		e.log(fmt.Sprintf("new waitgroup: %s", name))

	case ir.BlockSyncWgAdd:
		name, _ := b.Params["name"].(string)
		delta := int(toFloat64(e.resolveValue(b.Params["delta"])))
		e.log(fmt.Sprintf("wg %s add %d", name, delta))

	case ir.BlockSyncWgDone:
		name, _ := b.Params["name"].(string)
		e.log(fmt.Sprintf("wg %s done", name))

	case ir.BlockSyncWgWait:
		name, _ := b.Params["name"].(string)
		e.log(fmt.Sprintf("wg %s wait", name))

	default:
		info := blocks.FindBlockInfo(b.Type)
		if info != nil {
			e.log(fmt.Sprintf("executed custom block: %s", info.Label))
			if info.Shape == "reporter" || info.Shape == "boolean" {
				e.mu.Lock()
				e.Variables["__result"] = float64(0)
				e.mu.Unlock()
			}
		} else {
			e.log(fmt.Sprintf("executed unknown block: %s", b.Type))
		}
		for _, val := range b.Params {
			e.resolveValue(val)
		}
	}
}

func (e *Executor) collectInnerBlocks(nextID string) []string {
	var ids []string
	for b := e.program.FindBlock(nextID); b != nil; b = e.program.FindBlock(b.Next) {
		if b.Type == ir.BlockControlIf || b.Type == ir.BlockControlIfElse ||
			b.Type == ir.BlockControlRepeat || b.Type == ir.BlockControlForever ||
			b.Type == ir.BlockControlWhile {
			continue
		}
		ids = append(ids, b.ID)
	}
	return ids
}

func (e *Executor) log(msg string) {
	if e.onLog != nil {
		e.onLog(msg)
	}
}

func (e *Executor) stop() {
	e.mu.Lock()
	e.Running = false
	e.highlightBlock = ""
	e.mu.Unlock()
	if e.onDone != nil {
		e.onDone()
	}
}

func (e *Executor) resolveValue(val interface{}) interface{} {
	if val == nil {
		return float64(0)
	}
	switch v := val.(type) {
	case float64:
		return v
	case string:
		return v
	case bool:
		return v
	case map[string]interface{}:
		return e.resolveMap(v)
	case *ir.Value:
		return e.resolveIRValue(v)
	default:
		return val
	}
}

func (e *Executor) resolveMap(m map[string]interface{}) interface{} {
	if m == nil {
		return float64(0)
	}
	t, _ := m["type"].(string)
	switch t {
	case "number":
		if n, ok := m["value"].(float64); ok {
			return n
		}
		return float64(0)
	case "string":
		if s, ok := m["value"].(string); ok {
			return s
		}
		return ""
	case "bool":
		if b, ok := m["value"].(bool); ok {
			return b
		}
		return false
	case "var":
		return e.Variables[m["name"].(string)]
	case "binary_op":
		op, _ := m["op"].(string)
		left := e.resolveMapValue(m["left"])
		right := e.resolveMapValue(m["right"])
		l := toFloat64(left)
		r := toFloat64(right)
		switch op {
		case "+":
			if ls, lok := left.(string); lok {
				if rs, rok := right.(string); rok {
					return ls + rs
				}
			}
			return l + r
		case "-":
			return l - r
		case "*", "×":
			return l * r
		case "/", "÷":
			if r == 0 {
				return float64(0)
			}
			return l / r
		case ">":
			return l > r
		case "<":
			return l < r
		case "=", "==":
			return l == r
		default:
			return float64(0)
		}
	default:
		return float64(0)
	}
}

func (e *Executor) resolveMapValue(val interface{}) interface{} {
	if val == nil {
		return float64(0)
	}
	switch v := val.(type) {
	case float64:
		return v
	case string:
		return v
	case bool:
		return v
	case map[string]interface{}:
		return e.resolveMap(v)
	case *ir.Value:
		return e.resolveIRValue(v)
	default:
		return float64(0)
	}
}

func (e *Executor) resolveIRValue(v *ir.Value) interface{} {
	if v == nil {
		return float64(0)
	}
	switch v.Type {
	case ir.ValueNumber:
		if n, ok := v.Value.(float64); ok {
			return n
		}
		return float64(0)
	case ir.ValueString:
		if s, ok := v.Value.(string); ok {
			return s
		}
		return ""
	case ir.ValueBool:
		if b, ok := v.Value.(bool); ok {
			return b
		}
		return false
	case ir.ValueVar:
		return e.Variables[v.Name]
	case ir.ValueBinary:
		left := e.resolveMapValue(v.Left)
		right := e.resolveMapValue(v.Right)
		l := toFloat64(left)
		r := toFloat64(right)
		switch v.Op {
		case "+":
			if ls, lok := left.(string); lok {
				if rs, rok := right.(string); rok {
					return ls + rs
				}
			}
			return l + r
		case "-":
			return l - r
		case "*", "×":
			return l * r
		case "/", "÷":
			if r == 0 {
				return float64(0)
			}
			return l / r
		case ">":
			return l > r
		case "<":
			return l < r
		case "=", "==":
			return l == r
		default:
			return float64(0)
		}
	default:
		return float64(0)
	}
}

func toFloat64(val interface{}) float64 {
	switch v := val.(type) {
	case float64:
		return v
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case string:
		f := 0.0
		fmt.Sscanf(v, "%f", &f)
		return f
	case bool:
		if v {
			return 1
		}
		return 0
	default:
		return 0
	}
}

func toBool(val interface{}) bool {
	switch v := val.(type) {
	case bool:
		return v
	case float64:
		return v != 0
	case int:
		return v != 0
	case string:
		return v != "" && v != "false" && v != "0"
	default:
		return false
	}
}

func (e *Executor) StatusString() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.Running {
		if e.Paused {
			return "⏸ Paused"
		}
		return "▶ Running"
	}
	return "⏹ Stopped"
}

func (e *Executor) GetVariable(name string) interface{} {
	e.mu.Lock()
	defer e.mu.Unlock()
	if v, ok := e.Variables[name]; ok {
		return v
	}
	return nil
}

func (e *Executor) VariableNames() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	var names []string
	for name := range e.Variables {
		names = append(names, name)
	}
	return names
}

func (e *Executor) ConsoleText() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return strings.Join(e.Console, "\n")
}

func (e *Executor) ConsoleLines() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.Console)
}

func (e *Executor) SetSpeed(speed float64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if speed <= 0 {
		e.Speed = 0
		return
	}
	seconds := 1.0 / speed
	e.Speed = time.Duration(seconds * float64(time.Second))
	if e.Speed < 50*time.Millisecond {
		e.Speed = 50 * time.Millisecond
	}
	if e.Speed > 2*time.Second {
		e.Speed = 2 * time.Second
	}
}

func (e *Executor) Round(x float64) float64 {
	return math.Round(x)
}
