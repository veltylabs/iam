package buildassets

import (
	"github.com/veltylabs/iam/modules/panel"
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS declares layout styles for the panel.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&panel.Panel{}).
		Root(
			widgetstyle.Stack(widgetstyle.Space4),
			widgetstyle.Pad(widgetstyle.Space4),
		).
		Stylesheet()
}
