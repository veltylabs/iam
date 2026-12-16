package panel

import "webtyp.com/widget"

func (p *Panel) WidgetName() widget.Name { return widget.Name("iam-panel") }
func (p *Panel) WidgetKind() widget.Kind { return widget.Region }
