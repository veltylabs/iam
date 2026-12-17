---
PLAN: "refactor(sides): eliminar etiquetas wasm/!wasm de iam"
EXECUTOR: local
REVIEWER: none
---

> Leer `AGENTS.md` en la raíz del repo antes de cualquier cambio.
> **Flujo local-agents:** al pasar la verificación, anota el resultado en tu `webtyp/docs/EXEC_<nombre>.md` (nunca en el master). Commit solo cuando el planificador escriba `Revisado: commit`. Nunca `git stash`, `git reset`, `git restore`, `git checkout -- <archivo>`, `gopush` ni `git push`.

# Eliminar etiquetas `wasm`/`!wasm` en `iam`

Master: `webtyp/docs/EXECUTION_ORDER_MASTER_PLAN.md` (Paso 7, **D18**: P18 A, carpeta `config/backend/` de D91 en `ARCHITECTURE_MASTER_PLAN.md`).
Regla: skills `project-layout` («Sides») y `app-rest-edge`.

## Archivos con etiqueta `wasm`/`!wasm` (`grep '^//go:build.*wasm'`)

| Archivo(s) | Etiqueta actual | Destino | Motivo |
|---|---|---|---|
| `cmd/keygen/main.go`, `cmd/migrate/main.go` | `//go:build !wasm` | Borrar etiqueta | Su carpeta `cmd/<bin>/` ya los separa como binarios nativos. |
| `config/server.go`, `config/auth_local.go`, `config/backend_local.go` (y el resto de servidor en `config/`) | `//go:build !wasm` | `config/backend/` sin etiqueta (D18, Etapa 2) | `config/` mezcla `httpd`/`auth`/`rbac` (servidor/edge) con tipos compartidos (`AdminMeResponse`, `PathAdminMe`) que importan `web/client.go` y `modules/panel/`. |
| `modules/panel/css.go`, `modules/panel/svg.go` | `//go:build !wasm` | Mover a `modules/panel/buildassets/{css,svg}.go` y borrar los originales | Código de build (`css`, `widgetstyle`, `svg/sprite`) que solo corre mientras `sitec` construye. |
| `modules/panel/audit.go`, `panel.go`, `passkey.go`, `projects.go`, `roles.go`, `support.go`, `users.go`, `view.go` | `//go:build wasm` | Borrar etiqueta (ninguno importa `syscall/js`, verificado) | Solo los importa el entrypoint del navegador. |
| `web/server.go` | `//go:build !wasm` | Mover a `web/server/main.go` sin etiqueta | Regla `project-layout`: una carpeta por binario (`web/server/main.go`). |
| `web/client.go` | `//go:build wasm` | Mover a `web/browser/main.go` sin etiqueta | Regla `project-layout`: una carpeta por binario (`web/browser/main.go`). |
| `web/edge/main.go` | `//go:build wasm` | Borrar etiqueta | Su carpeta `web/edge/` ya lo separa (`app-rest-edge`). |
| `tests/*.go` (15 archivos: `access_matrix_test.go`, `assign_role_test.go`, `auth_test.go`, `bootstrap_test.go`, `consumer_test.go`, `csrf_test.go`, `headers_test.go`, `health_test.go`, `layering_test.go`, `local_auth_test.go`, `no_migrate_test.go`, `oauth_redirect_test.go`, `register_test.go`, `setup_test.go`, `token_test.go`) | `//go:build !wasm` | Borrar etiqueta (y ajustar imports según la Etapa 2) | Pruebas nativas en `tests/`. |

## Etapas

### Etapa 1 — `cmd/` y `web/`
1. Quitar `//go:build !wasm` de `cmd/keygen/main.go` y `cmd/migrate/main.go`.
2. Quitar `//go:build wasm` de `web/edge/main.go`.
3. `rm web/server` (es un binario compilado suelto, ELF de 13 MB, no está en git; ocupa el nombre de la carpeta). Mover `web/server.go` → `web/server/main.go` (sin etiqueta) y `web/client.go` → `web/browser/main.go` (sin etiqueta).

### Etapa 2 — `config/` (D18)
El navegador (`web/browser/main.go`, `modules/panel/`) usa de `config` solo contratos: los tipos `Admin*` y las rutas
`Path*`, más `NewIDs`. Eso queda en la raíz; todo lo que importa `httpd`, `auth`, `rbac`, `orm` o `access` pasa a
`config/backend/` (paquete `backend`).
1. **Quedan en `config/` (raíz, sin etiqueta):** `panelapi.go`, `definition.go`, `definition_gen.go`, `ids.go`,
   `api.go`, `audit_constants.go`, `deploy.go` (su etiqueta `deploy` no es de lados: no se toca), `lang.json`. Nuevo
   `config/paths.go`: el bloque `const` de `routes.go:15-33` **sin** `bodyHealthOK`/`bodyHealthFail` (esos dos se
   quedan en `routes.go`). Nuevo `config/wire.go`: `TokenRequest`, `TokenResponse`, `ResolveUserRequest`,
   `ResolveUserResponse`, `AssignRoleRequest`, `AssignRoleResponse` con sus métodos (`routes.go:93-125,168-195,229-248`),
   porque son el contrato que llaman los consumidores de `iam`.
2. **`git mv` a `config/backend/`, `package backend`, sin etiqueta:** `adminaccess.go`, `admin_handlers.go`,
   `admin_origin.go`, `auth.go`, `auth_local.go`, `backend.go`, `backend_local.go`, `migrate.go`, `policy.go`,
   `projects.go`, `routes.go`, `server.go`, `token.go`. Dentro, los contratos se leen como `config.PathAdminMe`,
   `config.AdminMeResponse`, `config.TokenRequest`, `config.NewIDs`, etc. (import `"github.com/veltylabs/iam/config"`).
   `config/` nunca importa `config/backend` (`gotest` `sides` lo rechaza).
3. **Quien usa lo de servidor importa `appbackend "github.com/veltylabs/iam/config/backend"`** (alias fijo de D91):
   `web/server/main.go`, `web/edge/main.go`, `cmd/migrate/main.go`, `cmd/keygen/main.go` y `tests/*.go`. Por ejemplo
   `config.RunServer` → `appbackend.RunServer`, `config.Backend` → `appbackend.Backend`, `config.RegisterRoutes` →
   `appbackend.RegisterRoutes`; `config.PathToken`, `config.TokenRequest`, `config.AdminMeResponse` siguen en `config`.
   El compilador dice cuál es cuál: lo que no compile con `config.` va con `appbackend.`.
4. `tests/layering_test.go`: si comprueba qué importa `config`, se ajusta para que el navegador no alcance
   `config/backend` (la prueba debe fallar si `web/browser` lo importa).
5. Comentarios y `docs/` (en español) que nombran `config/server.go`, `config/routes.go`, etc. → `config/backend/…`.

### Etapa 3 — `modules/panel/`
1. Mover `modules/panel/css.go` → `modules/panel/buildassets/css.go` (`RenderCSS()`) y `modules/panel/svg.go` → `modules/panel/buildassets/svg.go` (`IconSvg()`), exportando las constantes necesarias en `modules/panel/`.
2. Quitar `//go:build wasm` de los 8 archivos de `modules/panel/`.

### Etapa 4 — `tests/`
1. Quitar `//go:build !wasm` de los 15 archivos `tests/*_test.go`.

### Etapa 5 — correcciones tras la primera ejecución (2026-12-16)
La primera ejecución dejó tres fallas que no son del ejecutor:

1. **`web/edge` arrastraba `httpd`.** `config/backend/server.go` es el único archivo de `config/backend/` que importa `webtyp.com/server/httpd`, y el Worker no puede compilarlo. Su contenido pasa al main del servidor, el único que debe importar `httpd`:
   - `web/server/main.go` queda con `package main`, los imports de `server.go` más `"log"` y `appbackend "github.com/veltylabs/iam/config/backend"`, las constantes `devPort = "8080"` y `devPublicDir = "web/public"` (en minúscula: solo las usa este main), una `func runServer() error` con el cuerpo de `RunServer` (con `appbackend.` delante de `NewLocalBackend`, `PanelAdminList`, `LocalScenarios`, `Authorizer` y `RegisterRoutes`), y `func main() { if err := runServer(); err != nil { log.Fatal(err) } }`.
   - `git rm config/backend/server.go`.
2. **`sides` no reconoce `cmd/migrate`.** El binario de migración vive en `migrate/` en la raíz (skill **project-layout**; APP_COMPOSITION D24); `gotest sides` lo trata como lado servidor, y `cmd/migrate` como raíz compartida.
   - `git mv cmd/migrate migrate`.
   - `.github/workflows/deploy.yml:44`: `go run ./cmd/migrate` → `go run ./migrate`.
   - `.gitignore`: borrar las líneas 26–27 (el comentario `# local build of the migration binary (cmd/migrate)…` y `/migrate`): hoy ignorarían la carpeta nueva.
   - Comentarios y docs: `cmd/migrate` → `migrate` en `config/backend/projects.go:46`, `config/backend/migrate.go:16`, `config/backend/policy.go:77`, `docs/DEPLOY.md:81`, `docs/ARCHITECTURE.md:41` y `:396`.
3. **`sitec ❌`: `web/browser` alcanza `net` por `webtyp.com/crypto/asym`.** El camino es `modules/panel/passkey.go` → `webtyp.com/auth/passkey` (paquete de servidor) → `crypto/asym`. Ya estaba antes: la etiqueta `wasm` lo escondía. No se arregla aquí: lo borra `docs/PLAN_ADMIN_PANEL.md` (D92, etapa 4, que borra `modules/panel/`). En esta etapa no se toca.

## Verificación

```bash
gotest
```

Debe terminar en verde sin `sides ❌`; el único rojo aceptado es `sitec ❌` (o `browser ❌`) con la causa de la Etapa 5.3 (`webtyp.com/auth/passkey` desde `modules/panel/passkey.go`), y `grep -rn 'go:build.*wasm' --include=*.go . | grep -v webworker` vacío (`vet ✅, style ✅, race ✅, tests ✅, worker ✅, sitec ✅`).
