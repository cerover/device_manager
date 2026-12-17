---
PLAN: "refactor(sides): eliminar etiquetas wasm/!wasm de device_manager"
EXECUTOR: local
REVIEWER: none
---

> Leer `AGENTS.md` en la raíz del repo antes de cualquier cambio.
> **Terminar por cuenta propia:** cuando pase la verificación final, marcar el paso en `webtyp/docs/EXECUTION_ORDER_MASTER_PLAN.md`. Nunca `git stash`, `git reset`, `git restore`, `git checkout -- <archivo>` ni publicar (`gopush`/`git commit`/`git push`).

# Eliminar etiquetas `wasm`/`!wasm` en `device_manager`

Master: `webtyp/docs/EXECUTION_ORDER_MASTER_PLAN.md` (Paso 7).
Regla: skill `project-layout` («Sides: by folder and imports, never by tags»).

## Archivos con etiqueta `wasm`/`!wasm` (`grep '^//go:build.*wasm'`)

| Archivo | Etiqueta actual | Destino | Motivo |
|---|---|---|---|
| `seed/demo.go` | `//go:build wasm` | Borrar etiqueta | Sus imports (`orm`, `storage/mem`, `unixid`, `view`, `crud`, `ddl`, `ui`) son isomórficos; compila en ambos lados. |
| `ui/svg.go` | `//go:build !wasm` | Mover a `ui/buildassets/svg.go` y borrar `ui/svg.go` | Importa `webtyp.com/icons/*/buildassets` y `webtyp.com/svg/sprite`; solo corre mientras `sitec` construye. |
| `tests/demo_test.go` | `//go:build wasm` | Mantener `//go:build wasm` | Llama a `demotest.EveryCase` (`webtyp.com/layout/app/demotest` importa `syscall/js`); `gotest` lo ejecuta en la pasada `wasm`. |

## Etapas

### Etapa 1 — Quitar etiqueta de `seed/demo.go`
1. En `seed/demo.go`, eliminar la línea `//go:build wasm` y la línea en blanco siguiente.

### Etapa 2 — Mover `ui/svg.go` a `ui/buildassets/svg.go`
1. Crear `ui/buildassets/svg.go`:
   ```go
   package buildassets

   import (
   	laptop "webtyp.com/icons/laptop/buildassets"
   	location "webtyp.com/icons/location/buildassets"
   	network "webtyp.com/icons/network/buildassets"
   	"webtyp.com/svg/sprite"
   )

   // IconSvg entrega al build los dibujos de las tres pantallas, tomados del
   // conjunto compartido webtyp/icons: Equipos (laptop), Zonas (location) e
   // Interfaces de red (network).
   //
   // Ejemplo: sprite := buildassets.IconSvg()
   func IconSvg() *sprite.Sprite {
   	return sprite.NewSprite(laptop.Def(), location.Def(), network.Def())
   }
   ```
2. Borrar `ui/svg.go`.

## Verificación

```bash
gotest
```

Debe terminar en verde sin `sides ❌` (`vet ✅, style ✅, race ✅, tests ✅, wasm ✅, tests index ✅`).
