# SCAVIUM Faucet — Implementación 26 — HANDOFF Corte6152

**BASE APLICADA CONFIRMADA POR EL USUARIO: ZIP completo 6143 adjunto**, cuyo contenido incluye los archivos del correctivo 6143.1–6143.6. Se utiliza exactamente ese snapshot físico como base, sin inferir aplicaciones adicionales. **ÚLTIMO GENERADO: 6152; próximo: 6153.** Incremental diferencial acumulativo **6144–6152 respecto de ese ZIP 6143**; no volver a aplicar incrementales anteriores sobre esta base.

## Cambios de producto y pruebas

- **6144–6146 (ciclo de barreras de recibos):** test de deriva de DDL con nombre idéntico; producción `migration_historical_receipt_guards_iter6145.go` + llamada desde `Store.Migrate`; comparación lexical de las **20** definiciones de triggers de las migraciones 076–095 contra SQLite real. Cobertura de los 20 nombres eliminados y variante de formato equivalente. Antes se verificaban íntegramente 096–101 y el índice 013, pero no este conjunto histórico. No se toca ninguna migración SQL.
- **6147–6148 (ciclo CHECK RED→GREEN real):** dos casos RED mostraron aceptación de `CHECK` perteneciente a otra columna o a una restricción de tabla. Ahora el verificador de reparación de `ADD COLUMN` extrae y compara únicamente la declaración de la columna esperada; reconoce paréntesis anidados y nombres entrecomillados. Prueba positiva de reparación genuina. La comparación es **léxica y estricta**, no equivalencia semántica general.
- **6150 (compatibilidad de upgrades):** reaplicación focal de markers embebidos 020, 038, 039, 040 y 041 sobre columnas ya existentes; se reconstituyen los cinco markers y se preserva el DDL físico.

**Iteraciones con código o tests efectivamente intervenidos:** 6144, 6145, 6146, 6147, 6148 y 6150 (6). Validaciones posteriores: 6149, 6151 y 6152, sin contabilizarlas como cambios funcionales. RED inicial del 6144 no fue observado por timeout de compilación; no atribuirlo como reproducido. Dos subcasos RED del 6147 sí se reprodujeron y se resolvieron. Los logs se incluyen.

**Pruebas PASS:** 6144/6146/6147/6148 + 6132 x2; regresión migraciones/recibos históricos x1; replay 020/038/039/040/041 x3; diez tests corregidos del 6143.6 en cinco paquetes x2; `go vet` cinco paquetes y `go build ./cmd/scavium-faucet/...`. **Diferidas:** SQLite integral concluyente, `go test ./...`, `go test -race ./...`, E2E prolongados. **Sin validación externa:** SQLite productiva real, Ethereum RPC real, red/proxy/firewall, Flutter, custodios Ed25519/hardware. No confundir drift lexical con integridad criptográfica o seguridad ante control total de SQLite.

## Hitos y próximos pasos

Global histórico **82% → 82% (+0pp)**, 18% pendiente. PX5/X.5, % funcional granular y porcentajes por hito **sin denominador ponderado auditado; no inventar números**. Ningún hito general cerrado. **Subbloques cerrados focalmente:** 20 barreras DDL recibos 076–095, asociación de CHECK con columna reparada. PX1 exige upgrades reales 069–101 con backup, rollback y restore; PX5.1 despliegue proxy/firewall/XFF/roles; PX5.2 Flutter Web/Android/captcha/proof-IP/adapters y E2E; PX5.3 custodia/rotación Ed25519 independientes; PX5.4 RPC EVM real y fallos de red; PX5.5 integrales usuario; PX6.1 finality/reorg real; transversal contención sostenida y linaje histórico. La base actual NO contiene migraciones SQL nuevas (última 101).

**Decisión: APLICAR** diferencial 6144–6152 sobre el snapshot 6143 utilizado; conviene validar localmente las barreras, sin requerir suites integrales ahora. Respaldar SQLite antes de aplicación, pues el arranque verificará más triggers y rechazará deriva real: si hay una definición histórica divergente, no corregirla manualmente sin conservar evidencia e inspeccionarla.

El ZIP incluye auditoría append-only, los tres documentos de continuidad, manifiesto SHA256, DIFF de archivos, evidencias focales y validaciones. No borrar archivos de cortes anteriores.
