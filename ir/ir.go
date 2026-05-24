package ir

import "encoding/json"

const SchemaVersion = "1.0"

type BlockType string

const (
	BlockEventProgramStart BlockType = "event_program_start"
	BlockEventKeyPressed   BlockType = "event_key_pressed"
	BlockEventButtonClick  BlockType = "event_button_clicked"
	BlockEventTimerTrigger BlockType = "event_timer_trigger"
	BlockEventWebhook      BlockType = "event_webhook"

	BlockControlIf         BlockType = "control_if"
	BlockControlIfElse     BlockType = "control_if_else"
	BlockControlRepeat     BlockType = "control_repeat"
	BlockControlForever    BlockType = "control_forever"
	BlockControlWhile      BlockType = "control_while"
	BlockControlForEach    BlockType = "control_for_each"
	BlockControlWait       BlockType = "control_wait"
	BlockControlStop       BlockType = "control_stop"

	BlockVarSet            BlockType = "var_set"
	BlockVarChange         BlockType = "var_change"
	BlockVarGet            BlockType = "var_get"

	BlockDataAddItem       BlockType = "data_add_item"
	BlockDataDeleteItem    BlockType = "data_delete_item"
	BlockDataLength        BlockType = "data_length"
	BlockDataItemAt        BlockType = "data_item_at"

	BlockLogicCompare      BlockType = "logic_compare"
	BlockLogicAnd          BlockType = "logic_and"
	BlockLogicOr           BlockType = "logic_or"
	BlockLogicNot          BlockType = "logic_not"
	BlockLogicTrue         BlockType = "logic_true"
	BlockLogicFalse        BlockType = "logic_false"
	BlockLogicContains     BlockType = "logic_contains"

	BlockMathAdd           BlockType = "math_add"
	BlockMathSubtract      BlockType = "math_subtract"
	BlockMathMultiply      BlockType = "math_multiply"
	BlockMathDivide        BlockType = "math_divide"
	BlockMathRandom        BlockType = "math_random"
	BlockMathRound         BlockType = "math_round"
	BlockMathNumber        BlockType = "math_number"

	BlockFuncDefine        BlockType = "func_define"
	BlockFuncCall          BlockType = "func_call"
	BlockFuncReturn        BlockType = "func_return"

	BlockIOPrint           BlockType = "io_print"
	BlockIOPrintVariable   BlockType = "io_print_variable"
	BlockIOShow            BlockType = "io_show"
	BlockIODrawRect        BlockType = "io_draw_rect"
	BlockIOSendMessage     BlockType = "io_send_message"

	BlockWebGet            BlockType = "web_get"
	BlockWebPost           BlockType = "web_post"
	BlockWebPut            BlockType = "web_put"
	BlockWebDelete         BlockType = "web_delete"
	BlockWebFetch          BlockType = "web_fetch"
	BlockWebSocket         BlockType = "web_websocket"

	BlockWebRouteGet       BlockType = "web_route_get"
	BlockWebRoutePost      BlockType = "web_route_post"
	BlockWebRoutePut       BlockType = "web_route_put"
	BlockWebRouteDelete    BlockType = "web_route_delete"
	BlockWebSendJSON       BlockType = "web_send_json"
	BlockWebReadJSON       BlockType = "web_read_json"
	BlockWebQueryParam     BlockType = "web_query_param"
	BlockWebSetStatus      BlockType = "web_set_status"
	BlockWebSetHeader      BlockType = "web_set_header"
	BlockWebStartServer    BlockType = "web_start_server"
	BlockWebServeStatic    BlockType = "web_serve_static"
	BlockWebCORS           BlockType = "web_cors"
	BlockWebDBQuery        BlockType = "web_db_query"
	BlockWebRequestData    BlockType = "web_request_data"

	BlockStringLiteral     BlockType = "string_literal"

	BlockStringLength     BlockType = "string_length"
	BlockStringContains   BlockType = "string_contains"
	BlockStringReplace    BlockType = "string_replace"
	BlockStringSplit      BlockType = "string_split"
	BlockStringJoin       BlockType = "string_join"
	BlockStringUpper      BlockType = "string_uppercase"
	BlockStringLower      BlockType = "string_lowercase"
	BlockStringTrim       BlockType = "string_trim"
	BlockStringSubstring  BlockType = "string_substring"
	BlockStringIndex      BlockType = "string_index"

	BlockOSGetenv   BlockType = "os_getenv"
	BlockOSSetenv   BlockType = "os_setenv"
	BlockOSArgs     BlockType = "os_args"
	BlockOSExit     BlockType = "os_exit"
	BlockOSFileRead  BlockType = "os_file_read"
	BlockOSFileWrite BlockType = "os_file_write"
	BlockOSFileDel   BlockType = "os_file_delete"
	BlockOSMkdir    BlockType = "os_mkdir"
	BlockOSListDir  BlockType = "os_list_dir"

	BlockConvIntToString   BlockType = "conv_int_to_string"
	BlockConvStringToInt   BlockType = "conv_string_to_int"
	BlockConvFloatToInt    BlockType = "conv_float_to_int"
	BlockConvStringToBool  BlockType = "conv_string_to_bool"

	BlockTimeNow     BlockType = "time_now"
	BlockTimeFormat  BlockType = "time_format"
	BlockTimeUnix    BlockType = "time_unix"

	BlockLogDebug   BlockType = "log_debug"
	BlockLogInfo    BlockType = "log_info"
	BlockLogWarn    BlockType = "log_warn"
	BlockLogError   BlockType = "log_error"

	BlockSortList        BlockType = "sort_list"
	BlockSortListReverse BlockType = "sort_list_reverse"

	BlockErrorNew   BlockType = "error_new"
	BlockErrorCheck BlockType = "error_check"

	BlockListNew    BlockType = "list_new"
	BlockListPush   BlockType = "list_push"
	BlockListPop    BlockType = "list_pop"
	BlockListFront  BlockType = "list_front"
	BlockListBack   BlockType = "list_back"

	BlockSyncMutexNew     BlockType = "sync_mutex_new"
	BlockSyncMutexLock    BlockType = "sync_mutex_lock"
	BlockSyncMutexUnlock  BlockType = "sync_mutex_unlock"
	BlockSyncWgNew        BlockType = "sync_wg_new"
	BlockSyncWgAdd        BlockType = "sync_wg_add"
	BlockSyncWgDone       BlockType = "sync_wg_done"
	BlockSyncWgWait       BlockType = "sync_wg_wait"
)

type ValueType string

const (
	ValueNumber ValueType = "number"
	ValueString ValueType = "string"
	ValueBool   ValueType = "bool"
	ValueVar    ValueType = "var"
	ValueBinary ValueType = "binary_op"
	ValueList   ValueType = "list"
	ValueFuncCall ValueType = "func_call_value"
)

type Category string

const (
	CategoryEvents  Category = "Events"
	CategoryControl Category = "Control"
	CategoryVar     Category = "Variables"
	CategoryData    Category = "Data"
	CategoryLogic   Category = "Logic"
	CategoryMath    Category = "Math"
	CategoryFunc    Category = "Functions"
	CategoryIO      Category = "IO"
	CategoryWeb     Category = "Web"
	CategoryUI      Category = "UI"
	CategoryStrings Category = "Strings"
	CategoryOS      Category = "OS"
	CategoryConv    Category = "Conversion"
	CategoryTime    Category = "Time"
	CategoryLog     Category = "Log"
	CategorySort    Category = "Sort"
	CategoryError   Category = "Errors"
	CategoryList    Category = "Lists"
	CategorySync    Category = "Sync"
)

type Program struct {
	Version   string              `json:"version"`
	Project   ProjectInfo         `json:"project"`
	Blocks    []*Block            `json:"blocks"`
	Variables map[string]Variable `json:"variables,omitempty"`
	Functions map[string]Function `json:"functions,omitempty"`
}

type ProjectInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type Block struct {
	ID      string                 `json:"id"`
	Type    BlockType              `json:"type"`
	X       int                    `json:"x,omitempty"`
	Y       int                    `json:"y,omitempty"`
	Comment string                 `json:"comment,omitempty"`
	Next    string                 `json:"next,omitempty"`
	Params  map[string]interface{} `json:"params,omitempty"`
}

type Variable struct {
	DefaultValue *Value `json:"default_value,omitempty"`
}

type Function struct {
	Params []string `json:"params"`
	Body   []string `json:"body"`
}

type Value struct {
	Type  ValueType `json:"type"`
	Value interface{} `json:"value,omitempty"`
	Name  string      `json:"name,omitempty"`
	Op    string      `json:"op,omitempty"`
	Left  *Value      `json:"left,omitempty"`
	Right *Value      `json:"right,omitempty"`
	Items []*Value    `json:"items,omitempty"`
}

func NewProgram(name string) *Program {
	return &Program{
		Version:   SchemaVersion,
		Project:   ProjectInfo{Name: name, Description: ""},
		Blocks:    make([]*Block, 0),
		Variables: make(map[string]Variable),
		Functions: make(map[string]Function),
	}
}

func (p *Program) AddBlock(b *Block) {
	p.Blocks = append(p.Blocks, b)
}

func (p *Program) FindBlock(id string) *Block {
	for _, b := range p.Blocks {
		if b.ID == id {
			return b
		}
	}
	return nil
}

func (p *Program) ToJSON() (string, error) {
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (p *Program) FromJSON(data string) error {
	return json.Unmarshal([]byte(data), p)
}

func NewBlock(id string, btype BlockType, x, y int) *Block {
	return &Block{
		ID:     id,
		Type:   btype,
		X:      x,
		Y:      y,
		Params: make(map[string]interface{}),
	}
}

func NumberValue(n float64) *Value {
	return &Value{Type: ValueNumber, Value: n}
}

func StringValue(s string) *Value {
	return &Value{Type: ValueString, Value: s}
}

func BoolValue(b bool) *Value {
	return &Value{Type: ValueBool, Value: b}
}

func VarValue(name string) *Value {
	return &Value{Type: ValueVar, Name: name}
}

func BinaryOp(op string, left, right *Value) *Value {
	return &Value{Type: ValueBinary, Op: op, Left: left, Right: right}
}
