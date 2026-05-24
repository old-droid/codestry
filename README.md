# Codestry

A block-based visual programming environment that compiles to Go.

## Quick Start

```
go build -o codestry .
./codestry
```

Press `p` to open the palette and type a number to add a block. Press `i` for inspector mode, then `↑↓` to select a block and `Enter` to edit its parameters. Press `r` to run.

---

## Key Bindings

| Key | Action |
|-----|--------|
| `↑` `↓` | Select previous/next block |
| `i` | Toggle inspector mode (for block editing) |
| `Enter` | Start program / step execution; confirm edit or palette selection |
| `Esc` | Exit inspector mode / close palette |
| `p` | Toggle block palette |
| `0`-`9` | Type a palette number to add a block (when palette is open) |
| `d` | Delete selected block |
| `s` | Stop execution |
| `R` | Reset program state |
| `e` | Export current program as Go source code |
| `g` | Import Go source file (`.go` → blocks) |
| `o` | Import JSON project file |
| `l` | Reload custom blocks from `blocks/` directory |
| `+` / `-` | Increase / decrease execution speed |
| `PgUp` / `PgDn` | Scroll palette up / down |
| `Home` | Scroll palette to top |
| `End` | Scroll palette to bottom |
| `q` / `Ctrl+C` | Quit |

---

## Inspector Mode

Press `i` to toggle inspector mode. When active:

1. **Select a block** with `↑` / `↓` — the selected block is highlighted
2. **Press `Enter`** to open the edit view for that block
3. Edit each parameter — type a new value and press `Enter` to confirm, or `Esc` to cancel
4. Press `Esc` again to exit inspector mode

Inspector mode is how you modify block parameters (variable names, numbers, strings, conditions, etc.).

---

## Blocks

### Categories

| Category | Icon | Color | Blocks |
|----------|------|-------|--------|
| Events | ⚑ | Yellow | `when program starts`, `when key pressed`, `when button clicked`, `when timer >`, `when webhook received` |
| Control | ⟳ | Orange | `if`, `if/else`, `repeat`, `forever`, `while`, `for each`, `wait`, `stop` |
| Variables | ◆ | Red | `set [var] to [value]`, `change [var] by [amount]`, `get [var]` |
| Data | ▤ | Green | `add item to list`, `delete item from list`, `length of list`, `item at index` |
| Logic | ◇ | Purple | `=`, `<`, `>`, `and`, `or`, `not`, `true`, `false` |
| Math | ◆ | Blue | `+`, `-`, `×`, `÷`, `random`, `round`, `[number]` |
| Functions | ƒ | Brown | `define function`, `call function`, `return` |
| I/O | ◉ | Gray | `print [message]`, `print variable [var]`, `show [value]`, `draw rectangle` |
| Web | ◎ | Cyan | `GET/PUT/POST/DELETE route`, `send/read JSON`, `query param`, `set status/header`, `start server`, `serve static`, `CORS`, `database query`, `WebSocket`, HTTP client blocks |
| Strings | S | Pink | `length`, `contains`, `replace`, `split`, `join`, `upper`, `lower`, `trim`, `substring`, `index of` |
| OS | F | Brown | `get/set env`, `command args`, `exit`, `read/write file`, `create directory`, `delete file` |
| Conversion | ⇄ | Gray | `as string`, `as number`, `round`, `as bool` |
| Time | ⏱ | Teal | `current time`, `unix timestamp`, `format time` |
| Logging | N | Blue-gray | `debug`, `info`, `warn`, `error` |
| Sort | ⇕ | Indigo | `sort list`, `reverse sort list` |
| Error | ⚠ | Red | `error [message]`, `check error` |
| Lists | ☰ | Green | `new list`, `push`, `pop`, `front`, `back` |
| Sync | R | Orange | `new mutex`, `lock/unlock`, `new waitgroup`, `add/done/wait` |

### Block Shapes

- **Hat** — Starting blocks (e.g. `when program starts`). Program execution begins here.
- **Stack** — Standard action blocks. Snap together in sequence.
- **C-shape** — Container blocks that hold nested blocks inside (e.g. `if`, `repeat`).
- **Boolean** — Boolean-valued expressions (e.g. `=`, `>`, `and`).
- **Reporter** — Value-returning expressions (e.g. `+`, `get [var]`, `[number]`).

---

## Custom Blocks

Create a `.json` file in the `blocks/` directory. Press `l` to reload.

### Basic Custom Block

```json
{
  "type": "greet",
  "label": "greet [name]",
  "params": [
    {"name": "name", "type": "string", "default": "World"}
  ]
}
```

### Reporter Custom Block (returns a value)

```json
{
  "type": "double_it",
  "label": "double [num]",
  "params": [
    {"name": "num", "type": "number", "default": 1}
  ],
  "shape": "reporter"
}
```

### Parameter Types

| Type | JSON value |
|------|------------|
| `string` | Text (e.g. `"hello"`) |
| `number` | Number (e.g. `42`) |
| `bool` | Boolean (`true` / `false`) |
| `any` | Accepts any type |

### Shape Values

| Shape | Description |
|-------|-------------|
| *(omitted)* | Standard stack block |
| `"reporter"` | Value-returning block |
| `"boolean"` | Boolean expression |
| `"hat"` | Event/trigger block |
| `"c"` | Container block (for nested blocks) |

---

## Custom Modules

For more advanced scenarios, create a `module.json` manifest alongside source files.

### Module Structure

```
mymodule/
├── module.json
└── blocks/ (optional)
```

### module.json

```json
{
  "name": "mymodule",
  "version": "1.0.0",
  "description": "My custom module",
  "blocks": [
    {
      "type": "my_block_type",
      "label": "my block [param]",
      "category": "custom",
      "param_slots": [
        {"name": "param", "type": "string", "default": "hello"}
      ],
      "generator": "doSomething(${param})"
    }
  ],
  "dependencies": ["module-a", "module-b"],
  "source_files": ["helper.go"]
}
```

### Block Definition Fields

| Field | Required | Description |
|-------|----------|-------------|
| `type` | Yes | Unique block type identifier |
| `label` | Yes | Display label; `[name]` inserts parameter slots |
| `category` | No | Category grouping (default: `"custom"`) |
| `param_slots` | No | Array of parameter definitions |
| `generator` | No | Go code template for this block |
| `shape` | No | Shape: `"reporter"`, `"boolean"`, `"hat"`, `"c"` |

### Parameter Slot Fields

| Field | Required | Description |
|-------|----------|-------------|
| `name` | Yes | Parameter name used in `[name]` slots in the label |
| `type` | Yes | `"string"`, `"number"`, `"bool"`, or `"any"` |
| `block_type` | No | Restrict to a specific block type |
| `default` | No | Default value |
| `required` | No | Whether the parameter must be set (default: `false`) |

---

## Import & Export

### Import Go Source (`g`)

Press `g` and enter a file path to convert a Go source file into blocks.

**Supported constructs:**

- `package main`, `func main()` — entry point
- `var` / `:=` — variable declarations
- `=` — variable assignment
- `+=`, `-=`, `*=` — compound assignment
- `fmt.Println(...)` — print block
- `if`, `for` — control flow blocks
- `time.Sleep(...)` — wait block
- Arithmetic operators (`+`, `-`, `*`, `/`)

### Import JSON Project (`o`)

Press `o` and enter a file path to load a JSON-exported program.

### Export Code (`e`)

Press `e` to view the Go code generated from your blocks. The code is displayed in the terminal.

---

## Execution

1. Press **`Enter`** to start the program. Execution begins from all hat blocks (e.g. `when program starts`).
2. While running, press **`Enter`** again to single-step through blocks.
3. Press **`s`** to stop execution.
4. Press **`R`** (Shift+R) to reset the program state (clears variables and console).
5. Use **`+`** / **`-`** to adjust execution speed (1=slow, 10=fast).

Output appears in the **Console** panel at the bottom of the screen.

---

## Tips

- Hold down a number key (e.g. `3`) in the palette to quickly add multiple blocks of that type.
- Use `print variable [var]` to output a variable's current value to the console.
- Custom blocks are loaded from all `blocks/*.json` files at startup. Press `l` to reload without restarting.
- Inspector mode (`i`) + `Enter` is the primary way to edit block parameters.
