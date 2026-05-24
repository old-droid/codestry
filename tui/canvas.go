package tui

import (
	"math"

	"github.com/codestry/codestry/blocks"
	"github.com/codestry/codestry/ir"
)

type canvasBlock struct {
	block *ir.Block
	x, y  int
}

type Canvas struct {
	Blocks      map[string]*canvasBlock
	order       []string
	selected    string
	highlighted string
	dragging    bool
}

func NewCanvas() *Canvas {
	return &Canvas{
		Blocks: make(map[string]*canvasBlock),
	}
}

func (c *Canvas) AddBlock(b *ir.Block) {
	cb := &canvasBlock{block: b, x: b.X, y: b.Y}
	c.Blocks[b.ID] = cb
	c.order = append(c.order, b.ID)
}

func (c *Canvas) RemoveBlock(id string) {
	delete(c.Blocks, id)
	var n []string
	for _, o := range c.order {
		if o != id {
			n = append(n, o)
		}
	}
	c.order = n
	if c.selected == id {
		c.selected = ""
	}
}

func (c *Canvas) SelectBlock(id string)      { c.selected = id }
func (c *Canvas) SelectedBlockID() string    { return c.selected }
func (c *Canvas) ClearSelection()            { c.selected = "" }
func (c *Canvas) HighlightBlock(id string)   { c.highlighted = id }
func (c *Canvas) ClearHighlight()            { c.highlighted = "" }

func (c *Canvas) MoveBlock(id string, dx, dy int) {
	if cb, ok := c.Blocks[id]; ok {
		cb.x += dx
		cb.y += dy
		cb.block.X = cb.x
		cb.block.Y = cb.y
	}
}

func (c *Canvas) FindBlockAt(x, y int) string {
	for _, id := range c.order {
		cb, ok := c.Blocks[id]
		if !ok {
			continue
		}
		info := blocks.FindBlockInfo(cb.block.Type)
		w := 30
		h := 3
		if info != nil && info.Shape == "hat" {
			h = 2
		}
		if x >= cb.x && x <= cb.x+w && y >= cb.y && y <= cb.y+h {
			return id
		}
	}
	return ""
}

func (c *Canvas) AutoArrange() {
	y := 2
	for _, id := range c.order {
		if cb, ok := c.Blocks[id]; ok {
			cb.x = 2
			cb.y = y
			cb.block.X = cb.x
			cb.block.Y = cb.y
			y += blockHeight(cb.block) + 1
		}
	}
}

func blockHeight(b *ir.Block) int {
	info := blocks.FindBlockInfo(b.Type)
	if info == nil {
		return 1
	}
	if info.Shape == "c" || info.Shape == "hat" {
		return 2
	}
	return 1
}

func blockCanChainAbove(t ir.BlockType) bool {
	switch t {
	case ir.BlockEventProgramStart, ir.BlockEventKeyPressed,
		ir.BlockEventButtonClick, ir.BlockEventTimerTrigger,
		ir.BlockEventWebhook:
		return false
	}
	return true
}

func blockCanChainBelow(t ir.BlockType) bool {
	switch t {
	case ir.BlockWebStartServer:
		return false
	}
	return true
}

func wouldCreateCycle(blocks map[string]*canvasBlock, topID, bottomID string) bool {
	visited := make(map[string]bool)
	cur := bottomID
	for cur != "" {
		if cur == topID {
			return true
		}
		if visited[cur] {
			return true
		}
		visited[cur] = true
		cb, ok := blocks[cur]
		if !ok || cb.block.Next == "" {
			break
		}
		cur = cb.block.Next
	}
	return false
}

func (c *Canvas) CanSnap(topID, bottomID string) bool {
	top := c.Blocks[topID]
	bot := c.Blocks[bottomID]
	if top == nil || bot == nil {
		return false
	}
	if !blockCanChainBelow(top.block.Type) {
		return false
	}
	if !blockCanChainAbove(bot.block.Type) {
		return false
	}
	if top.block.Next != "" {
		return false
	}
	if wouldCreateCycle(c.Blocks, topID, bottomID) {
		return false
	}
	return true
}

func (c *Canvas) clearStaleLinks() {
	for _, id := range c.order {
		cb := c.Blocks[id]
		if cb == nil || cb.block.Next == "" {
			continue
		}
		nb, ok := c.Blocks[cb.block.Next]
		if !ok {
			cb.block.Next = ""
			continue
		}
		snap := 4
		below := cb.y + blockHeight(cb.block)
		if math.Abs(float64(nb.y-below)) >= float64(snap) || math.Abs(float64(nb.x-cb.x)) >= float64(snap*4) {
			cb.block.Next = ""
		}
	}
}

func (c *Canvas) AutoSnap() {
	c.clearStaleLinks()
	snap := 3
	for _, id := range c.order {
		cb := c.Blocks[id]
		if cb == nil {
			continue
		}
		for _, other := range c.Blocks {
			if other == nil || other.block.ID == id {
				continue
			}
			ob := other.y + blockHeight(other.block)
			if math.Abs(float64(cb.y-ob)) < float64(snap) && math.Abs(float64(cb.x-other.x)) < float64(snap*3) {
				if c.CanSnap(other.block.ID, id) {
					cb.y = ob
					cb.block.Y = cb.y
					other.block.Next = id
				}
			}
		}
	}
}

func (c *Canvas) ClearAll() {
	c.Blocks = make(map[string]*canvasBlock)
	c.order = nil
	c.selected = ""
	c.highlighted = ""
	c.dragging = false
}

func (c *Canvas) SetBlockPosition(id string, x, y int) {
	if cb, ok := c.Blocks[id]; ok {
		cb.x = x
		cb.y = y
		cb.block.X = x
		cb.block.Y = y
	}
}
