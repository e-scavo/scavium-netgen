# SCAVIUM Faucet — HANDOFF operativo Implementación 26 PhaseX — Corte 6548 (6-dic-2026)

**Leer primero. Este archivo contiene el estado de aceptación real actualizado; no usar HANDOFF anteriores como estado vigente.**

## Fuente de verdad y aplicación

- Último ZIP completo entregado por el operador y confirmado con runner PASS: `scavium-netgen-phaseX.impl26.iter6542-6545.implementado(1).zip`, **DEV 6545**. El primer ZIP 6545 recibido carecía de cuatro scripts; el operador corrigió su extracción, mandó nueva versión, runner `check-impl26-functional-6542-6545.sh` PASS **40 x2 / exit 0**. Usar exclusivamente la segunda versión como base.
- **Este corte 6546–6548 es diferencial acumulativo sobre 6545 y aún NO ha sido aplicado por el operador**. Próxima iteración principal 6549; subiteraciones .N para correctivos. No declarar aplicado antes de recibir confirmación del operador.
- TESTNET mantiene **binario 6524**; se aplicó **solo cambio de entorno RPC** a HTTPS por puerto 443 para ambos proveedores, con backup y reinicio controlado el 6-dic. Servicio `active` `running`, `NRestarts=0`, health/ready PASS; administrador, operador y visor autenticados tras reinicio. No redeplegar binario innecesariamente.

## Evidencia operativa aceptada (NO repetir)

- r01 y r02 son **dos VPS RPC distintas**, confirmado por operador; NO son una segunda VPS Faucet. TLS y Chain ID 1987374788 PASS en ambas por HTTPS 443. Plan de configuración productiva PASS tras activar URLs HTTPS.
- PX6.1 observación dual **real** PASS con cabeza 9029356 en ambos, hash de bloque común coincidente, genesis coincidente, 11 validadores QBFT concordantes en ancla/head, relectura canónica PASS, pago histórico 1 SCAV recibido con éxito, hash `0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497` bloque 8980223, 49134 confirmaciones mínimas. Archivo privado existe solo en VPS `/root/scavium-faucet-acceptance/px61-dual-https-20261206T230514Z-629786.json` (no adjuntar a ZIP).
- PX5.1 tres roles activados y autenticados; permisos Go negativos PASS; custodia de credenciales en bóveda pendiente de constancia organizativa.
- PX5.2 web consulta histórica y navegación por historial PASS; MetaMask conectado a red SCAVIUM Testnet, elegibilidad consultada. No generar nuevos pagos solo para probar.
- PX5.4: reinicio systemd real PASS; 23 reclamos, 2 `paused` por `quarantine_unknown_broadcast_no_journal`, 0 unresolved, 0 unresolved signed, 0 broadcast inflight, fence liberado en captura consistente. Revisión histórica de ambos **aceptada** por operador y evidencias Explorer. No reabrir cuarentenas ni reintentar pagos. Failover entre servidores sigue pendiente por falta de **segunda VPS Faucet durante unos días**.

## Implementación real 6546–6548 (solo DEV, sin red externa durante elaboración)

- 6546: `scripts/impl26/attest_px61_dual_evidence_6546.py`: verificador OFFLINE de evidencia JSON privada del informe dual previamente capturado; coteja hashes, cadena, receipt, 1 SCAV, conteos y profundidad. Declaración explícita de VPS separadas no prueba operadores administrativos separados. Falla cerrado ante archivo inseguro, falso contenido y campos incoherentes.
- 6547: `scripts/impl26/inspect_px61_qbft_seals_6547.py`: NUEVA observación RPC de solo lectura, protegida por puente 6542. Decodifica extraData QBFT RLP del bloque histórico, exige sellos de longitud válida y quórum estructural ceil(2N/3), verifica ambos nodos, validadores y relectura canónica. **NO verifica recuperación ECDSA, signatarios únicos o prueba formal de finalidad**. Exige plan, confirm y destino JSON privado exclusivo. No modificar URLs del Faucet ni nginx.
- 6548: `scripts/impl26/verify_impl26_delivery_6548.py` comprueba el SHA256/manifiesto y presencia de scripts clave tras aplicación, reduciendo errores de extracción/reempaquetado observados en 6545. Runner `scripts/check-impl26-functional-6546-6548.sh` dos pasadas y tests negativos. Documentos reforzados para nuevo chat.

## Estado general de hitos

- PX6.1: subcriterios de dual RPC HTTPS y concordancia real **ACEPTADOS**, dos VPS separadas declaradas. Falta constancia de independencia administrativa/custodia de los RPC y aceptación de criterio de finalidad QBFT (política/firmas). No marcar general cerrado por conteo de confirmaciones.
- PX1: bloqueado por ausencia de SQLite histórica genuina *anterior al esquema actual*; no confundir con copia del estado productivo actual. Inspector 6544 y rehearsal 6491 preparados.
- PX5.1: falta custodia segregada (identidades funcionales PASS); PX5.2: historial y wallet conectado PASS, no pago nuevo; PX5.3: custodios/hardware; PX5.4: segunda VPS Faucet pendiente; PX5.5: suites integrales y race diferidas por acuerdo.
- Porcentaje ponderado histórico **82% completado / 18% pendiente**. X.5 NO recalculado sin criterio/denominador auditado. No inventar mejora porcentual ni cierres generales.

## Protocolo inviolable

Iteraciones reales con código + revisión + tests focales + correcciones + auditoría append-only + ZIP diferencial acumulativo y SHA256 + tres archivos PROMPT_MAESTRO, HANDOFF y PROXIMA_TAREA. Priorizar cierre funcional; si infraestructura bloquea un hito, avanzar en independientes. No ejecutar pruebas integrales/race durante desarrollo sin acuerdo. No modificar SQLite productiva, fondos, claims, cuarentenas o binario/entorno TESTNET sin plan explícito y backup. No guardar secretos ni enviar env/SQLite/evidencias privadas en chat. Indicar aplicación DEV vs seguir acumulando. Para nuevo chat usar `SCAVIUM_Faucet_Impl26_COMENZAR_NUEVO_CHAT_Corte6548.md` y adjuntar ZIP completo 6545 + incremental o ZIP completo DEV posterior.
