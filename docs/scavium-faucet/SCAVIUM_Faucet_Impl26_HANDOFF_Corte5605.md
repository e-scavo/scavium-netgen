# SCAVIUM Faucet - Implementacion 26 - HANDOFF Corte5605

**ULTIMA BASE EFECTIVAMENTE APLICADA: 5580** (confirmacion del usuario). **Nuevo ZIP generado NO APLICADO: 5581-5605**, diferencia acumulativa desde 5580 que incluye integro el incremento previo 5581-5591. Proxima iteracion **5606**; **NO APLICAR TODAVIA** (faltan aceptacion Wallet Flutter y otros hitos generales). No modificar la base a 5591 sin confirmacion del usuario. No resucitar el rango 5457-5580.

## Implementacion efectiva desde 5592

1. **5592-5595:** `AddressStatus` (memoria/SQLite) ahora deriva resumen de elegibilidad del token predeterminado, el mismo que usa POST claim sin `token_id`, y no del peor estado de otro token. Cooldown y nextEligible provienen del default, con cuotas individuales preservadas en `tokens`. Campo global `daily_budget` corregido para representar presupuesto global real (antes `TokenByID("")` lo confundia con cuota default). Pruebas RED/GREEN, writer SQLite real y HTTP.
2. **5596-5597:** adaptador in-memory ahora respeta `paused`/`maintenance` en Status, AddressStatus y CreateClaim para claims nuevos; no inserta ni consume prueba ante inactividad. Replays idempotentes historicos se conservan incluso durante pausa. RED/GREEN.
3. **5598:** ambos endpoints de Wallet validan default en segundo lugar del catalogo, token secundario insolvente y presupuestos global/token diferentes (SQLite/HTTP PASS).
4. **5599-5600:** reparado mapeo de rechazos `invalid_claim_timestamp` de SQLite que aparecian como `daily_budget_exceeded` con `used <nil>`; helper tipa razon del writer y evita panics por evidencia economica ausente cuando policy cambia entre preflight y write. SQLite rechazo, rollback/idempotencia y recuperacion PASS.
5. **5601-5603:** paridad tras claim secundario de memoria/SQLite, HTTP 403 `claim_rejected` ante timestamp invalido (sin exponer 429), y fallback historico a `native` si falta default_token_id. Test 5603 inicialmente RED y corregido.
6. **5604:** barrido focal cruzado, correccion test de 5591 `TestIter5582` que usaba fecha futura y aprobaba por rechazo mal clasificado; fecha real anterior al writer ahora comprueba el rechazo genuino de quota. **90 pruebas principales + 72 subpruebas PASS**, `go vet -tests=false` ocho paquetes PASS y `go build ./cmd/scavium-faucet/...` PASS.
7. **5605:** consolidacion documental, API Wallet aclarada, auditoria historica append-only, tres documentos Corte5605, log/manifiesto SHA256 y ZIP revalidado.

No se modifica go.mod, go.sum, esquema SQL, fallback, politica de proxy ni revocacion ordinaria de tokens verificados. Auditoria `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` preservada como prefijo literal del 5591; solo se agrega esta seccion final. **La version antigua Corte5591 continua incluida en el acumulativo**, pues 5591 NO ha sido aplicada.

## Estado hito general y limitaciones

- **PX1:** snapshots historicos originales y aceptacion externa pendientes.
- **PX5.1:** operacion real proxy/firewall/XFF y roles pendiente.
- **PX5.2:** contratos Wallet/backend mejorados y pruebas focales nuevas; falta integracion Flutter Wallet completa, aceptacion externa de flujo de solicitudes, captcha/rate-limit/campana/Wallet proof bajo entorno integrado; hito general abierto.
- **PX5.3:** aprobacion independiente real, custodia/rotacion Ed25519; bloqueado externamente.
- **PX5.4 / PX6.1:** EVM RPC externo, finality/reorg y pruebas end-to-end; bloqueados externamente.
- **PX5.5:** SQLite integral concluyente, race general y E2E historicos del usuario diferidos; no equivalen a los tests focales ejecutados.

**82% global historico implementado / 18% pendiente; 0 puntos porcentuales recalculados.** No existe formula anterior verificable para X.5, por hito o porcentaje funcional independiente. No declarar hitos generales nuevos cerrados; si cerraron tres bloques funcionales internos del backend, no representan aceptacion de PX5.2 final.

**ATENCION HEREDADA:** ZIP 5580 tiene 7 ficheros de tests con SHA256 distinto de su manifiesto de 5580. El log de validacion 5580 faltaba en aquel ZIP pero el adjunto externo coincidia con su SHA, restaurado en el incremental 5591. No reparar los siete tests a ciegas; el incremental 5605 compara con el contenido fisico del ZIP aplicado declarado. Ningun archivo eliminado o renombrado.

Siguiente conversacion: leer estos tres documentos, auditoria append-only, log y manifiesto; continuar desde 5606 con base aplicada 5580 hasta confirmacion posterior; repetir iteraciones efectivas y pruebas focales, luego diferencial acumulativo `scavium-netgen-phaseX.impl26.iter5581-N.zip`.

**Nota de manifiestos acumulativos:** `SCAVIUM_Faucet_Impl26_MANIFEST_Corte5591.sha256` se conserva como evidencia historica del ZIP 5591. Sus hashes para archivos despues modificados durante 5592-5605 NO representan los bytes finales de 5605. Para validar el contenido actual de este ZIP usar exclusivamente `SCAVIUM_Faucet_Impl26_MANIFEST_Corte5605.sha256` (y el SHA256 externo del ZIP). No interpretar esas diferencias esperadas entre cortes como perdidas de codigo.
