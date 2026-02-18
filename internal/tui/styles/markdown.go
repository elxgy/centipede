package styles

import (
	"github.com/charmbracelet/glamour"
)

func RenderMarkdown(content string, width int) string {
	if width < 20 {
		width = 20
	}
	r, err := glamour.NewTermRenderer(
		glamour.WithWordWrap(width),
		glamour.WithStylePath("dark"),
	)
	if err != nil {
		return WrapText(content, width)
	}
	out, err := r.Render(content)
	if err != nil {
		return WrapText(content, width)
	}
	return out
}
