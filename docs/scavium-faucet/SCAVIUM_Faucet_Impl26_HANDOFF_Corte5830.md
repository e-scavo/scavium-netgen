# SCAVIUM Faucet - Implementacion 26 - HANDOFF corte 5830

**Ultima base APLICADA confirmada por el usuario: 5822. Ultimo diferencial GENERADO: 5823-5830, NO aplicado. Siguiente iteracion: 5831. Recomendacion: NO APLICAR TODAVIA.** No volver a usar 5580 como base del siguiente ZIP: 5580 fue una referencia historica valida cuando se redactaron cortes previos, pero el usuario ya aplico 5822. Esta aclaracion figura al FINAL de la auditoria append-only, sin alterar su inicio ni sus cortes historicos.

## Cambios reales del corte 5823-5830

- **5823**: faltaba fisicamente la migracion `069_claim_address_nocase_index.sql` en el ZIP 5822 aplicado pese a que su manifiesto/auditoria la mencionaban. Se restituye con `CREATE INDEX IF NOT EXISTS idx_requests_address_nocase_5696 ON requests(address COLLATE NOCASE)`. Tests 5696 y 5698 x2 PASS: indice usado y upgrade preserva historial de claims.
- **5824**: nuevo test HTTP real `owner_campaign_lost_response_iter5824_test.go`: firma Ethereum, create keyed, reinicio/reapertura de SQLite, retry con clave y payload originales y CHALLENGE NUEVO, update CAS keyed, disable keyed; una sola auditoria y receipt por mutacion; replay del challenge antiguo 401, reutilizacion de clave para payload diferente 409 y prueba devuelta sin consumir.
- **5825**: RED focal antes de correccion: receipt create obsoleto devolvia 503. GREEN luego de cambiar `handler.go`: create superseded 409 `campaign_version_conflict`; disable superseded 409 `campaign_disable_superseded`; update ya mapeaba 409. No se toca autoridad, revocacion, wallet verification ni transaction commit.
- **5826**: focal SQLite/journal/campaign/owner x2; HTTP owner x2; `go vet -p 2 -tests=false` seis paquetes; `go build -p 2 ./cmd/scavium-faucet/...` PASS usando Go 1.23.2 offline.
- **5827**: prueba agregada de no consumo de wallet challenge en replays obsoletos create/update/disable. PASS focal.
- **5828-5830**: actualizacion API/append-only audit/tres docs de continuidad, logs y manifiesto, comparacion ZIP byte a byte contra la base efectiva 5822. No contabilizar como implementacion de codigo.

## Integridad heredada del corte 5822

Comparacion del manifiesto externo Corte5822 (199 entradas) frente al ZIP **suministrado**: 28 entradas ausentes (27 logs, mas migracion 069) y 10 archivos de test con SHA256 distinto. El nuevo corte toma como autoridad los BYTES del ZIP 5822 y no sustituye los 10 archivos con versiones supuestas. Ver `SCAVIUM_Faucet_Impl26_BASE5822_INTEGRIDAD_Corte5830.log`. Las siete diferencias historicas de la base 5580 son un asunto separado.

## Estado y pruebas

- **PX5.2 backend:** recuperacion firmada POST/PUT Owner Wallet keyed tras perdida de respuesta del commit, con nuevo challenge y recibos, cerrada focalmente para pareja SQLite con identidad de Store compartida. No equivaler a aceptacion Flutter ni E2E productivo.
- **PX1:** snapshots y aceptacion historica; **PX5.1:** proxy/firewall/XFF/roles reales; **PX5.2 restante:** Flutter Wallet/captcha/riesgo/proof-IP/E2E y otros adaptadores; **PX5.3:** custodia real Ed25519/rotacion/aprobacion independiente; **PX5.4 y PX6.1:** RPC EVM externo/finality/reorg; **PX5.5:** validaciones integrales del usuario. Ningun hito general adicional cerrado.
- **Diferidas por acuerdo:** SQLite integral concluyente, `go test -race` general y E2E prolongados. **No ejecutadas por entorno:** Flutter Wallet real, nodo RPC externo, migracion 069 sobre base de datos real del usuario. La compilacion del Faucet, vet y pruebas focales SI se ejecutaron con resultado PASS, ver log.
- No se tocan: prohibicion ordinaria de deshabilitar tokens verificados, fallbacks, proxy/XFF, go.mod/go.sum y custodias reales.
- **Global historico: 82% implementado/18% pendiente (+0 pp). X.5 y avance funcional separado sin ponderacion historica; no inventar porcentajes.**

## Proxima tarea

Leer `SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte5830.md` y `SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte5830.md`. Continuar codigo y pruebas focalizadas desde bytes del ultimo estado GENERADO, emitir solo diferencia 5831-N frente a ultima base APLICADA 5822 hasta que el usuario indique otra aplicacion. No generar ZIP acumulativo desde 5580. La discrepancia 5822 queda registrada, sin impedir avances independientes. NO APLICAR TODAVIA.
