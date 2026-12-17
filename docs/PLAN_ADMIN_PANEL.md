---
PLAN: "fix(panel)!: el panel de iam pasa al chasis común (layout/app + access/ui + crud); se borran /api/admin/* y modules/panel (ARCHITECTURE D92)"
EXECUTOR: local
REVIEWER: none
---

> Lee `AGENTS.md` en la raíz del repo antes de cualquier cambio.
> **Ejecución local:** al pasar la verificación, anota el resultado en la fila «`iam`: el panel llama rutas a mano»
> de `webtyp/docs/ARCHITECTURE_MASTER_PLAN.md` y detente. Nunca hagas push, tag ni publiques. Nunca `git stash`,
> `git reset`, `git restore` ni `git checkout -- <archivo>`.

# iam — el panel llama rutas que el servidor no tiene

**Requisitos:** (1) ACCESS_STEP_UP F2–F3 en `🟢 local` (`webtyp/docs/ACCESS_STEP_UP_MASTER_PLAN.md`: `passkeyentry.Screen`, `passkeyentry.SecondFactor()`, invitaciones D9, `access/ui.ScreensWithSecondFactor`), con sus `replace` copiados al `go.mod` de `iam`; (2) `docs/PLAN_SIDES.md` ya ejecutado (las rutas viven en `config/paths.go`, el servidor en
`config/backend/`, importado como `appbackend`). Si no lo está, detente y anótalo en el master.

## Qué está roto

El commit `a657c77` («integrar webtyp/access en iam», 2026-10-23) borró del servidor las rutas de roles, usuarios y
auditoría (y sus pruebas `admin_roles_test.go`, `admin_users_test.go`, `audit_test.go`), pero el panel las sigue
llamando. Hoy responden 404:

| Ruta | La llama |
|---|---|
| `PathAdminRoles` (GET y POST), `PathAdminRoleTTL`, `PathAdminRoleDelete` | `modules/panel/roles.go:87,103,146,158` |
| `PathAdminRoleUsers`, `PathAdminUserAssign`, `PathAdminUserRevoke` | `modules/panel/users.go:32,55,85` |
| `PathAdminAudit` | `modules/panel/audit.go:19` |

`tests/layering_test.go:131-152` (`TestAdminPathsAreUnderAPIPrefix`) solo revisa que empiecen con `/api/`: por eso
nadie lo vio. La Etapa 1 agrega la prueba que lo demuestra (skill **bug-fix-flow** pasos 1 y 2). El arreglo
de las pantallas son las Etapas 2–6 (D92: P48 A, P49 A).

## Etapa 1 — la prueba que falla hoy

Archivo nuevo `tests/panel_routes_test.go` (`package tests`, sin etiqueta):

```go
// TestPanelCallsOnlyMountedRoutes: cada config.Path* que nombra el código del navegador (web/browser y
// modules/panel) está montada en el servidor. Un panel que llama una ruta borrada recibe 404 en producción.
func TestPanelCallsOnlyMountedRoutes(t *testing.T)
```

Pasos de la prueba, en este orden:
1. Lee los valores: parsea con `go/parser` `../config/paths.go` y arma `nombre → valor` de cada `const` cuyo
   nombre empieza con `Path` y cuyo valor es un literal de texto (`strconv.Unquote`).
2. Lee los usos: parsea cada `.go` (sin `_test.go`) de `../modules/panel/` y `../web/browser/`, y junta cada
   `*ast.SelectorExpr` cuyo `X` es el identificador `config` y cuyo `Sel.Name` empieza con `Path`.
3. Monta el servidor como `setupAccessMatrix` (`tests/access_matrix_test.go:36-48`, con `appbackend.` según
   `PLAN_SIDES.md`) y lee `r.Routes()` (`router/backend/mock/router.go:202`).
4. Para cada uso: si ninguna `RouteInfo` tiene `Path` igual a su valor, `t.Errorf("modules/panel llama %s (%s), pero
   el servidor no monta esa ruta", nombre, valor)`. Un uso que no aparece en `paths.go` también es error. Ordena los
   nombres antes de recorrerlos para que la salida sea estable.

Borra `TestAdminPathsAreUnderAPIPrefix` (`tests/layering_test.go:131-152`): la prueba nueva la reemplaza y además
prueba lo que importa. No dejes nada en su lugar.

## Verificación de la Etapa 1

```bash
cd ~/Dev/Project/veltylabs/iam && go test ./tests/ -run TestPanelCallsOnlyMountedRoutes
```

Debe **fallar** nombrando exactamente las 7 rutas de la tabla (y ninguna otra). Si falla por otro motivo, o pasa, la
prueba está mal: corrígela. El resto de `gotest` debe seguir igual que antes de este plan. Anota en el master
«prueba roja ✅: 7 rutas» y sigue con la Etapa 2.

## Decisiones que ejecuta (D92 de `webtyp/docs/ARCHITECTURE_MASTER_PLAN.md`)

- **P48 A:** el panel administra **solo** los proyectos y a la gente de `iam` (proyecto `config.IAMProjectID = "iam"`).
  Los roles de cada app los administra esa app con su `access`, o los asigna por `/api/roles/assign` (máquina). El
  selector de proyecto de `roles.go:17-27` desaparece.
- **P49 A:** el navegador de `iam` usa el chasis común: `appkit/browser.Run` + `layout/app`, con las pantallas de
  `access/ui` (personas, roles, asignaciones, auditoría) y una pantalla `crudview` de proyectos. El servidor sigue
  escrito a mano (`app-rest-edge`): solo monta más módulos `crud`.

## Etapa 2 — prueba de seguridad antes de mover nada

`RequireSameOrigin` (`config/backend/admin_origin.go`) rechaza hoy una mutación de proyectos que no venga del propio
origen (`Sec-Fetch-Site: same-site` desde otro `*.velty.cl` lleva la cookie). Las operaciones `crud` no tienen esa
guarda en el framework (`grep -rni sec-fetch` en `router`, `server`, `cloudflare`, `crud`, `rpc`: vacío). Antes de
pasar proyectos a `crud`:
1. Prueba nueva `tests/crud_origin_test.go` → `TestCrudMutationFromSiblingSiteRefused`: con el router de
   `setupAccessMatrix` y un administrador con segundo factor, invoca la operación `crud` de crear rol de `access`
   (`access_role`, `Create`) con `Origin: https://otro.velty.cl` y `Sec-Fetch-Site: same-site`; espera 403. Hoy debe
   **fallar** (las operaciones de `access` ya están expuestas así).
2. Si falla: **detente**. Es un defecto del framework, no de `iam` (skill **bug-fix-flow**: una guarda global en el
   transporte, para toda mutación, en `server/httpd` y `cloudflare` edge, nunca un envoltorio en `iam`). Anótalo como
   bloqueo en la fila D92 del master, con el texto exacto de la prueba, y no sigas con la Etapa 3.
3. Si pasa (otra capa ya la rechaza): anota cuál y sigue.

## Etapa 3 — servidor: «quién soy» y proyectos como `crud`

1. **«Quién soy»:** en `config/backend/routes.go`, `RegisterRoutes` monta también `b.Auth` con
   `crud.Mount(r.(router.OperationRegistry), nil, nil, b.Auth)` (`authority` ya sirve la entidad `me`:
   `auth/authority/rule_me_read.go`). Revisa que `EnsurePolicy` (`config/backend/policy.go`) dé a los administradores
   `Read` sobre `me`; el navegador lo lee con `webtyp.com/auth/me`.
2. **Módulo `projects`** en `modules/projects/` (skills **app-modules**, **module-layout**; copia la forma de
   `webtyp/access`: `definition.go`, `module.go`, `rule_<entidad>_<acción>.go`, `definition_gen.go` con `definitionc`):
   - `definition.go`: mueve `ProjectModel` de `config/definition.go` (mismos campos y tabla `project`, no cambia la
     base) con `Allow: model.Create | model.Read | model.Update`, `MFA: model.Create | model.Read | model.Update`,
     `Rules{Create: AddMyBusinessRule, Read: HaveNoBusinessRule, Update: AddMyBusinessRule}`. `client_public_key` es
     `input.Textarea()` con etiqueta; `active` pasa a `input.Checkbox()` (o el widget de sí/no que use `form`; si no
     existe uno, `model.Int()` sin widget y se edita por `Update` con el campo); `created_at` `ServerOnly`.
   - `Deps{DB, IDs, Audit Recorder, Clients ClientRoleGranter}` con interfaces angostas declaradas en el módulo
     (`Record(actor, action, target, detail string) error`, que cumple `*access.Module`; y
     `AssignRoleByCode(project, userID string, code model.RoleCode) error`, que cumple `*rbac.Service`). El módulo no
     importa `access` ni `rbac` (skill **api-design** gate 4, ciclos).
   - `rule_project_create.go`: valida la llave con la lógica de `validatePublicKey` (`config/backend/projects.go:56`,
     se **mueve**, no se copia), pone `created_at` y `active = 1`, asigna `RoleIAMClient` en `IAMProjectID` al id
     nuevo, y registra `AuditProjectCreate`. Un error de auditoría se devuelve (hoy se imprime y se ignora:
     `admin_handlers.go:96-98`, silencio prohibido por **zero-debt**).
   - `rule_project_update.go`: si cambia `client_public_key`, valida y registra `AuditProjectRotate`; si cambia
     `active`, registra `AuditProjectActivate`/`AuditProjectDeactivate`. Otros campos: solo `name`.
   - `config/backend/projects.go`: `CreateProject`, `SetProjectKey`, `SetProjectActive`, `ListProjects` se borran si
     solo los usaban los handlers; `ProjectKeys` y los errores que usa `/api/token` se quedan.
3. `RegisterRoutes` monta el módulo con `crud.Mount`; `EnsurePolicy` da a los administradores `Create|Read|Update`
   sobre `project`.
4. **Se borran:** en `routes.go:51-55` las 5 rutas `PathAdmin*`; `admin_handlers.go` y `admin_origin.go` enteros (la
   guarda de origen queda cubierta por la Etapa 2); en `config/paths.go` todas las `PathAdmin*`; en
   `config/panelapi.go` todos los tipos `Admin*` (si queda vacío, se borra el archivo).
5. `tests/`: `access_matrix_test.go` (`adminRoutes`) y `csrf_test.go` pasan a las operaciones `crud` de `project`
   (mismas expectativas: anónimo 401, sin segundo factor 401 con `ChallengeMFARequired`, origen ajeno 403). Prueba
   nueva `tests/projects_test.go`: crear con llave inválida → error de validación; crear válido → fila, rol
   `RoleIAMClient` y fila de auditoría; rotar llave y desactivar → auditoría con la acción correcta.

## Etapa 4 — navegador: chasis común

1. `config/app.go` (raíz, compartido): `var App = appkit.App{Name: "iam", TenantID: IAMProjectID, Timezone:
   "America/Santiago", Modules: []model.ModuleDefinition{access.Definition, projects.Definition}, Log: log.Println}`
   (`log` = el que ya usa el repo en código compartido; si no hay, `webtyp.com/fmt.Println`).
2. `config/browser.go` (raíz, D91): `var Browser = browser.Browser{Caller: rpc.NewCaller(""), NewIDs: NewIDs,
   Modules: []browser.Module{{Name: access.Definition.Name, Screens: func(d view.BrowserDeps) []view.Screen {
   return accessui.ScreensWithSecondFactor(d.Caller, d.SecondFactor) }}, {Name: projects.Definition.Name, Screens:
   projectsui.Screens}}, SignIn: []view.EntryScreen{passkeyentry.Screen}, SecondFactor: passkeyentry.SecondFactor()}`.
   Copia la forma exacta de `veltylabs/mjosefa-cms/config/screens/browser.go` (o `config/browser.go` tras D91).
3. `modules/projects/ui/`: `Screens(d view.BrowserDeps) []view.Screen` con una pantalla `crudview` de `ProjectModel`,
   copiando `veltylabs/modules/service_catalog/ui/browser.go:21-45` (ID `projects`, `Permission:
   model.ResourceOf(&projects.ProjectModel)`), y su `lang.json` (`langc sync .`).
4. `web/browser/main.go` (sin etiqueta): `browser.Run(config.App, config.Browser, layoutapp.New(layoutapp.Tools{}))`.
5. **Se borran:** `modules/panel/` entero (incluidos `css.go`/`svg.go` que `PLAN_SIDES.md` movió a `buildassets/`),
   y lo que `web/` sirva solo para el panel viejo (el `index.html` lo genera `sitec`: regenera y revisa que no quede el
   bloque `login` hecho a mano). Si `sitec` lee estilos o íconos de `modules/panel/buildassets`, se borran también.

## Etapa 5 — la prueba de la Etapa 1, ahora en verde

`TestPanelCallsOnlyMountedRoutes` ya no encuentra usos (`modules/panel` no existe y `web/browser` no nombra
`config.Path*`): debe pasar **y** debe fallar si alguien vuelve a escribir `fetch.Get(config.PathX)` con una ruta no
montada. Agrega a la prueba un caso con un archivo temporal en `t.TempDir()` que lo demuestre (la función que junta
usos recibe la carpeta; no se exporta nada). Si la prueba queda sin sentido porque ya no hay rutas a mano en el
navegador, reemplázala por `TestBrowserNamesNoRoute`: ningún `.go` bajo `web/browser/` ni `modules/*/ui/` importa
`webtyp.com/fetch` (todo pasa por `rpc.Caller`, **api-harness** regla 10).

## Etapa 6 — docs

`README.md`, `docs/ARCHITECTURE.md`, `docs/DESIGN.md` y `AGENTS.md` de `iam`: el panel es `layout/app` con
`access/ui` y `projects`; sin `/api/admin/*`; los roles de cada app los administra esa app (P48 A). En español.

## Verificación de entrega

```bash
cd ~/Dev/Project/veltylabs/iam && gotest        # ✅ sin sides ❌
test ! -e modules/panel && ! grep -rn 'PathAdmin\|Admin[A-Z][a-zA-Z]*\(Request\|Response\)' --include=*.go .
```
En vivo (`start_development` en `iam`): entrar con passkey; «Usuarios y roles» muestra personas, roles y auditoría
de `iam`; «Proyectos» lista, crea (con llave), rota llave y desactiva; sin segundo factor, la sección muestra la
tarjeta de verificar (ACCESS_STEP_UP D7). Capturas en `docs/img/panel-<n>.png`.
