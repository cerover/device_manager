# device_manager/stories
<img src="docs/img/badges.svg">

Historias de usuario del inventario de equipos (`H-DEVICE-<NN>`), corridas con `webtyp.com/apptest` por la app que monta el módulo (`mjosefa-cms/tests/stories_test.go`). La app pasa `Given`: cómo crea su administrador y cómo deja lista, abre y cierra la pantalla donde ofrece los equipos activos. Abrir y cerrar van en pareja: una pantalla sigue montada al salir de ella y recuerda dónde quedó, así que cada historia la deja como la encontró.

| Historia | Qué prueba |
|---|---|
| `H-DEVICE-01` | Un equipo creado sin «Activo» no se ofrece hasta activarlo (cerrado por defecto) |

Ayudantes para otras historias: `AddDevice`, `ActivateDevice`.
