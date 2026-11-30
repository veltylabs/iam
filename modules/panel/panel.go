//go:build wasm

package panel

import (
	"github.com/veltylabs/iam/config"
	"webtyp.com/dom"
	"webtyp.com/layout"
	"webtyp.com/layout/apiexplorer"
	"webtyp.com/layout/platformd"
)

type adminIdentity struct {
	name string
}

func (a adminIdentity) UserName() string    { return a.name }
func (a adminIdentity) UserAvatar() string  { return "" }
func (a adminIdentity) UserRoles() []string { return nil }

func Boot(me config.AdminMeResponse) {
	p := &platformd.Platform{
		AppName:   "iam · administración",
		DefaultID: ModuleProjects,
		User:      adminIdentity{name: me.Name},
		CanView:   func(id string) bool { return true },
	}
	explorer, err := apiexplorer.New(apiexplorer.FromServer())
	if err != nil {
		panic(err)
	}
	p.Modules = []platformd.UIModule{
		platformd.NewUIModule(ModuleProjects, "Proyectos", IconProjects, layout.Cards{PrimaryCard: projectsView()}),
		platformd.NewUIModule(ModuleRoles, "Roles", IconRoles, layout.Cards{PrimaryCard: rolesView()}),
		platformd.NewUIModule(ModuleUsers, "Usuarios", IconUsers, layout.Cards{PrimaryCard: usersView()}),
		platformd.NewUIModule(ModuleAudit, "Auditoría", IconAudit, layout.Cards{PrimaryCard: auditView()}),
		explorer,
	}
	_ = dom.Append("body", p)
}
