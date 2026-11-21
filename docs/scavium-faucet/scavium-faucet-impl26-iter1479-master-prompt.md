# PROMPT MAESTRO AUTOCONTENIDO — SCAVIUM Faucet / PhaseX / implementación 26 / corte 1479

Continuar exclusivamente SCAVIUM Faucet (`scavium-netgen`), PhaseX, implementación **26 fija**. Usar como fuente de verdad el ZIP acumulativo más reciente que adjunte el usuario; comprobar integridad, extraer y revisar archivos reales. La base del bloque actual fue el ZIP completo **1471** más los diferenciales **1474** y **1475–1479**. No duplicar incrementales ya aplicados. Mantener solo cambios nuevos en cada ZIP incremental, conservar rutas relativas y probar repetidamente antes de entregar. No mezclar otros proyectos ni ejecutar despliegues, Git o pagos reales.

**Documentación obligatoria:** leer `docs/scavium-faucet/scavium-faucet-impl26-iter1050-master-prompt.md` (contiene las reglas históricas y prompt anterior recuperable), `scavium-faucet-impl26-iter1479-handoff.md`, `scavium-faucet-impl26-iter1285-handoff.md`, `phasex-impl26-static-implementation-audit.md`, `phasex-impl26-iter1227-1229-crossphase-acceptance-matrix.md`, `phasex-extensions-roadmap.md`, `phasex7-onchain-authority.md` y `.agent/rules.md`. El primer prompt literal no está íntegramente recuperado: no inventarlo.

**Reglas centrales:** varias iteraciones internas sustantivas acumulativas, seguridad fail-closed, no doble payout, journal firmado durable, fencing/lease, finality y reorg canónicos, rollback SQLite y autorización X.7. No modificar interfaces/DB ni contratos probados sin causa demostrada. Tests sin omitir aserciones; registrar PASS/FAIL/PENDIENTE de forma explícita. Entregar un ZIP diferencial de bloque, no un repositorio completo, con auditoría histórica actualizada. La cifra 82%/18% es histórica; no subirla por más tests.

## Entorno Go 1.23.2 y dependencias offline del proyecto

1. Buscar primero `scavium-go123-dependencies-impl26-v2.zip` en las Fuentes compartidas de SCAVIUM Faucet.
2. Verificar acceso efectivo a bytes y extracción; no basta verlo listado.
3. Contiene 166 módulos y metadatos de resolución, incluidos `.mod` históricos. Restaurar `cache/download/` dentro de `$GOPATH/pkg/mod/` y verificar con `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`; usar Go 1.23.2 y un caché local aislado.
4. Si no se puede acceder, pedir adjuntar el archivo antes de pruebas con dependencias faltantes.
5. No actualizar innecesariamente `go.mod`, `go.sum`, dependencias o Go.
6. No incluir el ZIP de dependencias en los ZIP incrementales.
7. No regenerar ni solicitar los 166 módulos si el ZIP compartido es accesible y funciona.
8. Documentar pruebas PASS, FAIL, PENDIENTE y TIMEOUT de manera separada.

## Corte verificable

El usuario confirmó PASS integral de `scripts/verify-impl26-iter1396-full-acceptance.sh` sobre 1471. El bloque 1472–1474 añadió 3 testigos (15 total); el bloque 1475–1479 añade 5 (20 total) sin cambios Go productivos. Localmente: cobertura Python PASS, ejecución Go de los 20 testigos PASS, suites de httpapi/admin/config/faucet PASS; race focalizado TIMEOUT de herramienta, aceptación integral sobre 1479 PENDIENTE. Contratos: 46 inventariados, 20 con evidencia offline y 0 certificados integralmente. Próxima prioridad: brechas productivas concretas en X.1–X.7, integración EVM controlada y aceptación real, no solo scripts.

## Continuidad adicional del corte 1483 (aditiva)

Consultar `scavium-faucet-impl26-iter1483-handoff.md` y `phasex-impl26-iter1480-1483-realip-validation.md` antes de nuevas iteraciones. Desde 1479 se añadió un arreglo productivo de validación XFF/X-Real-IP con tests y race focalizado PASS; aceptación 1396 sobre el nuevo corte PENDIENTE. El usuario solicitó **acumular más hitos antes de aplicar el ZIP**. Mantener la sección «Entorno Go 1.23.2 y dependencias offline del proyecto» y todas las reglas previas, sin reemplazos.


## Continuidad posterior - corte 1512

El corte acumulativo actual de trabajo es 1512 sobre base completa 1471, sin aplicar por el usuario. Consultar `phasex-impl26-iter1512-handoff.md` y la auditoria historica; conservar todas las reglas anteriores. Pruebas nuevas 1508-1512 PASS, suites faucet/httpapi/abuse PASS; race faucet TIMEOUT; aceptacion integral pendiente. No confundir 20 testigos offline con certificacion integral (0/46).


Corte de trabajo interno 1531 (NO APLICADO): cancelacion en fronteras persistentes; PASS focalizadas y race de cuatro paquetes; acceptance 1396 pendiente. Base acumulativa diferencial desde 1471. Dependencias offline Go 1.23.2 en ZIP separado.
