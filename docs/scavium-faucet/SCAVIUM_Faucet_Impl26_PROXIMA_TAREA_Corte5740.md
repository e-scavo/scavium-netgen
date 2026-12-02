# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 5740

**Aplicada 5580. Ultima generada 5740 (NO aplicada). Siguiente 5741. NO APLICAR TODAVIA.** Entregar siguiente ZIP `scavium-netgen-phaseX.impl26.iter5581-N.zip` calculado desde 5580, preservando todo desde 5581; actualizar auditoria append-only y tres documentos de corte, log/manifiesto CRC/SHA.

## Trabajo siguiente

1. Revisar consumidores reales y compatibilidad de escritores de claims generic noncatalog, sin equipararlos erroneamente a los tres catalog-aware legacy que ya verifican payout bajo SQLite BEGIN IMMEDIATE. Consolidar cierres de claims/reconciliacion y contratos Wallet/backend con pruebas RED/GREEN en lugar de nuevos utilitarios marginales.
2. Mantener en `RateLimitExceededAt` la validacion temporal de cuota del corte 5740: rechazo de timestamps futuros mas alla de un segundo de desfase para cubrir el intervalo entre lectura status y commit Allow. No cambiar arbitrariamente esa tolerancia sin pruebas transversales.
3. PX1 snapshots originales/aceptacion; PX5.1 proxy/firewall/XFF/roles desplegados; PX5.2 Flutter Wallet final, captcha/riesgo/proof-IP/campanas y E2E; PX5.3 custodias Ed25519 con rotacion y aprobacion independiente; PX5.4/PX6.1 EVM externo finality/reorg; PX5.5 SQLite integral y race general diferidas, E2E historicos del usuario. La migracion 069 incluida en el acumulado desde 5705 requiere validacion local de upgrade. Bloqueos externos no impiden continuar otras tareas.
4. Falla Campaign1178 preexistente reproducida en corte 5705, prohibido debilitar revocacion verificada para ocultarla. Siete hashes del manifiesto 5580 discrepantes; no reparar sin material fuente. No modificar fallback, go.mod/go.sum ni red proxy/XFF sin necesidad.

## Validaciones 5721-5740

RED reales de catalogo legacy y fecha futura de cuota; GREEN con correcciones de regresiones. Barrido focal final 92 ejecuciones principales y 53 subpruebas PASS, `go vet -tests=false` ocho paquetes PASS y `go build` Faucet PASS. No suites integrales ni race general. Global 82% implementado/18% pendiente (+0 pp), X.5 sin ponderacion historica. No hito general adicional cerrado. 
