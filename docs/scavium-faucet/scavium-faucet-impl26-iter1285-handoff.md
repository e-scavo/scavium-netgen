# SCAVIUM Faucet — Handoff / corte aplicado 1285


## Corte aplicado por el usuario — 1285 (20/11/2026)

**Fuente de verdad nueva:** ZIP COMPLETO adjuntado por el usuario `scavium-netgen-phaseX.impl26.iter1051-1285.zip`, que declara implementación 26 con todos los incrementales 1051–1285 ya aplicados. Su CRC/ZIP comprobado: PASS. `go.mod` declara Go 1.23.2. **No volver a aplicar 1285** ni partir de 1050. Cualquier cambio futuro será diferencial respecto de este ZIP completo aplicado, con numeración **1286 en adelante**. El ZIP de dependencias no forma parte del diferencial.

**Regla de cierre documental solicitada:** el usuario pidió que el ZIP de entrega de este chat se etiquete como incremental 1285; al ser el 1285 ya aplicado, el corte entregado es exclusivamente documental, sin cambios productivos ni reenumeración ficticia. El próximo chat iniciará cambios de implementación en 1286.

### Resultados reales del usuario

El usuario ejecutó `scripts/verify-impl26-all-after1050.sh`, creado manualmente para ejecutar scripts `.sh`, `.py`, `.js` que incluyan `iterNNNN` con NNNN >1050. Resultado reportado en el log aportado: **107 ejecuciones; 65 PASS; 42 FAIL; 0 SKIP**. No afirmar PASS general. El script invoca Python directamente sin argumentos y ejecuta certificadores que requieren archivos temporales de otra sesión; no es un verificador end-to-end autosuficiente.

Causas observadas en el log:
- Muchos FAIL: `go: could not create module cache: mkdir /mnt/data: permission denied` o `mkdir /mnt/data` (portabilidad del entorno).
- Otros FAIL: `usage` de scripts Python con argumentos requeridos (`attest-impl26-iter1231.py`, `test-attest-impl26-iter1234.py`, `attest-impl26-iter1244-sqlite-contracts.py`, etc.).
- Otros FAIL: faltan `tests.txt`, `shard-XX.regex`, inventarios JSON y rutas temporales `/mnt/data/scavium-...` (evidencia histórica no incluida en el repositorio).
- **Dos FAIL no resueltos y no atribuibles sin prueba al entorno:** `verify-impl26-iter1204.sh` / `TestCampaign1202AuthorizedClaimSIGKILLDuringSQLiteWriteThenRecover` y `verify-impl26-iter1209.sh` / `TestCampaign1205StaleKilledWriterCannotResolveAuthorizedClaim`: `writer never reached uncommitted checkpoint`. Repetir focalizados, sin silenciar fallos, y estudiar temporización/checkpoint del proceso.
- Los scripts JavaScript `test-impl26-iter1277-admin-decimals.js` y `test-impl26-iter1282-admin-invalid-decimals.js` PASS.

El usuario indicó que luego ejecutó un `go test` general y un `-race`, pero **no aparecen sus salidas finales verificables en el archivo de log aportado**; su estado en este corte es **pendiente de corroborar**. La certificación histórica SQLite 893/893 con `-race` corresponde a una revisión anterior (1269), NO se debe extrapolar automáticamente al ZIP aplicado 1285.

### Estado técnico heredado

- 1051–1088: recuperación, journal, fencing, SIGKILL/reinicio, SQLite, cronología.
- 1089–1129: confirmación, ERC-20, autoridad X.7, administración, campañas.
- 1130–1225: recuperación multiproceso, journal durable, lease y fencing, SQLite rollback, commit antes/después, cronología de pruebas de confirmación; defectos productivos 1170, 1220 y 1224 corregidos.
- 1227–1251: matriz X.1–X.7 de 46 contratos; 34/46 con evidencia focalizada, 12 sin mapeo, 0/46 certificados integralmente.
- 1252–1269: suite SQLite 893/893 con `-race` certificada para revisión 1269 (16 shards, inventario individual); no equivalente a cobertura total.
- 1270–1285: defectos productivos corregidos en decimales ERC-20 (0 válido, rango 0..255), `TOKENS_JSON` explícitamente vacío, panel administrativo, validación previa de NaN/Infinity/fracciones; regresiones de Go y JS. Último ZIP incremental histórico 1285 fue aplicado por el usuario.

**Estimaciones históricas, no medición:** persistencia/journal 97%; recuperación/concurrencia 96%; reorg/finality 95%; PhaseX.5 97%; global PhaseX **82% implementado / 18% pendiente**. No incrementar sin evidencia.

### Pendientes priorizados y próxima tarea

1. **Primera tarea 1286:** inspeccionar ZIP completo aplicado y auditoría; revisar portabilidad de scripts históricos con `/mnt/data`, diseñar runner que clasifique `standalone`, `requiere argumentos`, `requiere artefactos previos`, `no portable` y ejecutar verificaciones representativas; priorizar especialmente reproducir los dos fallos 1204/1209 en entorno Go 1.23.2 y sin dependencias de rutas de otra máquina.
2. Auditar rutas productivas de autorización X.7 y activación de campañas (todos los endpoints y bypass), configuración dinámica de tokens, validación de importes/decimales; escribir pruebas adversariales que fallen antes de la corrección y pasen después. **No gastar todo el bloque en verificadores**.
3. Cerrar aceptación X.1–X.7: 12 requisitos sin evidencia focalizada y 46 sin certificación integral; no asociar tests débilmente relacionados a requisitos.
4. Atomicidad: interrupción durante `COMMIT` productivo (distinta de kill antes/después), preservar invariantes del journal y fencing.
5. Reejecutar suite general y `-race` sobre 1285 o posterior, y SQLite por shards cuando sea necesario. Validación navegador/Wallet/EVM real permanece diferida hasta autorización explícita.
6. Varias iteraciones internas **reales, acumulativas, con código productivo cuando se justifique**, pruebas y auditoría; entregar un único ZIP incremental diferencial contra ZIP completo 1285, recomendar aplicación solo al cierre de un bloque suficientemente amplio. Mantener audit `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` actualizado.

## Entorno Go 1.23.2 y dependencias offline del proyecto

**Obligatorio, adicional a todas las reglas históricas.** Buscar primero entre las Fuentes compartidas del proyecto SCAVIUM Faucet el archivo `scavium-go123-dependencies-impl26-v2.zip` (166 módulos Go y metadatos, incluidos `.mod` históricos). Comprobar que el ZIP completo se puede leer y extraer: figurar en Fuentes no prueba acceso a bytes. En el corte 1285 de este chat los bytes sí estuvieron accesibles y el ZIP contiene `cache/download/...` (formato de caché Go). Verificar estructura e integridad antes de restaurar.

Restaurar la caché de módulos en una ruta **escribible y local del entorno activo** (por ejemplo `$HOME/.cache/scavium-go-mod`), sin asumir que `/mnt/data` existe en la máquina del usuario. Para un ZIP con raíz `cache/download`, extraerlo dentro de `$GOMODCACHE` de modo que quede `$GOMODCACHE/cache/download/...`; usar `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local` en verificaciones offline. Para Go 1.23.2 verificar `go version` y que `go.mod` declara `go 1.23.2`. No actualizar `go.mod`, `go.sum` ni dependencias innecesariamente. Si el ZIP no es accesible, pedir que se adjunte antes de pruebas con módulos faltantes. No volver a generar ni solicitar 166 módulos si funciona. Mantener el ZIP de dependencias separado de ZIPs incrementales. Distinguir PASS, FAIL, SKIP y no ejecutado, con comandos y evidencia.

**Advertencia:** `GOPROXY=off` requiere que los módulos ya estén disponibles en la caché restaurada. No tratar un ZIP de caché como un servidor HTTP de proxy; no inventar un servidor local. El siguiente chat puede usar la caché Go offline sin tráfico de red.

## Fuentes que deben leerse en el siguiente chat

`docs/scavium-faucet/phasex-impl26-static-implementation-audit.md`, `phasex-extensions-roadmap.md`, `phasex7-onchain-authority.md`, `phasex-impl26-iter1227-1229-crossphase-acceptance-matrix.md`, documentos de estado 1274–1285, `.agent/rules.md`, `.agent/commands.md`, y el código productivo real. Verificar rutas exactas en ZIP; no inventar documentación ausente.


Corte de trabajo interno 1531 (NO APLICADO): cancelacion en fronteras persistentes; PASS focalizadas y race de cuatro paquetes; acceptance 1396 pendiente. Base acumulativa diferencial desde 1471. Dependencias offline Go 1.23.2 en ZIP separado.
