# Entrega incremental — SCAVIUM Faucet Impl26 PhaseX / 6573

Base única: `scavium-netgen-phaseX.impl26.iter6572.1.implementado.zip`, SHA256 `36a2c12de0e5daf84bab90b4d46ad6ef3222c3be375a8e4c5485786adef71dc3`. Aplicar sobre base completa 6572.1, no sobre un corte anterior. ZIP parcial sólo nuevos/modificados, preimágenes, auditoría append-only, manifiesto y continuidad. El corte 6572.1 está aplicado/desplegado según evidencia remitida por operador; este 6573 no fue aplicado en DEV ni TESTNET del operador.

## Cambios

- Frontend administrativo embebido: controles Owner–Admin para token/campaña managed (hold/release) y catálogo (curate/suspend/restore), separados. Lectura fresca, CAS, identificación del recurso, confirmación explícita, razón para hold/release, recuperación por marcador de sesión antes de cada escritura, no replay automático, no nuevos permisos. Un hold de token puede heredarse; el backend conserva decisión sobre holds propios. La moderación de publicación no autoriza distribución y suspend exige autorización raw deshabilitada. El panel no contiene acciones de transferencia, reclamo, firma blockchain o activación owner.
- Escenario transversal de prueba: cuatro depósitos sintéticos acreditados por el escritor real, dos recargas en campaña activa, hold padre/hijo y release independiente, reactivación token/campaña, desactivación/edición, scopes privados con audiencia obligatoria, suspensión/restauración, persistencia y conservación de créditos. Sin broadcast ni red remota.
- Documento estable `SCAVIUM_Faucet_Impl26_TESTNET_RC.md` y referencias en reglas, comandos, handoff, prompt, siguiente tarea y X.5.
- No se cambia Go productivo, contrato 6572 r2, schema, APIs, contabilidad, worker ni dependencias. No se entrega nueva implementación Wallet.

## Validación DEV

Comprobar el checksum externo del ZIP, aplicar conservando rutas `scavium-netgen/`; desde la raíz:

```bash
python3 scripts/impl26/verify_impl26_delivery_6573.py --check-cut-6573
set -o pipefail
FOCUSED_PASSES=2 GO_TEST_TIMEOUT=180s bash scripts/check-impl26-functional-6573.sh 2>&1 | tee /tmp/scavium-impl26-6573-dev.log
resultado=${PIPESTATUS[0]}
printf 'Resultado focal: %s\n' "$resultado"
```

El runner requiere Node.js para fixtures JS y Go local del proyecto, no instala ni modifica toolchain. Si PASS, `make clean && make build` en DEV; la publicación TESTNET requiere procedimiento Phase30 y autorización aparte. Ver `SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6573.log` para ejecución local. No suite integral durante este corte. La prueba VM de JS no equivale a navegador real; pendiente smoke del panel en TESTNET y prueba Wallet de transiciones faltantes con recurso separado y autorizado. La conservación del marcador de recuperación es por sesión de pestaña, no persistencia durable en servidor: reconciliar con audit/estado; si se cierra la pestaña se puede perder el marcador. No repetir operaciones SCPROV1.

## Diferidos y continuidad

No se declara cierre operativo RC1/RC2 ni RC final. Mantener el backlog y objetivo acordado en TESTNET_RC, X5 y handoff. No elevar porcentaje histórico arbitrariamente. Verificador histórico 6572.1 se ejecuta en sombra auténtica con preimágenes; audit 6571.1 original ausente permanece explícito.


Integridad histórica: el ZIP operador 6572.1 sin modificaciones falla su propio verificador en `owner_campaign_store_fence_iter5837_test.go` (hash recibido `1aad91e8ce91d618ad85d9165269e223dfc2606a2a1c4bafcd2051dafc8b486b`). El ZIP 6572 contiene los bytes sellados `0e1f59a070db2659a56171896be79bf869a25b604ba8cf2c13a8ce2fc114e4b1`. Diferencia exclusiva de agrupación de imports; se restaura el archivo sellado, se conserva preimagen 6572.1 y se ejecuta su test dos veces. La sombra verifica 6572.1 tras esta reparación autenticada, no afirma que el ZIP operador original pase sin reparación. No se alteran manifests anteriores ni lógica de pruebas.
