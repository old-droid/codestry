package blocks

import "github.com/codestry/codestry/ir"

type BlockInfo struct {
	Type        ir.BlockType
	Label       string
	Category    ir.Category
	Color       string
	Description string
	Icon        string
	ParamSlots  []ParamSlot
	Shape       string
}

type ParamSlot struct {
	Name     string
	Type     string
	Label    string
	Default  interface{}
	Required bool
}

type CategoryInfo struct {
	Category ir.Category
	Icon     string
	Color    string
	Blocks   []BlockInfo
}

func GetCategoryColor(cat ir.Category) string {
	switch cat {
	case ir.CategoryEvents:
		return "#F9D71C"
	case ir.CategoryControl:
		return "#FF8C00"
	case ir.CategoryVar:
		return "#FF6B6B"
	case ir.CategoryData:
		return "#4CAF50"
	case ir.CategoryLogic:
		return "#CC66FF"
	case ir.CategoryMath:
		return "#4D97FF"
	case ir.CategoryFunc:
		return "#8B5E3C"
	case ir.CategoryIO:
		return "#AAAAAA"
	case ir.CategoryWeb:
		return "#00BFFF"
	case ir.CategoryUI:
		return "#FF69B4"
	case ir.CategoryStrings:
		return "#E91E63"
	case ir.CategoryOS:
		return "#795548"
	case ir.CategoryConv:
		return "#9E9E9E"
	case ir.CategoryTime:
		return "#00BCD4"
	case ir.CategoryLog:
		return "#607D8B"
	case ir.CategorySort:
		return "#3F51B5"
	case ir.CategoryError:
		return "#F44336"
	case ir.CategoryList:
		return "#8BC34A"
	case ir.CategorySync:
		return "#FF9800"
	default:
		return "#CCCCCC"
	}
}

func GetCategoryIcon(cat ir.Category) string {
	switch cat {
	case ir.CategoryEvents:
		return "⚑"
	case ir.CategoryControl:
		return "⟳"
	case ir.CategoryVar:
		return "◆"
	case ir.CategoryData:
		return "▤"
	case ir.CategoryLogic:
		return "◇"
	case ir.CategoryMath:
		return "◆"
	case ir.CategoryFunc:
		return "ƒ"
	case ir.CategoryIO:
		return "◉"
	case ir.CategoryWeb:
		return "◎"
	case ir.CategoryUI:
		return "▣"
	case ir.CategoryStrings:
		return "S"
	case ir.CategoryOS:
		return "F"
	case ir.CategoryConv:
		return "<>"
	case ir.CategoryTime:
		return "@"
	case ir.CategoryLog:
		return "N"
	case ir.CategorySort:
		return "><"
	case ir.CategoryError:
		return "!"
	case ir.CategoryList:
		return "[]"
	case ir.CategorySync:
		return "R"
	default:
		return "?"
	}
}

func Palette() []CategoryInfo {
	return []CategoryInfo{
		{
			Category: ir.CategoryEvents,
			Icon:     "⚑",
			Color:    "#F9D71C",
			Blocks: []BlockInfo{
				{Type: ir.BlockEventProgramStart, Label: "when program starts", Shape: "hat"},
				{Type: ir.BlockEventKeyPressed, Label: "when key [key] pressed", Shape: "hat",
					ParamSlots: []ParamSlot{{Name: "key", Type: "string", Label: "key", Default: "space"}}},
				{Type: ir.BlockEventButtonClick, Label: "when [button] clicked", Shape: "hat",
					ParamSlots: []ParamSlot{{Name: "button", Type: "string", Label: "button", Default: "button1"}}},
				{Type: ir.BlockEventTimerTrigger, Label: "when timer > [seconds]", Shape: "hat",
					ParamSlots: []ParamSlot{{Name: "seconds", Type: "number", Label: "seconds", Default: float64(10)}}},
				{Type: ir.BlockEventWebhook, Label: "when [webhook] received", Shape: "hat",
					ParamSlots: []ParamSlot{{Name: "webhook", Type: "string", Label: "webhook path", Default: "/webhook"}}},
			},
		},
		{
			Category: ir.CategoryControl,
			Icon:     "⟳",
			Color:    "#FF8C00",
			Blocks: []BlockInfo{
				{Type: ir.BlockControlIf, Label: "if ◌ then", Shape: "c",
					ParamSlots: []ParamSlot{{Name: "condition", Type: "bool", Label: "condition", Required: true}}},
				{Type: ir.BlockControlIfElse, Label: "if ◌ then ... else ...", Shape: "c",
					ParamSlots: []ParamSlot{{Name: "condition", Type: "bool", Label: "condition", Required: true}}},
				{Type: ir.BlockControlRepeat, Label: "repeat [count] times", Shape: "c",
					ParamSlots: []ParamSlot{{Name: "count", Type: "number", Label: "count", Default: float64(10)}}},
				{Type: ir.BlockControlForever, Label: "forever", Shape: "c"},
				{Type: ir.BlockControlWhile, Label: "while ◌", Shape: "c",
					ParamSlots: []ParamSlot{{Name: "condition", Type: "bool", Label: "condition", Required: true}}},
				{Type: ir.BlockControlForEach, Label: "for each [item] in [list]", Shape: "c",
					ParamSlots: []ParamSlot{
						{Name: "item", Type: "string", Label: "variable name", Default: "item"},
						{Name: "list", Type: "string", Label: "list name", Default: "list"},
					}},
				{Type: ir.BlockControlWait, Label: "wait [seconds] seconds",
					ParamSlots: []ParamSlot{{Name: "seconds", Type: "number", Label: "seconds", Default: float64(1)}}},
				{Type: ir.BlockControlStop, Label: "stop"},
			},
		},
		{
			Category: ir.CategoryVar,
			Icon:     "◆",
			Color:    "#FF6B6B",
			Blocks: []BlockInfo{
				{Type: ir.BlockVarSet, Label: "set [var] to [value]",
					ParamSlots: []ParamSlot{
						{Name: "var", Type: "string", Label: "variable name", Default: "score"},
						{Name: "value", Type: "any", Label: "value", Default: float64(0)},
					}},
				{Type: ir.BlockVarChange, Label: "change [var] by [amount]",
					ParamSlots: []ParamSlot{
						{Name: "var", Type: "string", Label: "variable name", Default: "score"},
						{Name: "amount", Type: "number", Label: "amount", Default: float64(1)},
					}},
				{Type: ir.BlockVarGet, Label: "get [var]", Shape: "reporter",
					ParamSlots: []ParamSlot{{Name: "var", Type: "string", Label: "variable name", Default: "score"}}},
			},
		},
		{
			Category: ir.CategoryData,
			Icon:     "▤",
			Color:    "#4CAF50",
			Blocks: []BlockInfo{
				{Type: ir.BlockDataAddItem, Label: "add [item] to [list]",
					ParamSlots: []ParamSlot{
						{Name: "item", Type: "any", Label: "item", Default: "item"},
						{Name: "list", Type: "string", Label: "list name", Default: "list"},
					}},
				{Type: ir.BlockDataDeleteItem, Label: "delete [item] from [list]",
					ParamSlots: []ParamSlot{
						{Name: "item", Type: "any", Label: "item"},
						{Name: "list", Type: "string", Label: "list name", Default: "list"},
					}},
				{Type: ir.BlockDataLength, Label: "length of [list]", Shape: "reporter",
					ParamSlots: []ParamSlot{{Name: "list", Type: "string", Label: "list name", Default: "list"}}},
				{Type: ir.BlockDataItemAt, Label: "item [index] of [list]", Shape: "reporter",
					ParamSlots: []ParamSlot{
						{Name: "index", Type: "number", Label: "index", Default: float64(1)},
						{Name: "list", Type: "string", Label: "list name", Default: "list"},
					}},
			},
		},
		{
			Category: ir.CategoryLogic,
			Icon:     "◇",
			Color:    "#CC66FF",
			Blocks: []BlockInfo{
				{Type: ir.BlockLogicCompare, Label: "◌ = ◌", Shape: "boolean",
					ParamSlots: []ParamSlot{
						{Name: "left", Type: "any", Label: "left"},
						{Name: "op", Type: "string", Label: "operator", Default: "="},
						{Name: "right", Type: "any", Label: "right"},
					}},
				{Type: ir.BlockLogicCompare, Label: "◌ < ◌", Shape: "boolean",
					ParamSlots: []ParamSlot{
						{Name: "left", Type: "any", Label: "left"},
						{Name: "op", Type: "string", Label: "operator", Default: "<"},
						{Name: "right", Type: "any", Label: "right"},
					}},
				{Type: ir.BlockLogicCompare, Label: "◌ > ◌", Shape: "boolean",
					ParamSlots: []ParamSlot{
						{Name: "left", Type: "any", Label: "left"},
						{Name: "op", Type: "string", Label: "operator", Default: ">"},
						{Name: "right", Type: "any", Label: "right"},
					}},
				{Type: ir.BlockLogicAnd, Label: "◌ and ◌", Shape: "boolean",
					ParamSlots: []ParamSlot{
						{Name: "left", Type: "bool", Label: "left"},
						{Name: "right", Type: "bool", Label: "right"},
					}},
				{Type: ir.BlockLogicOr, Label: "◌ or ◌", Shape: "boolean",
					ParamSlots: []ParamSlot{
						{Name: "left", Type: "bool", Label: "left"},
						{Name: "right", Type: "bool", Label: "right"},
					}},
				{Type: ir.BlockLogicNot, Label: "not ◌", Shape: "boolean",
					ParamSlots: []ParamSlot{{Name: "operand", Type: "bool", Label: "operand"}}},
				{Type: ir.BlockLogicTrue, Label: "true", Shape: "boolean"},
				{Type: ir.BlockLogicFalse, Label: "false", Shape: "boolean"},
			},
		},
		{
			Category: ir.CategoryMath,
			Icon:     "◆",
			Color:    "#4D97FF",
			Blocks: []BlockInfo{
				{Type: ir.BlockMathAdd, Label: "◌ + ◌", Shape: "reporter",
					ParamSlots: []ParamSlot{
						{Name: "left", Type: "number", Label: "left", Default: float64(0)},
						{Name: "right", Type: "number", Label: "right", Default: float64(0)},
					}},
				{Type: ir.BlockMathSubtract, Label: "◌ - ◌", Shape: "reporter",
					ParamSlots: []ParamSlot{
						{Name: "left", Type: "number", Label: "left", Default: float64(0)},
						{Name: "right", Type: "number", Label: "right", Default: float64(0)},
					}},
				{Type: ir.BlockMathMultiply, Label: "◌ × ◌", Shape: "reporter",
					ParamSlots: []ParamSlot{
						{Name: "left", Type: "number", Label: "left", Default: float64(0)},
						{Name: "right", Type: "number", Label: "right", Default: float64(0)},
					}},
				{Type: ir.BlockMathDivide, Label: "◌ ÷ ◌", Shape: "reporter",
					ParamSlots: []ParamSlot{
						{Name: "left", Type: "number", Label: "left", Default: float64(0)},
						{Name: "right", Type: "number", Label: "right", Default: float64(0)},
					}},
				{Type: ir.BlockMathRandom, Label: "random [min] to [max]", Shape: "reporter",
					ParamSlots: []ParamSlot{
						{Name: "min", Type: "number", Label: "min", Default: float64(1)},
						{Name: "max", Type: "number", Label: "max", Default: float64(10)},
					}},
				{Type: ir.BlockMathRound, Label: "round [value]", Shape: "reporter",
					ParamSlots: []ParamSlot{{Name: "value", Type: "number", Label: "value", Default: float64(0)}}},
				{Type: ir.BlockMathNumber, Label: "[number]", Shape: "reporter",
					ParamSlots: []ParamSlot{{Name: "number", Type: "number", Label: "number", Default: float64(0)}}},
			},
		},
		{
			Category: ir.CategoryFunc,
			Icon:     "ƒ",
			Color:    "#8B5E3C",
			Blocks: []BlockInfo{
				{Type: ir.BlockFuncDefine, Label: "define [name] [params]", Shape: "c",
					ParamSlots: []ParamSlot{
						{Name: "name", Type: "string", Label: "function name", Default: "myFunction"},
						{Name: "params", Type: "string", Label: "parameters (comma-separated)", Default: ""},
					}},
				{Type: ir.BlockFuncCall, Label: "call [name]", Shape: "reporter",
					ParamSlots: []ParamSlot{{Name: "name", Type: "string", Label: "function name", Default: "myFunction"}}},
				{Type: ir.BlockFuncReturn, Label: "return [value]",
					ParamSlots: []ParamSlot{{Name: "value", Type: "any", Label: "value"}}},
			},
		},
		{
			Category: ir.CategoryIO,
			Icon:     "◉",
			Color:    "#AAAAAA",
			Blocks: []BlockInfo{
				{Type: ir.BlockIOPrint, Label: "print [message]",
					ParamSlots: []ParamSlot{{Name: "message", Type: "any", Label: "message", Default: "hello"}}},
				{Type: ir.BlockIOPrintVariable, Label: "print variable [var]",
					ParamSlots: []ParamSlot{{Name: "var", Type: "string", Label: "variable name", Default: "score"}}},
				{Type: ir.BlockIOShow, Label: "show [value]",
					ParamSlots: []ParamSlot{{Name: "value", Type: "any", Label: "value"}}},
				{Type: ir.BlockIODrawRect, Label: "draw rectangle [w] × [h]",
					ParamSlots: []ParamSlot{
						{Name: "width", Type: "number", Label: "width", Default: float64(50)},
						{Name: "height", Type: "number", Label: "height", Default: float64(50)},
					}},
			},
		},
		{
			Category: ir.CategoryWeb,
			Icon:     "◎",
			Color:    "#00BFFF",
			Blocks: []BlockInfo{
				{Type: ir.BlockWebRouteGet, Label: "GET [path] ▶ handler", Shape: "c",
					ParamSlots: []ParamSlot{
						{Name: "path", Type: "string", Label: "path", Default: "/api/items"},
					}},
				{Type: ir.BlockWebRoutePost, Label: "POST [path] ▶ handler", Shape: "c",
					ParamSlots: []ParamSlot{
						{Name: "path", Type: "string", Label: "path", Default: "/api/items"},
					}},
				{Type: ir.BlockWebRoutePut, Label: "PUT [path] ▶ handler", Shape: "c",
					ParamSlots: []ParamSlot{
						{Name: "path", Type: "string", Label: "path", Default: "/api/items/:id"},
					}},
				{Type: ir.BlockWebRouteDelete, Label: "DELETE [path] ▶ handler", Shape: "c",
					ParamSlots: []ParamSlot{
						{Name: "path", Type: "string", Label: "path", Default: "/api/items/:id"},
					}},
				{Type: ir.BlockWebSendJSON, Label: "send JSON [data]",
					ParamSlots: []ParamSlot{{Name: "data", Type: "any", Label: "data", Default: `{"status": "ok"}`}}},
				{Type: ir.BlockWebReadJSON, Label: "read request JSON → [variable]",
					ParamSlots: []ParamSlot{{Name: "variable", Type: "string", Label: "store in", Default: "data"}}},
				{Type: ir.BlockWebQueryParam, Label: "query param [name] → [variable]", Shape: "reporter",
					ParamSlots: []ParamSlot{
						{Name: "name", Type: "string", Label: "param name", Default: "id"},
						{Name: "variable", Type: "string", Label: "store in", Default: "id"},
					}},
				{Type: ir.BlockWebSetStatus, Label: "set status [code]",
					ParamSlots: []ParamSlot{{Name: "code", Type: "number", Label: "HTTP status", Default: float64(200)}}},
				{Type: ir.BlockWebSetHeader, Label: "set header [name] → [value]",
					ParamSlots: []ParamSlot{
						{Name: "name", Type: "string", Label: "header name", Default: "Content-Type"},
						{Name: "value", Type: "string", Label: "header value", Default: "application/json"},
					}},
				{Type: ir.BlockWebStartServer, Label: "start server on port [port]",
					ParamSlots: []ParamSlot{{Name: "port", Type: "number", Label: "port", Default: float64(8080)}}},
				{Type: ir.BlockWebServeStatic, Label: "serve static [dir] at [path]",
					ParamSlots: []ParamSlot{
						{Name: "dir", Type: "string", Label: "directory", Default: "./static"},
						{Name: "path", Type: "string", Label: "URL path", Default: "/static/"},
					}},
				{Type: ir.BlockWebCORS, Label: "enable CORS [origin]",
					ParamSlots: []ParamSlot{{Name: "origin", Type: "string", Label: "allowed origin", Default: "*"}}},
				{Type: ir.BlockWebDBQuery, Label: "query database [sql]",
					ParamSlots: []ParamSlot{{Name: "sql", Type: "string", Label: "SQL query", Default: "SELECT * FROM items"}}},
				{Type: ir.BlockWebSocket, Label: "WebSocket [path]", Shape: "c",
					ParamSlots: []ParamSlot{{Name: "path", Type: "string", Label: "path", Default: "/ws"}}},
				{Type: ir.BlockWebGet, Label: "GET [url] (client)", Shape: "c",
					ParamSlots: []ParamSlot{
						{Name: "url", Type: "string", Label: "URL", Default: "https://api.example.com"},
						{Name: "headers", Type: "any", Label: "headers"},
					}},
				{Type: ir.BlockWebPost, Label: "POST [url] (client)", Shape: "c",
					ParamSlots: []ParamSlot{
						{Name: "url", Type: "string", Label: "URL", Default: "https://api.example.com"},
						{Name: "body", Type: "any", Label: "body"},
					}},
				{Type: ir.BlockWebFetch, Label: "fetch [url] (client)", Shape: "reporter",
					ParamSlots: []ParamSlot{{Name: "url", Type: "string", Label: "URL", Default: "https://api.example.com"}}},
			},
		},
		{
			Category: ir.CategoryStrings,
			Icon:     "S",
			Color:    "#E91E63",
			Blocks: []BlockInfo{
				{Type: ir.BlockStringLength, Label: "length of [str]", Shape: "reporter",
					ParamSlots: []ParamSlot{{Name: "str", Type: "string", Label: "string", Default: "hello"}}},
				{Type: ir.BlockStringContains, Label: "[str] contains [substr]", Shape: "boolean",
					ParamSlots: []ParamSlot{
						{Name: "str", Type: "string", Label: "string", Default: "hello world"},
						{Name: "substr", Type: "string", Label: "substring", Default: "world"},
					}},
				{Type: ir.BlockStringReplace, Label: "replace [old] with [new] in [str]", Shape: "reporter",
					ParamSlots: []ParamSlot{
						{Name: "str", Type: "string", Label: "string", Default: "hello world"},
						{Name: "old", Type: "string", Label: "old", Default: "world"},
						{Name: "new", Type: "string", Label: "new", Default: "go"},
					}},
				{Type: ir.BlockStringSplit, Label: "split [str] by [delimiter]", Shape: "reporter",
					ParamSlots: []ParamSlot{
						{Name: "str", Type: "string", Label: "string", Default: "a,b,c"},
						{Name: "delimiter", Type: "string", Label: "delimiter", Default: ","},
					}},
				{Type: ir.BlockStringJoin, Label: "join [list] with [delimiter]", Shape: "reporter",
					ParamSlots: []ParamSlot{
						{Name: "list", Type: "any", Label: "list", Default: "list"},
						{Name: "delimiter", Type: "string", Label: "delimiter", Default: ","},
					}},
				{Type: ir.BlockStringUpper, Label: "uppercase [str]", Shape: "reporter",
					ParamSlots: []ParamSlot{{Name: "str", Type: "string", Label: "string", Default: "hello"}}},
				{Type: ir.BlockStringLower, Label: "lowercase [str]", Shape: "reporter",
					ParamSlots: []ParamSlot{{Name: "str", Type: "string", Label: "string", Default: "HELLO"}}},
				{Type: ir.BlockStringTrim, Label: "trim [str]", Shape: "reporter",
					ParamSlots: []ParamSlot{{Name: "str", Type: "string", Label: "string", Default: "  hello  "}}},
				{Type: ir.BlockStringSubstring, Label: "[str] from [start] to [end]", Shape: "reporter",
					ParamSlots: []ParamSlot{
						{Name: "str", Type: "string", Label: "string", Default: "hello"},
						{Name: "start", Type: "number", Label: "start", Default: float64(0)},
						{Name: "end", Type: "number", Label: "end", Default: float64(5)},
					}},
				{Type: ir.BlockStringIndex, Label: "index of [substr] in [str]", Shape: "reporter",
					ParamSlots: []ParamSlot{
						{Name: "str", Type: "string", Label: "string", Default: "hello world"},
						{Name: "substr", Type: "string", Label: "substring", Default: "world"},
					}},
			},
		},
		{
			Category: ir.CategoryOS,
			Icon:     "F",
			Color:    "#795548",
			Blocks: []BlockInfo{
				{Type: ir.BlockOSGetenv, Label: "get env [name]", Shape: "reporter",
					ParamSlots: []ParamSlot{{Name: "name", Type: "string", Label: "env var", Default: "HOME"}}},
				{Type: ir.BlockOSSetenv, Label: "set env [name] to [value]",
					ParamSlots: []ParamSlot{
						{Name: "name", Type: "string", Label: "env var", Default: "MY_VAR"},
						{Name: "value", Type: "string", Label: "value", Default: "my_value"},
					}},
				{Type: ir.BlockOSArgs, Label: "command args", Shape: "reporter"},
				{Type: ir.BlockOSExit, Label: "exit with code [code]",
					ParamSlots: []ParamSlot{{Name: "code", Type: "number", Label: "exit code", Default: float64(0)}}},
				{Type: ir.BlockOSFileRead, Label: "read file [path]", Shape: "reporter",
					ParamSlots: []ParamSlot{{Name: "path", Type: "string", Label: "file path", Default: "data.txt"}}},
				{Type: ir.BlockOSFileWrite, Label: "write [content] to [path]",
					ParamSlots: []ParamSlot{
						{Name: "content", Type: "string", Label: "content", Default: "hello"},
						{Name: "path", Type: "string", Label: "file path", Default: "out.txt"},
					}},
				{Type: ir.BlockOSFileDel, Label: "delete file [path]",
					ParamSlots: []ParamSlot{{Name: "path", Type: "string", Label: "file path", Default: "tmp.txt"}}},
				{Type: ir.BlockOSMkdir, Label: "create directory [path]",
					ParamSlots: []ParamSlot{{Name: "path", Type: "string", Label: "directory path", Default: "mydir"}}},
			},
		},
		{
			Category: ir.CategoryConv,
			Icon:     "⇄",
			Color:    "#9E9E9E",
			Blocks: []BlockInfo{
				{Type: ir.BlockConvIntToString, Label: "[value] as string", Shape: "reporter",
					ParamSlots: []ParamSlot{{Name: "value", Type: "number", Label: "number", Default: float64(42)}}},
				{Type: ir.BlockConvStringToInt, Label: "[value] as number", Shape: "reporter",
					ParamSlots: []ParamSlot{{Name: "value", Type: "string", Label: "string", Default: "42"}}},
				{Type: ir.BlockConvFloatToInt, Label: "round [value]", Shape: "reporter",
					ParamSlots: []ParamSlot{{Name: "value", Type: "number", Label: "number", Default: float64(3.7)}}},
				{Type: ir.BlockConvStringToBool, Label: "[value] as bool", Shape: "reporter",
					ParamSlots: []ParamSlot{{Name: "value", Type: "string", Label: "string", Default: "true"}}},
			},
		},
		{
			Category: ir.CategoryTime,
			Icon:     "⏱",
			Color:    "#00BCD4",
			Blocks: []BlockInfo{
				{Type: ir.BlockTimeNow, Label: "current time", Shape: "reporter"},
				{Type: ir.BlockTimeUnix, Label: "unix timestamp", Shape: "reporter"},
				{Type: ir.BlockTimeFormat, Label: "format [time] as [format]", Shape: "reporter",
					ParamSlots: []ParamSlot{
						{Name: "time", Type: "string", Label: "time string", Default: "2006-01-02"},
						{Name: "format", Type: "string", Label: "format", Default: "2006-01-02 15:04:05"},
					}},
			},
		},
		{
			Category: ir.CategoryLog,
			Icon:     "N",
			Color:    "#607D8B",
			Blocks: []BlockInfo{
				{Type: ir.BlockLogDebug, Label: "debug [message]",
					ParamSlots: []ParamSlot{{Name: "message", Type: "any", Label: "message", Default: "debug msg"}}},
				{Type: ir.BlockLogInfo, Label: "info [message]",
					ParamSlots: []ParamSlot{{Name: "message", Type: "any", Label: "message", Default: "info msg"}}},
				{Type: ir.BlockLogWarn, Label: "warn [message]",
					ParamSlots: []ParamSlot{{Name: "message", Type: "any", Label: "message", Default: "warn msg"}}},
				{Type: ir.BlockLogError, Label: "error [message]",
					ParamSlots: []ParamSlot{{Name: "message", Type: "any", Label: "message", Default: "error msg"}}},
			},
		},
		{
			Category: ir.CategorySort,
			Icon:     "⇕",
			Color:    "#3F51B5",
			Blocks: []BlockInfo{
				{Type: ir.BlockSortList, Label: "sort [list]", Shape: "reporter",
					ParamSlots: []ParamSlot{{Name: "list", Type: "any", Label: "list", Default: "list"}}},
				{Type: ir.BlockSortListReverse, Label: "reverse sort [list]", Shape: "reporter",
					ParamSlots: []ParamSlot{{Name: "list", Type: "any", Label: "list", Default: "list"}}},
			},
		},
		{
			Category: ir.CategoryError,
			Icon:     "⚠",
			Color:    "#F44336",
			Blocks: []BlockInfo{
				{Type: ir.BlockErrorNew, Label: "error [message]", Shape: "reporter",
					ParamSlots: []ParamSlot{{Name: "message", Type: "string", Label: "message", Default: "something went wrong"}}},
				{Type: ir.BlockErrorCheck, Label: "check error [err]",
					ParamSlots: []ParamSlot{{Name: "err", Type: "any", Label: "error"}}},
			},
		},
		{
			Category: ir.CategoryList,
			Icon:     "☰",
			Color:    "#8BC34A",
			Blocks: []BlockInfo{
				{Type: ir.BlockListNew, Label: "new list", Shape: "reporter"},
				{Type: ir.BlockListPush, Label: "push [item] to [list]",
					ParamSlots: []ParamSlot{
						{Name: "item", Type: "any", Label: "item", Default: "item"},
						{Name: "list", Type: "string", Label: "list var", Default: "l"},
					}},
				{Type: ir.BlockListPop, Label: "pop from [list]", Shape: "reporter",
					ParamSlots: []ParamSlot{{Name: "list", Type: "string", Label: "list var", Default: "l"}}},
				{Type: ir.BlockListFront, Label: "front of [list]", Shape: "reporter",
					ParamSlots: []ParamSlot{{Name: "list", Type: "string", Label: "list var", Default: "l"}}},
				{Type: ir.BlockListBack, Label: "back of [list]", Shape: "reporter",
					ParamSlots: []ParamSlot{{Name: "list", Type: "string", Label: "list var", Default: "l"}}},
			},
		},
		{
			Category: ir.CategorySync,
			Icon:     "R",
			Color:    "#FF9800",
			Blocks: []BlockInfo{
				{Type: ir.BlockSyncMutexNew, Label: "new mutex", Shape: "reporter"},
				{Type: ir.BlockSyncMutexLock, Label: "lock [mutex]",
					ParamSlots: []ParamSlot{{Name: "mutex", Type: "string", Label: "mutex var", Default: "m"}}},
				{Type: ir.BlockSyncMutexUnlock, Label: "unlock [mutex]",
					ParamSlots: []ParamSlot{{Name: "mutex", Type: "string", Label: "mutex var", Default: "m"}}},
				{Type: ir.BlockSyncWgNew, Label: "new waitgroup", Shape: "reporter"},
				{Type: ir.BlockSyncWgAdd, Label: "[wg] add [delta]",
					ParamSlots: []ParamSlot{
						{Name: "wg", Type: "string", Label: "waitgroup var", Default: "wg"},
						{Name: "delta", Type: "number", Label: "delta", Default: float64(1)},
					}},
				{Type: ir.BlockSyncWgDone, Label: "[wg] done",
					ParamSlots: []ParamSlot{{Name: "wg", Type: "string", Label: "waitgroup var", Default: "wg"}}},
				{Type: ir.BlockSyncWgWait, Label: "[wg] wait",
					ParamSlots: []ParamSlot{{Name: "wg", Type: "string", Label: "waitgroup var", Default: "wg"}}},
			},
		},
	}
}

func FindBlockInfo(btype ir.BlockType) *BlockInfo {
	for _, cat := range PaletteWithCustom() {
		for _, b := range cat.Blocks {
			if b.Type == btype {
				return &b
			}
		}
	}
	return nil
}

var customBlocks []BlockInfo

func RegisterCustomBlock(b BlockInfo) {
	for i, cb := range customBlocks {
		if cb.Type == b.Type {
			customBlocks[i] = b
			return
		}
	}
	customBlocks = append(customBlocks, b)
}

func PaletteWithCustom() []CategoryInfo {
	result := Palette()
	if len(customBlocks) > 0 {
		result = append(result, CategoryInfo{
			Category: ir.Category("custom"),
			Icon:     "+",
			Color:    "#AAAAAA",
			Blocks:   customBlocks,
		})
	}
	return result
}

func FindCategory(btype ir.BlockType) *CategoryInfo {
	for _, cat := range Palette() {
		for _, b := range cat.Blocks {
			if b.Type == btype {
				return &cat
			}
		}
	}
	return nil
}
