//go:build !wasm

package panel

import (
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

func (p *Panel) WidgetName() widget.Name { return widget.Name("iam-panel") }
func (p *Panel) WidgetKind() widget.Kind { return widget.Region }

// RenderCSS declares layout styles for the panel.
func (p *Panel) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(p).
		Root(
			widgetstyle.Stack(widgetstyle.Space4),
			widgetstyle.Pad(widgetstyle.Space4),
		).
		Stylesheet()
}
