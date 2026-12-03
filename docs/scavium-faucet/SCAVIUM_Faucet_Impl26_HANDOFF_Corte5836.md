# SCAVIUM Faucet — Implementación 26 — HANDOFF corte 5836

**Última base APLICADA: 5822. Último incremental GENERADO: 5836, NO aplicado. Siguiente 5837. Nuevo ZIP acumulativo `scavium-netgen-phaseX.impl26.iter5823-5836.zip`, siempre comparado con los bytes REALES del ZIP 5822 aplicado. NO APLICAR TODAVÍA.**

## Implementaciones 5831–5834 (cuatro ciclos técnicos reales)

1. **5831:** en reintentos owner keyed con token ya desactivado, preflight rechazaba antes de llegar al ledger (HTTP 400). Test RED create/update. Corrección en `admin/owner_business_preflight_iter5791.go`: permitir acceso a ledger solo para keyed, conservando comprobación de propiedad; SQLite impone rechazo 409 de receipt obsoleto. GREEN x2 y challenge no consumido.
2. **5832:** wrapper del lector Wallet ocultaba identidad de Store y se aceptaba creación 201 sin atomicidad. RED real, corrección en `httpapi/owner_campaign_wallet_atomic_iter5801.go`: fail-closed 503 cuando writer oficial SQLite no puede probar emparejamiento; no se consume proof. GREEN.
3. **5833:** wrapper del admin ocultaba identidad y aceptaba otro 201 inseguro. RED real; se exige transacción compartida cuando un extremo revela que usa Store SQLite. Se corrigió regresión histórica `owner_campaign_sqlite_iter3938_test.go` sustituyendo proof ficticio por firma real y challenge SQLite del mismo Store. GREEN y regresión Owner HTTP x2 PASS.
4. **5834:** test de wrappers extendido a UPDATE y DISABLE con pruebas firmadas, versiones y consumo, PASS x3. Vet seis paquetes y build completo Faucet PASS. Filtrado SQLite preciso PASS; intento de selección SQLite excesivamente amplia interrumpido por timeout (NO concluyente).

**5835–5836**: documentación `api.md`, auditoría append-only, logs, 3 documentos de continuidad, manifiesto y empaquetado diferencial. Son consolidación, no cambios técnicos productivos adicionales.

## Integridad y restricciones

- Se conserva el contenido anterior del corte 5830, incluidos `handler.go`, test de recuperación, migración 069, docs y logs. No se modifica la revocación ordinaria de tokens verificados, fallbacks, proxy/XFF, go.mod ni go.sum.
- 28 entradas ausentes y 10 hashes discordantes del viejo manifiesto 5822: **incidencia histórica**, no corrupción nueva. El usuario identificó parte de los logs excluidos por `.gitignore`; no se restauraron ficticiamente. La migración 069 ya está en el acumulativo.
- Pruebas focales PASS: wrapper POST/PUT/disable, revocación después de commit, regresión Owner HTTP, tests selectivos SQLite, vet y build. El filtro SQLite amplio terminó por timeout y NO acredita éxito. Pruebas integrales SQLite/race/E2E largos DIFERIDAS al usuario.

## Hitos y pendientes

PX1 snapshots/aceptación; PX5.1 proxy/firewall/XFF/roles reales; PX5.2 Flutter Wallet/captcha/riesgo/proof-IP/E2E y topologías de wrappers externos; PX5.3 custodia/rotación/firmas independientes Ed25519 reales; PX5.4 y PX6.1 RPC EVM/finality/reorg con infraestructura real; PX5.5 suites integrales diferidas. Migración 069 con datos reales pendiente. **Cero nuevos hitos generales cerrados. Global histórico 82% implementado, 18% pendiente, delta +0 pp. X.5 no tiene fórmula reproducible.**

**Limitación residual de wrapper:** cuando ambos extremos son decoradores opacos y ninguno revela identidad SQLite, el sistema no puede inferir la base compartida. No declarar atomicidad en ese cableado; validar configuración/contratos con el usuario. La ruta oficial SQLite con identidad de Store compartida sí queda focalmente verificada.

Continuar desde **5837** usando el árbol final **generado** 5836, pero emitir solamente la diferencia acumulada **5823–N** relativa a la base **aplicada** 5822. Mantener el prefijo histórico de auditoría byte por byte y tres archivos de continuidad con nombres exactos.
