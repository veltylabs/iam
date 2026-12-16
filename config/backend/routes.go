package backend

import (
	"github.com/veltylabs/iam/config"
	"webtyp.com/access"
	"webtyp.com/auth/authority"
	"webtyp.com/fmt"
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/rbac"
	"webtyp.com/router"
	"webtyp.com/router/security"
)

const (
	bodyHealthOK   = `{"ok":true}`
	bodyHealthFail = `{"ok":false}`
)

// RegisterRoutes monta todas las rutas del servicio iam con sus dependencias explícitas.
func RegisterRoutes(r router.Router, b *Backend, adminEmails []string) {
	policy := security.Policy{}.AllowImages("https://lh3.googleusercontent.com")
	r.Use(policy.Middleware())

	b.Auth.MountAPI(r)

	r.Get(config.PathHealth, Health()).Public()
	r.Get(config.PathHealthDB, HealthDB(b.DB)).Requires(ResourceHealth, model.Read).RequiresMFA()
	r.Post(config.PathToken, Token(b.DB, b.Auth, b.RBAC, b.Access, b.JWTSecret, b.IDs)).Requires(ResourceToken, model.Create)
	r.Post(config.PathUsersResolve, ResolveUser(b.DB, b.Auth, b.Access, b.IDs)).Requires(ResourceIdentity, model.Create)
	r.Post(config.PathRolesAssign, AssignRole(b.DB, b.RBAC, b.Access, b.IDs)).Requires(ResourceRoleGrant, model.Create)

	r.Get(config.PathAdminMe, Me(b.DB, b.Auth, b.RBAC)).Authenticated()
	r.Get(config.PathAdminProjects, ListProjectsHandler(b.DB)).Requires(ResourceProject, model.Read).RequiresMFA()
	r.Post(config.PathAdminProjects, RequireSameOrigin(b.DB, b.Access, b.IDs, b.Auth, b.Origin, CreateProjectHandler(b.DB, b.Access, b.IDs, b.Auth, b.RBAC))).Requires(ResourceProject, model.Create).RequiresMFA()
	r.Post(config.PathAdminProjectKey, RequireSameOrigin(b.DB, b.Access, b.IDs, b.Auth, b.Origin, SetProjectKeyHandler(b.DB, b.Access, b.IDs, b.Auth))).Requires(ResourceProject, model.Update).RequiresMFA()
	r.Post(config.PathAdminProjectActive, RequireSameOrigin(b.DB, b.Access, b.IDs, b.Auth, b.Origin, SetActiveHandler(b.DB, b.Access, b.IDs, b.Auth))).Requires(ResourceProject, model.Update).RequiresMFA()
	_ = crud.Mount(r.(router.OperationRegistry), nil, nil, b.Access)

	router.MountIntrospection(r, router.IntrospectionPath, nil).Requires(ResourceRoutes, model.Read).RequiresMFA()
}

// Health responde si el servidor está vivo.
func Health() router.HandlerFunc {
	return func(ctx router.Context) {
		ctx.SetHeader("Content-Type", "application/json")
		ctx.WriteStatus(200)
		_, _ = ctx.Write([]byte(bodyHealthOK))
	}
}

// HealthDB comprueba que la base responde.
func HealthDB(db *orm.DB) router.HandlerFunc {
	return func(ctx router.Context) {
		ctx.SetHeader("Content-Type", "application/json")

		if db == nil || db.RawConn() == nil {
			ctx.WriteStatus(503)
			_, _ = ctx.Write([]byte(bodyHealthFail))
			return
		}
		qb := db.Query(&config.Project{}).Limit(1)
		var list config.ProjectList
		if err := qb.ReadList(&list); err != nil {
			ctx.WriteStatus(503)
			_, _ = ctx.Write([]byte(bodyHealthFail))
			return
		}
		ctx.WriteStatus(200)
		_, _ = ctx.Write([]byte(bodyHealthOK))
	}
}

// Token emite un token de autorización project-scoped mediante token exchange (RFC 8693).
func Token(db *orm.DB, authMod *authority.Module, rbacSvc *rbac.Service, accessMod *access.Module, secret []byte, ids model.IDGenerator) router.HandlerFunc {
	return func(ctx router.Context) {
		ctx.SetHeader("Content-Type", "application/json")
		projectID := ctx.UserID()
		if projectID == "" {
			ctx.WriteStatus(401)
			return
		}

		var body config.TokenRequest
		if err := ctx.Decode(&body); err != nil || body.SubjectToken == "" {
			ctx.WriteStatus(400)
			return
		}

		sess, err := authMod.GetSession(body.SubjectToken)
		if err != nil {
			if aerr := accessMod.Record(projectID, config.AuditTokenDenied, projectID, ""); aerr != nil {
				fmt.Println("audit:", aerr)
			}
			ctx.WriteStatus(401)
			return
		}

		token, err := IssueAuthToken(rbacSvc, secret, projectID, sess.UserId)
		if err != nil {
			ctx.WriteStatus(500)
			return
		}
		u, err := authMod.GetUser(sess.UserId)
		if err != nil {
			ctx.WriteStatus(500)
			return
		}
		ctx.WriteStatus(200)
		_ = ctx.Encode(&config.TokenResponse{Token: token, Email: u.Email, Name: u.Name, Avatar: u.Avatar})
	}
}

// ResolveUser busca un usuario por email dentro de la identidad global de iam y lo crea si no existe.
func ResolveUser(db *orm.DB, authMod *authority.Module, accessMod *access.Module, ids model.IDGenerator) router.HandlerFunc {
	return func(ctx router.Context) {
		ctx.SetHeader("Content-Type", "application/json")
		projectID := ctx.UserID()
		if projectID == "" {
			ctx.WriteStatus(401)
			return
		}

		var body config.ResolveUserRequest
		if err := ctx.Decode(&body); err != nil || body.Email == "" {
			ctx.WriteStatus(400)
			return
		}

		u, err := authMod.UserByEmail(body.Email)
		if err != nil {
			u, err = authMod.CreateUser(body.Email, body.Name, "")
			if err != nil {
				ctx.WriteStatus(500)
				return
			}
			if aerr := accessMod.Record(projectID, config.AuditIdentityCreatedByClient, body.Email, ""); aerr != nil {
				fmt.Println("audit:", aerr)
			}
		}
		ctx.WriteStatus(200)
		_ = ctx.Encode(&config.ResolveUserResponse{Sub: u.Id})
	}
}

// AssignRole concede roleCode al usuario en el proyecto del llamante.
func AssignRole(db *orm.DB, rbacSvc *rbac.Service, accessMod *access.Module, ids model.IDGenerator) router.HandlerFunc {
	return func(ctx router.Context) {
		ctx.SetHeader("Content-Type", "application/json")
		projectID := ctx.UserID()
		if projectID == "" {
			ctx.WriteStatus(401)
			return
		}

		var body config.AssignRoleRequest
		if err := ctx.Decode(&body); err != nil {
			ctx.WriteStatus(400)
			return
		}
		if body.UserID == "" || body.RoleCode == "" {
			ctx.WriteStatus(400)
			return
		}

		if err := rbacSvc.AssignRoleByCode(projectID, body.UserID, model.RoleCode(body.RoleCode)); err != nil {
			if rbac.IsRoleNotFound(err) {
				ctx.WriteStatus(404)
				return
			}
			ctx.WriteStatus(500)
			return
		}
		if aerr := accessMod.Record(projectID, config.AuditRoleGrantedByClient, body.UserID+":"+body.RoleCode, ""); aerr != nil {
			fmt.Println("audit:", aerr)
		}
		ctx.WriteStatus(200)
		_ = ctx.Encode(&config.AssignRoleResponse{})
	}
}
