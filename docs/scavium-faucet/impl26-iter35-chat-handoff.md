# SCAVIUM Faucet — CORTE DE CHAT impl26 / iter35 (2026-11-14)

## Identificación y evidencia

- Fuente de verdad recibida: `scavium-netgen-phaseX.impl26.iter35.zip` (repositorio completo).
- Implementación inmutable en la planificación: **26**.
- Última iteración de código aplicada: **35**; próxima **36**.
- Evidencia aportada por el usuario: `go test -count=1 ./...` sin fallos. Todos los paquetes con tests muestran `ok`; otros `? [no test files]`. Esto acredita la suite existente en el entorno del usuario, no pruebas de seguridad/end-to-end ni producción.
- La petición de «incremental 35» se interpreta como **corte documental de iter35**, no como reemisión o sobrescritura del incremental de código ya aplicado. Este ZIP documental contiene solo nuevos archivos `.md`.
- No se ha modificado código ni producción para este corte.

## Hallazgos confirmados en la conversación

- iter33: compilación fallaba por `err redeclared` y `store` no utilizado en `persistent_service.go`; correcciones aplicadas.
- iter34: pruebas fallaban por expectativas antiguas de catálogo/invitaciones; se corrigieron y se restauró un control de capacidad de registro Wallet atómico.
- iter35: prueba de presupuesto fallaba porque el control de elegibilidad se ejecutaba antes. Se separaron las pruebas de falta de elegibilidad atómica y falta de presupuesto atómico.
- Último resultado usuario: **suite verde** tras aplicar iter35.

## Trabajo pendiente y definición de terminado

| Área | Estado de corte | Para cerrar |
| --- | --- | --- |
| X.1–X.2 | Documentación/implementación previa existente; matriz final pendiente | Requisitos y pruebas enlazados, sin omisiones |
| X.3 | SQLite catálogo snapshot corregido; stores alternativos pendientes | Equivalencia o restricción documentada y probada |
| X.4 | Registro Wallet con control atómico; revisión transversal pendiente | Autorización, prueba de propiedad, auditoría y carreras verificadas |
| X.5 | Presupuestos transaccionales endurecidos; auditoría final pendiente | Caminos heredados y cambios concurrentes cubiertos |
| X.6 | Docs/OpenAPI parcialmente corregidos; auditoría completa pendiente | Matriz HTTP/handlers/OpenAPI/tests coincidente |
| X.7 | Fail-closed de operaciones autoaprobadas; autoridad avanzada pendiente | Revalidación/roles/evidencia o diferimientos explícitos y seguros |
| Validación | `go test -count=1 ./...` PASS según usuario | Compilación, integración, seguridad y aceptación según alcance |

## Archivos guía de lectura obligatoria

1. `docs/scavium-faucet/impl26-iter35-master-prompt-consolidated.md` (prompt de reanudación).
2. `docs/scavium-faucet/impl26-iter35-original-prompt-recovered.md` (copia literal del prompt `.agent/current-prompt.md`; no necesariamente el primer prompt del chat).
3. `cmd/scavium-faucet/.agent/rules.md` y `commands.md`.
4. `docs/scavium-faucet/phasex-extensions-roadmap.md`.
5. `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md`.
6. `docs/scavium-faucet/phasex7-onchain-authority.md`.
7. `docs/scavium-faucet/api.md`, `openapi.yaml`, `configuration.md`, `security.md`.

## Regla de reanudación

No rehacer los incrementales 1–35 ni cambiar impl26. Abrir el ZIP completo actualizado del usuario, leer archivos reales, contrastar la matriz, corregir por bloques con iteraciones internas, y generar incremental 36 únicamente si hay nuevos cambios. La siguiente conversación puede empezar adjuntando el ZIP completo `impl26.iter35.zip` y el prompt maestro consolidado. El ZIP documental de este corte se puede aplicar a `docs/scavium-faucet/` sin afectar la ejecución.

## Límites de evidencia

El prompt original literal del primer mensaje de esta conversación no se ha recuperado. No hay base para afirmar que todas las fases X.1–X.7 estén cerradas; la suite verde acredita solamente los tests existentes. Las referencias a cambios de iteraciones 1–35 proceden del historial documental del repositorio y de los mensajes de este chat; para tomar decisiones técnicas prevalece el código ZIP.


Corte de trabajo interno 1531 (NO APLICADO): cancelacion en fronteras persistentes; PASS focalizadas y race de cuatro paquetes; acceptance 1396 pendiente. Base acumulativa diferencial desde 1471. Dependencias offline Go 1.23.2 en ZIP separado.
