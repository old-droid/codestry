# Codestry — Visual Block Editor for Go

> "As easy as Scratch, as powerful as Go."

## Philosophy

Codestry is a block-based visual programming environment that generates idiomatic Go code. It completely abstracts Go's type system, package management, memory model, and syntax — the user only needs to understand **fundamental programming concepts**: sequence, conditions, loops, variables, functions, events, and data flow.

**No typing. No Go knowledge required. Just connect blocks.**

---

## 1. Core Concepts

### 1.1 Blocks

Blocks are visual primitives that snap together like puzzle pieces. Each block has:
- A **shape** (connector points: top/bottom for statement chains, left/right for expressions)
- A **color-coded category**
- **Parameter slots** (dimmples / scoops) for values or sub-blocks
- A **label** in plain English

No block exposes Go-specific details. A block is always labeled in natural language.

**Category colors (Scratch-inspired):**

| Category       | Color      | Examples                              |
|----------------|------------|---------------------------------------|
| Events         | 🟡 Yellow  | `when program starts`                 |
| Control        | 🟠 Orange  | `repeat`, `if ... then`, `wait`       |
| Variables      | 🔴 Red     | `set score to 5`, `change speed by 1` |
| Data / Lists   | 🟢 Green   | `add item to list`, `length of list`  |
| Logic          | 🟣 Purple  | `=`, `<`, `and`, `or`, `not`          |
| Math           | 🔵 Blue    | `+`, `-`, `random`, `round`           |
| Functions      | 🟤 Brown   | `define jump`, `call jump`            |
| IO / Events    | ⚪ Gray     | `on click`, `on key pressed`          |
| Web / Network  | 🔷 Cyan     | `fetch URL`, `send message`           |
| UI / Display   | 🩷 Pink     | `show`, `print`, `draw rectangle`     |

> No "int", "string", "struct", "interface", "package", "import", "goroutine", "channel", "pointer", "nil", "error", "defer", "go", "select" — none of these exist in the user's world.

### 1.2 The Canvas (Workspace)

A free-form 2D canvas where blocks are placed, snapped, and organized. Features:
- **Infinite scroll / pan** (arrow keys or click-drag background)
- **Snap guides** — blocks glow when near a valid connection point
- **Auto-arrange** — one-keystroke tidy layout
- **Zoom** — `ctrl+scroll` to zoom in/out
- **Minimap** — small overview in bottom-right corner
- **Backpack** — save/copy blocks between projects (persistent across sessions)

### 1.3 Block Palette (Sidebar)

Left sidebar listing all available blocks by category. Drag from palette onto canvas.

- Categories are collapsible sections
- Search bar filters blocks by name
- Recently used blocks at top
- Favorites (pin a block)

### 1.4 Inspector Panel

Right sidebar that appears when a block is selected:
- Shows block's parameters with **GUI controls** (sliders, toggles, dropdowns, color pickers)
- Example: a `repeat` block shows a number slider for the count
- Example: an `if` block shows a boolean expression slot
- No text input fields (except naming variables/functions)

---

## 2. Block Types & Shapes

### 2.1 Hat Blocks (Events)

Trigger execution. Top is rounded (no connector above). Bottom has a bump.

```
┌──────────────┐
│ ⚑ when program│
│   starts      │
└──────────────┘
     ↓
```

Examples:
- `when program starts`
- `when key [space] pressed`
- `when [button] clicked`
- `when timer > [10]`
- `when [webhook] received`

### 2.2 Stack Blocks (Statements)

Top bump and bottom notch — chain vertically.

```
┌──────────────────┐
│ set [score] to [5]│
└──────────────────┘
```

Examples:
- `set [var] to [value]`
- `change [var] by [1]`
- `add [item] to [list]`
- `delete [item] from [list]`
- `print [message]`
- `wait [1] seconds`
- `return [value]`

### 2.3 C-Shape Blocks (Control Flow)

Wrap around inner blocks. Top bump, bottom notch, plus a C-shaped cavity.

```
┌─────────────────────┐
│ if ◌───────────◌ then│
│ ┌─────────────────┐  │
│ │   inner blocks   │  │
│ └─────────────────┘  │
│ else                 │
│ ┌─────────────────┐  │
│ │   else blocks   │  │
│ └─────────────────┘  │
└─────────────────────┘
```

Examples:
- `if ◌ then ... else ...`
- `repeat [10] times ...`
- `forever ...`
- `while ◌ ...`
- `for each [item] in [list] ...`

### 2.4 Reporter Blocks (Expressions / Values)

Rounded edges. Fit into dimmples (oval slots) of other blocks.

```
┌───────────┐
│  5 + 3    │
└───────────┘
```

Examples:
- `[5]` (number literal)
- `[hello]` (string literal)
- `[score]` (variable read)
- `[true]` / `[false]`
- `random [1] to [10]`
- `length of [list]`
- `item [1] of [list]`

### 2.5 Boolean Blocks (Conditions)

Hexagonal shape. Fit into boolean dimmples.

```
  ╱─────────╲
╱   a > b     ╲
╲───────────╱
  ╲─────────╱
```

Examples:
- `=`, `<`, `>`, `≤`, `≥`
- `and`, `or`, `not`
- `contains [list] [item]`

### 2.6 Function Definition Blocks

Define custom blocks (procedures). User names the function and adds parameters.

```
┌──────────────────────────┐
│ define [jump] [height]   │
│ ┌────────────────────┐   │
│ │   body blocks      │   │
│ └────────────────────┘   │
└──────────────────────────┘
```

### 2.7 Web / Network Blocks

Special blocks for HTTP, WebSocket, etc.

```
┌──────────────────────────────┐
│ GET [https://api.example.com]│
│ headers: [▼]                 │
│ ┌────────────────────────┐   │
│ │ on response:           │   │
│ │   ...blocks...         │   │
│ └────────────────────────┘   │
└──────────────────────────────┘
```

---

## 3. Interactivity & Feedback

### 3.1 Live Preview Panel

Bottom-right panel showing real-time output:
- **Console** — `print` block output appears immediately
- **Canvas (visual)** — `draw` / `show` blocks render graphics
- **Variable watchers** — live values of all variables

### 3.2 Step-by-Step Execution

Playback controls in the header:
- ▶️ **Run** — execute full program
- ⏸️ **Pause** — pause at current block
- ⏭️ **Step** — execute one block at a time
- 🔄 **Reset** — reset all state
- **Speed slider** — slow down execution to watch block-by-block

When stepping, the **currently executing block is highlighted** with a yellow glow.

### 3.3 Error Feedback

Errors are shown visually — never as text stack traces:
- A red border pulses around the block that caused the error
- A tooltip with plain-English explanation: *"You tried to add text to a number"*
- The engine auto-fixes common mistakes (e.g., wraps string in `strconv`)

### 3.4 Green Flag / Stop Sign

Scratch-style clickable green flag ▶️ to start, red stop ⏹️ to halt.

---

## 4. Architecture — The Core Engine

The engine is written in **Go** and has four layers:

```
┌─────────────────────────────────────┐
│         TUI Frontend (Bubble Tea)   │
│   Lip Gloss styling, Bubbles       │
│   Block rendering, drag & drop     │
└──────────────┬──────────────────────┘
               │ Blocks
               ▼
┌──────────────────────────────────────┐
│  1. BLOCK PARSER                     │
│     Blocks → Codestry IR (JSON)      │
│     Human-readable, lossless         │
└──────────────┬───────────────────────┘
               │ IR JSON
               ▼
┌──────────────────────────────────────┐
│  2. CODE GENERATOR                   │
│     IR → raw Go AST                  │
│     Handles Go abstractions          │
│     (auto-imports, auto-types,       │
│      auto-package, auto-main)        │
└──────────────┬───────────────────────┘
               │ Raw Go AST
               ▼
┌──────────────────────────────────────┐
│  3. TYPE INFERENCER & FORMATTER      │
│     Infers types, corrects errors    │
│     `go fmt` → clean Go code         │
└──────────────┬───────────────────────┘
               │ Formatted Go code
               ▼
┌──────────────────────────────────────┐
│  4. DYNAMIC MODULE ENGINE            │
│     On-the-fly module generation     │
│     via OpenCode AI                  │
└──────────────────────────────────────┘
```

### 4.1 Block Parser

Takes the visual block tree from the TUI and produces a JSON IR:

```json
{
  "blocks": [
    {
      "id": "block_1",
      "type": "event_program_start",
      "next": "block_2"
    },
    {
      "id": "block_2",
      "type": "control_if",
      "condition": {
        "type": "comparison",
        "op": ">",
        "left": { "type": "var", "name": "score" },
        "right": { "type": "number", "value": 10 }
      },
      "then": ["block_3"],
      "else": [],
      "next": "block_4"
    },
    {
      "id": "block_3",
      "type": "var_set",
      "name": "score",
      "value": {
        "type": "binary_op",
        "op": "+",
        "left": { "type": "var", "name": "score" },
        "right": { "type": "number", "value": 1 }
      }
    },
    {
      "id": "block_4",
      "type": "control_repeat",
      "count": { "type": "number", "value": 3 },
      "body": ["block_5"]
    },
    {
      "id": "block_5",
      "type": "io_print",
      "message": { "type": "string", "value": "hello" }
    }
  ]
}
```

The IR is:
- **Lossless** — round-trips to the same visual blocks
- **Human-readable** — any Go developer can read/edit it
- **Versioned** — schema version field for forward-compat

### 4.2 Code Generator

The generator reads the IR and produces a Go AST (not raw text). It handles ALL Go-specific concerns:

- Auto-creates `package main` with `import` block
- Auto-main function wrapping `when program starts`
- Auto-imports all needed stdlib packages (`fmt`, `net/http`, `strconv`, `math/rand`, `time`, etc.)
- Auto-creates `struct` types for user-defined compound data
- Auto-infers variable types from usage
- Auto-generates `func main()` if not present
- Auto-wires event handlers (e.g., HTTP handlers from `on request` blocks)
- Auto-generates `switch`/`select` for event-driven blocks
- Auto-generates `var` declarations without type annotations
- Auto-wraps goroutines for `wait` blocks via `time.Sleep`

**What the user NEVER sees:**
- No `package` declarations
- No `import` statements
- No `func` signatures with types
- No `var x int` — just `set x to 5`
- No `:=` or `=` distinction
- No `nil`, `error`, `defer`, `go`, `chan`, `select`
- No pointer `*` or `&`
- No `interface{}` or `any`
- No `if err != nil` patterns
- No `struct` definitions
- No method receivers

**The generator creates a "raw" AST that may have deliberate placeholders:**

```go
package main

import "fmt"

var score int // auto-inferred type

func main() {
    // ── from when program starts ──
    if score > 10 {
        score = score + 1
    }
    for i := 0; i < 3; i++ {
        fmt.Println("hello")
    }
}
```

### 4.3 Type Inferencer & Formatter

Two-pass system:

**Pass 1 — Type Inference:**
- Scan all variable assignments and usages across the entire IR
- For each variable, determine the most specific type that satisfies all usages
- Rules:
  - If assigned a number literal → `int` (or `float64` if decimal)
  - If assigned a string → `string`
  - If compared with `>` / `<` → `int` / `float64`
  - If concatenated with `+` and one operand is string → `string`
  - If used in `repeat` → `int`
  - If used in boolean context → `bool`
  - If list → `[]T` where T is inferred from items
- Type coercion: auto-insert `strconv.Itoa()`, `strconv.Atoi()`, `fmt.Sprintf()`

**Pass 2 — Formatting:**
- Run `go fmt` on the generated code
- If `go fmt` fails, retry with error correction (the formatter has a fix-up phase)
- Output clean, compilable Go code

### 4.4 Dynamic Module Engine

For blocks that have no built-in implementation (3rd party APIs, custom hardware, etc.):

1. User drags a block from the palette (e.g., `send tweet`)
2. Engine checks local module registry — not found
3. Engine spawns OpenCode: `opencode run "build a codestry module for tweeting: JSON IR schema + Go implementation"`
4. Agent receives context about Codestry IR schema, existing module patterns
5. Agent generates:
   - A new `.go` file implementing the block
   - A module manifest (`module.json`) describing the block's IR shape
   - Optional: `go get` for any dependencies
6. Engine hot-loads the module, block appears in palette
7. User uses the block immediately

**Module Manifest (`module.json`):**

```json
{
  "name": "twitter/tweet",
  "version": "1.0.0",
  "blocks": [
    {
      "type": "io_tweet_send",
      "label": "send tweet [message]",
      "category": "web",
      "param_slots": [
        { "name": "message", "type": "string", "block_type": "reporter" }
      ],
      "generator": "generateTweet()" 
    }
  ],
  "dependencies": ["github.com/dghubble/go-twitter/v2"]
}
```

**Safety:**
- Modules run in a sandboxed Go build
- Module manifests are reviewed (user must approve before loading)
- A module cannot override built-in blocks

---

## 5. TUI Frontend (Charmbracelet Stack)

### 5.1 Technology

| Library      | Role                                                      |
|-------------|-----------------------------------------------------------|
| `bubbletea` | Main TUI framework — model/view/update loop               |
| `lipgloss`  | Styling — colors, borders, margins, padding, gradients    |
| `bubbles`   | Reusable UI widgets — textinput, progress, table, etc.    |
| `glamour`   | Markdown rendering for help/tooltips                      |
| `harmonica` | Widget layouts — accordion sections (palette categories)  |
| `gum`       | Utility styling (spinner, confirm prompts)                |
| `termenv`   | Terminal color profile detection                          |

### 5.2 Layout

```
┌─────────────────────────────────────────────────────────┐
│ ▶️ ⏹️  [⚡ Speed ████████░]  [Project: my_app]  [💾] [⚙]│
├────────┬──────────────────────────────────┬──────────────┤
│        │                                  │   Inspector   │
│ PALETTE│       CANVAS (workspace)         │              │
│        │                                  │  set [var]   │
│ Events │   ┌──────────────────────┐       │  ────────    │
│ Control│   │ when program starts  │       │  var name:   │
│        │   ├──────────────────────┤       │  [score    ] │
│ Var    │   │ if score > 10 then  │       │              │
│ Logic  │   │ ┌────────────────┐   │       │  value:      │
│ Math   │   │ │ set score to   │   │       │  [5       ]  │
│        │   │ │ score + 1     │   │       │              │
│ Web    │   │ └────────────────┘   │       │  [✔ Apply]  │
│        │   └──────────────────────┘       │              │
├────────┴──────────────────────────────────┴──────────────┤
│ [LIVE PREVIEW]                         [CONSOLE]          │
│ ┌─────────────────┐                   hello              │
│ │                 │                   hello              │
│ │  (graphics)     │                   hello              │
│ └─────────────────┘                                      │
└──────────────────────────────────────────────────────────┘
```

### 5.3 Interaction Model

- **Drag block from palette** — block detaches and follows cursor
- **Drop on canvas** — block lands at cursor position
- **Snap to block below** — block auto-snaps if within 4 cells of a valid connector, with a satisfying snap animation (brief glow)
- **Click to select** — selected block gets a thick border
- **Double-click parameter** — opens inline widget (number slider, dropdown, etc.)
- **Right-click block** — context menu: duplicate, delete, comment, help
- **Right-click canvas** — context menu: arrange blocks, zoom, reset view, export IR, export Go
- **Click-drag canvas background** — pan
- **Ctrl+click** — multi-select
- **Ctrl+C / Ctrl+V** — copy/paste blocks (cross-project with the backpack)

### 5.4 Styling (Lipgloss)

Light and dark terminal theme support. Key design tokens:

```go
// Dark theme (default)
var (
    CanvasBg         = lipgloss.Color("#1E1E2E")
    BlockEvent       = lipgloss.Color("#F9D71C")
    BlockControl     = lipgloss.Color("#FF8C00")
    BlockVar         = lipgloss.Color("#FF6B6B")
    BlockLogic       = lipgloss.Color("#CC66FF")
    BlockMath        = lipgloss.Color("#4D97FF")
    BlockFunctions   = lipgloss.Color("#8B5E3C")
    BlockWeb         = lipgloss.Color("#00BFFF")
    BlockUI          = lipgloss.Color("#FF69B4")
    SnapGlow         = lipgloss.AdaptiveColor{Light: "#FFD700", Dark: "#FFD700"}
    RunningHighlight = lipgloss.AdaptiveColor{Light: "#FFF3CD", Dark: "#3D3522"}
    ErrorPulse       = lipgloss.AdaptiveColor{Light: "#FF4444", Dark: "#FF2222"}
)
```

- **Blocks have rounded corners** (`lipgloss.RoundedBorder()`)
- **Slight drop shadow** using Unicode block characters
- **Snap animation** — brief 200ms glow animation when blocks connect
- **Category icon** on each block (Unicode emoji 🔵🟢🟠 etc.)
- **Dimmed blocks** when a parent block is collapsed

### 5.5 Keyboard Navigation

For power users who prefer keyboard over mouse:

| Key          | Action                    |
|-------------|---------------------------|
| `Tab`       | Cycle focus (palette ↔ canvas ↔ inspector ↔ preview) |
| `Arrows`    | Move selected block / pan canvas |
| `Enter`     | Open parameter editor for selected slot |
| `Delete`    | Delete selected block(s) |
| `Ctrl+D`    | Duplicate block |
| `Ctrl+S`    | Save project |
| `Ctrl+E`    | Export Go code |
| `Space`     | Toggle play/pause |
| `Ctrl+Z`    | Undo |
| `Ctrl+Shift+Z` | Redo |
| `/`         | Focus search in palette |
| `?`         | Show keyboard help overlay |
| `Escape`    | Deselect / close panel |
| `Ctrl+A`    | Select all blocks |

---

## 6. Frontend-Backend Wiring (Auto-Integration)

One of Codestry's most powerful features: **wire a frontend from blocks.**

### 6.1 How It Works

1. User places `GET /api/users` block on canvas
2. Inside it, they place `query database` and `return JSON`
3. Engine auto-generates the Go HTTP handler
4. Engine auto-registers the route with `net/http` (or chi/gin if preferred)
5. If the user also has a frontend project, Codestry can:
   - Auto-generate OpenAPI spec from the blocks
   - Auto-generate a Go `embed` static file server
   - Auto-generate handler → frontend route mapping

### 6.2 Supported Patterns

- **REST API** — `GET` / `POST` / `PUT` / `DELETE` blocks → auto `http.HandleFunc` or chi router
- **WebSocket** — `on message received` → auto goroutine + `websocket.Upgrader`
- **GraphQL** — `query` block → auto resolver + schema generation
- **gRPC** — `service` block → auto proto + server stub
- **Static site** — `serve file` block → auto `http.FileServer` + embed

### 6.3 Backend Project Generation

When exporting, Codestry generates a complete project:

```
my_project/
├── main.go              # Entry point with auto-wired handlers
├── handlers/
│   └── api.go           # Auto-generated handler functions
├── models/
│   └── types.go         # Auto-inferred struct types
├── codestry.json        # The IR (editable, re-importable)
├── go.mod
└── go.sum
```

---

## 7. Project Lifecycle

### 7.1 Modes

| Mode | What happens |
|------|-------------|
| **🐣 Scratch** | Blocks only. No code visible. Pure visual programming. |
| **🔧 Builder** | Side-by-side: blocks on left, live Go code on right. See the generated code update in real-time. Not editable. |
| **⚙ Expert** | Full code editor. Blocks + editable Go code. Changes in code are reflected as blocks (reverse sync). |

### 7.2 Export Options

- **📦 Export as Go module** — full project folder, `go build` ready
- **📄 Export as single .go file** — standalone script
- **📋 Copy to clipboard** — raw Go code
- **🔗 Export as WebAssembly** — `GOOS=js GOARCH=wasm` build
- **☁ Deploy** — one-click deploy to fly.io / render / railway (via generated Dockerfile)

### 7.3 Import

- **📥 Import from JSON** — load a `.codestry.json` file back into blocks
- **📥 Import from Go** — parse a Go file and reverse-engineer into blocks (limited, best-effort)
- **📥 Import from Scratch** — convert Scratch `.sb3` projects to Codestry blocks (partial support)

---

## 8. Performance & Constraints

- Startup time < 500ms
- Canvas supports 500+ blocks without lag (virtual rendering)
- Smooth 60fps drag & drop
- Go code generation < 100ms for typical projects
- Type inference < 200ms for 1000+ variables
- All state is undoable — unlimited undo history (stored as IR snapshots, kept in memory up to 500)
- Project files are JSON (text, git-friendly)

---

## 9. Implementation Plan

### Phase 1: Core Engine
- [ ] Block data model + IR schema
- [ ] Code generator (IR → Go AST)
- [ ] Type inferencer
- [ ] Formatter (go fmt integration)
- [ ] Basic variable/control/math block implementations

### Phase 2: TUI Frontend
- [ ] Bubble Tea scaffold with three-panel layout
- [ ] Block rendering (lipgloss styled)
- [ ] Drag & drop system
- [ ] Palette sidebar with categories
- [ ] Inspector panel
- [ ] Snap mechanics
- [ ] Undo/redo
- [ ] Keyboard navigation

### Phase 3: Interactivity
- [ ] Step-by-step execution engine
- [ ] Live preview panel (console + graphics)
- [ ] Variable watchers
- [ ] Speed control
- [ ] Error visualization

### Phase 4: Advanced Features
- [ ] Dynamic module system
- [ ] OpenCode AI integration
- [ ] Frontend-backend wiring (REST, WS, gRPC)
- [ ] Full project export
- [ ] Scratch project import
- [ ] Builder mode (live code preview)
- [ ] Expert mode (bidirectional sync)

### Phase 5: Polish
- [ ] Themes (light/dark)
- [ ] Plugin marketplace
- [ ] Community block sharing
- [ ] Web version (WASM build of the TUI)

---

## 10. IR JSON Schema (Codestry IR v1)

```json
{
  "$schema": "https://codestry.dev/ir/v1/schema.json",
  "version": "1.0",
  "project": {
    "name": "MyProject",
    "description": "My first Codestry project"
  },
  "blocks": [
    {
      "id": "unique_block_id",
      "type": "event_program_start",
      "x": 100,
      "y": 50,
      "comment": "This runs first",
      "next": "next_block_id",
      "params": {}
    }
  ],
  "variables": {
    "score": {
      "default_value": { "type": "number", "value": 0 }
    }
  },
  "functions": {
    "jump": {
      "params": ["height"],
      "body": ["block_id_1", "block_id_2"]
    }
  }
}
```

---

## 11. Key Design Principles

1. **Zero Go exposure.** The user never types or sees Go keywords. The word "int" never appears. The block label is always plain language like "set score to 5".

2. **Everything snaps.** No manual alignment. Blocks auto-align to a grid. Connections auto-snap.

3. **Immediate feedback.** Every action causes a visible reaction. Change a block → live preview updates instantly.

4. **No error screens.** Errors are shown as visual block highlights with human-readable tooltips.

5. **Progressive disclosure.** Novices see blocks only. Hobbyists see code preview. Experts get full bidirectional editing.

6. **AI-native.** When a block doesn't exist, Codestry asks AI to build it — not the user. The module system is a first-class citizen.

7. **Portable projects.** All projects are single JSON files. Git-friendly. Human-readable. Re-importable.

8. **Scratch-like exports are secondary.** The primary output is production-ready Go code, but the user never needs to touch it.
