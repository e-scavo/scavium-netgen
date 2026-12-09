# SCAVIUM Faucet — HANDOFF Implementación 26 PhaseX — 6560.1 (9-dic-2026)

**Fuente efectiva:** ZIP completo `scavium-netgen-phaseX.impl26.iter6560.implementado.zip` aportado por el operador. El runner focal 6560 (Go SQLite, service/httpapi y negativos Python) dio PASS en dos pasadas, pero la entrega `verify_impl26_delivery_6560.py` devolvió **FAIL / salida 1**. **No se debe desplegar 6560 hasta solucionar el error de integridad.**

## Diagnóstico exacto

Al comparar el ZIP completo 6560 del operador con el incremental original se identificaron **solo tres diferencias** respecto de las entradas SHA256 selladas:

- `wallet_store_stage_iter6560_test.go`: una línea en blanco contiene un espacio; sin cambio funcional.
- `wallet_busy_probe_iter6560_test.go`: orden de imports tras formato Go; sin cambio funcional.
- `check-impl26-functional-6560.sh`: timeout de prueba SQLite `90s` a `180s`; ampliación razonable para DEV, sin modificar pruebas ni producción.

El resto de 12 archivos del manifiesto 6560 conserva su SHA original. El audit histórico anterior a 6560.1 se conserva byte por byte (2.745.276 bytes, SHA256 `7b2964e5f3d75d23ee9483b2df728ed3f02af6ac10b192d1ddedbc4a8c39af3a`).

## Corrección documental 6560.1

Se conserva intacto el manifiesto inicialmente entregado como `SCAVIUM_Faucet_Impl26_SHA256_Corte6560_ENTREGADO.txt` (SHA256 `d942293f0be4175e78b8aa42dc9c2e7749ad7524a869653b9612b5ff1dea8cef`). El manifiesto de referencia `...SHA256_Corte6560.txt` se reconcilia con los tres bytes-archivos reales del ZIP DEV del operador; un nuevo verificador sellado acepta **exclusivamente esas tres diferencias exactas**, comprueba el SHA del manifiesto original, verifica todos los componentes históricos de 6560 y el prefijo append-only del audit. El verificador original 6560 deja de ser aplicable directamente después de anexar nuevas entradas a la auditoría; utilizar el 6560.1.

No se modifica ningún archivo Go productivo, SQLite, configuración o Faucet operativo. No se desactivan verificaciones. **Esta subiteración solo repara la evidencia de integridad**; no soluciona por sí misma HTTP 503.

## TESTNET y siguiente paso

TESTNET continúa con **binario 6559** (instalación supervisada PASS, backup y smoke previos aceptados). El 6560 es instrumentación para diagnosticar `wallet_proof_unavailable`/503; NO se encuentra desplegado. Tras validación 6560.1 en DEV, corresponde plan de despliegue supervisado 6560, backup, rollback y relectura segura de logs `wallet proof storage diagnostic 6560`; evitar nuevas transacciones y desafíos repetidos solo para provocar fallos.

SCTEST1 ya desplegado, registrado, aprobado y publicado; no repetir. PX1 legacy primera instalación N/A, PX5.4 failover segunda VPS Faucet diferido Mainnet, PX6.1 formalidad/custodia pendientes. Mantener **82% global / 18% pendiente** y X.5 no recalculado. Wallet Flutter Phase10 sigue en paralelo.
