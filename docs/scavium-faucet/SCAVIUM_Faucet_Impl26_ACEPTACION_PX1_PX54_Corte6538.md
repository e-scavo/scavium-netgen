# SCAVIUM Faucet — Aceptación PX1 y PX5.4 — Corte 6538

## PX1 — ensayo de migración sobre SQLite LEGADA consistente

Se conserva `scripts/accept-impl26-px1-legacy-upgrade-6491.py`: `--execute` usa un clon descartable con la CLI Go, valida su bundle y exige la huella de identidad por fila del corte 6530. **6537** impide aceptar un bundle SQLite válido que no tenga las tablas originales `requests` y `transactions` (presentes desde migración 001), manteniendo opcionales las tablas posteriores como `signed_transaction_attempts` para migraciones anteriores a su creación. No se suprimen las validaciones Go ni se relajan controles de SHA.

Ejecutar en DEV **sólo si existe una copia SQLite histórica real y consistente**, nunca la DB productiva ni un `cp` de una DB abierta en WAL:

```bash
python3 scripts/accept-impl26-px1-legacy-upgrade-6491.py \
  --database /ruta/protegida/COPIA-legada.sqlite \
  --binary bin/sqlite-upgrade-rehearsal \
  --output-dir /ruta/protegida/ensayo-px1-NUEVO \
  --expect-before-migrations N --execute
```

Sustituir `N` por el inventario histórico **verificado**, no por un número supuesto. Es imprescindible que el directorio de salida NO exista aún. PASS local no valida restauración en servicio en vivo ni autoriza un cutover.

## PX5.4 — seguridad previa y evidencia offline

**6534** incorpora `scripts/impl26/preflight_px54_quiet_6534.py`, que sobre una **copia consistente offline** inspecciona reclamaciones no terminales, firmados sin resolver, barrera `broadcast_inflight`, fence propietario y expiry canónico. Los reclamos `paused` se marcan **REVIEW_REQUIRED** hasta que un responsable revise expresamente su estado; esto incluye los dos reclamos `paused` históricos reportados en TESTNET, por lo que NO debe esperarse PASS automático al usar una copia real. La salida contiene conteos agregados, nunca firmas ni direcciones.

```bash
python3 scripts/impl26/preflight_px54_quiet_6534.py \
  --database /ruta/protegida/failover-before.sqlite \
  --expected-claim-id claim_e982cdf56e6c1377e70b66174e33d115
```

**6535/6538** añade un verificador unificado de dos copias. Exige preflight en ambas, comparación íntegra de las tablas durables y SHA256 antes/después de las lecturas. El JSON opcional se crea con modo 0600 y no puede sobrescribirse:

```bash
python3 scripts/impl26/verify_px54_failover_evidence_6535.py \
  --before /ruta/protegida/failover-before.sqlite \
  --after /ruta/protegida/failover-after.sqlite \
  --expected-claim-id claim_e982cdf56e6c1377e70b66174e33d115 \
  --evidence-file /ruta/protegida/px54-evidencia-NUEVA.json
```

Por defecto, **cualquier cambio del cerco** se considera REVIEW_REQUIRED. Si durante una intervención real se espera un incremento de la generación, puede usarse **explícitamente** `--allow-fence-generation-advance`. Solo acepta el aumento monotónico del campo `generation` cuando ambos cercos son singleton liberados (`owner=''`, expiry de época), su esquema coincide exactamente y **ninguna otra tabla durable cambió**. Jamás acepta cambios de status, firmas o broadcast bajo esa opción.

**Incluso PASS no demuestra failover ni ausencia de doble broadcast.** Siguen obligatorias ventana quiescente autorizada, captura independiente de las copias, revisión de logs de sender, servicio y recibo RPC histórico, respaldo y plan de rollback. **No ejecutar failover real ni reiniciar servicios por estas instrucciones.**

## Separación de aceptación local y operativa

Estas herramientas se ejecutaron con SQLite sintéticas y pruebas negativas. No se usó la SQLite real de TESTNET ni se efectuó failover real. La evidencia de reinicio systemd anterior sigue aceptada; no confundir reinicio con failover completo.
