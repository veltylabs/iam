package config

const (
	PathHealth       = "/api/health"
	PathHealthDB     = "/api/health/db"
	PathToken        = "/api/token"
	PathUsersResolve = "/api/users/resolve"
	PathRolesAssign  = "/api/roles/assign"

	PathAdminMe            = "/api/admin/me"
	PathAdminProjects      = "/api/admin/projects"        // GET lista · POST crea
	PathAdminProjectKey    = "/api/admin/projects/key"    // POST
	PathAdminProjectActive = "/api/admin/projects/active" // POST
	PathAdminRoles         = "/api/admin/roles"           // GET ?project_id= · POST crea
	PathAdminRoleTTL       = "/api/admin/roles/ttl"       // POST
	PathAdminRoleDelete    = "/api/admin/roles/delete"    // POST
	PathAdminRoleUsers     = "/api/admin/roles/users"     // GET ?project_id=&code=
	PathAdminUserAssign    = "/api/admin/users/assign"    // POST
	PathAdminUserRevoke    = "/api/admin/users/revoke"    // POST
	PathAdminAudit         = "/api/admin/audit"           // GET
)
