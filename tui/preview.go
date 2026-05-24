package tui

type PreviewPanel struct {
	lines    []string
	maxLines int
}

func NewPreviewPanel() *PreviewPanel {
	return &PreviewPanel{maxLines: 100}
}

func (p *PreviewPanel) Log(msg string) {
	p.lines = append(p.lines, msg)
	if len(p.lines) > p.maxLines {
		p.lines = p.lines[len(p.lines)-p.maxLines:]
	}
}

func (p *PreviewPanel) ClearLog() {
	p.lines = nil
}

func (p *PreviewPanel) Len() int {
	return len(p.lines)
}

func (p *PreviewPanel) Line(i int) string {
	if i < 0 || i >= len(p.lines) {
		return ""
	}
	return p.lines[i]
}
