# SCAVIUM Faucet — HANDOFF operativo Implementación 26 PhaseX — Corte 6555 (2026-12-07)

**Fuente efectiva de verdad:** ZIP COMPLETO DEV **6551 APLICADO y validado por el operador**. Runner `check-impl26-functional-6549-6551.sh` PASS en dos pasadas (40 focales), `verify_impl26_delivery_6551.py --check-cut-6551` PASS **14/14**, resultado final 0. No volver al estado de 6551 «aún sin aplicar» que aparece en documentos históricos producidos ANTES de esta confirmación. Esta entrega **6552–6555** es un diferencial acumulativo NUEVO sobre DEV 6551; todavía no está aplicado por el operador. Próxima iteración **6556**.

## Decisión funcional ratificada por el operador para Testnet/Flutter

La wallet Flutter inicial **avanza en paralelo** al cierre del Faucet, sin esperar requisitos de HA Mainnet. La base actual es la **primera instalación real del Faucet**, actualizada incrementalmente: no debe exigirse una SQLite *legada de otra instalación* que no existe. Reclasificar la migración legacy PX1 como **no aplicable para esta primera instalación, condicional a que efectivamente no exista fuente legacy**, SIN declarar aceptada por ello la integridad del backup actual o restore. PX5.4 reinicio/recuperación local Testnet ya aceptado; segunda VPS **Faucet** no bloquea gate funcional Testnet, pero failover distribuido se mantiene como requisito de aceptación **antes de Mainnet**. Los dos RPC existentes son VPS **RPC**, no instancias Faucet.

La política completa, explícita y comprobada por tests se encuentra en `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_TESTNET_MAINNET_Corte6552.json`; no modifica registros históricos append-only ni declara cierres generales automáticos. Global histórico **82% completado / 18% pendiente**; X.5 no recalculado hasta ponderación auditada.

## Iteraciones REALES 6552–6555

- **6552:** política TESTNET/MAINNET legible por máquina, con 7 criterios de hitos + continuidad Flutter; tests negativos para impedir desdibujar HA Mainnet, dar PX1 por cerrado o marcar PX6.1 sin prueba real. **6 tests Python por pasada**.
- **6553:** `scripts/impl26/check_flutter_testnet_public_6553.py` preflight para primera integración Flutter, `--plan` totalmente offline y `--execute --confirm READ_PUBLIC_TESTNET_FLUTTER_6553` solo 5 GET fijos por HTTPS a dominio Faucet Testnet público (health/ready/config/status/tokens). Compara Chain ID 1987374788, modo no dry-run, READY, tokens en formato seguro, sin emitir env, RPC URLs ni cuerpos. TLS validado, redirects/proxy deshabilitados, tope respuesta. **12 tests mock y negativos por pasada**. NO hay aplicación Flutter fuente/compilación en el ZIP: no existe `pubspec.yaml` ni archivos Dart.
- **6554:** `scripts/impl26/verify_px1_first_install_snapshot_6554.py` inspector de respaldo SQLite **ya existente, aislado y privado**: solo `mode=ro&immutable=1`; requiere integrity_check, FK_check, tablas propias y secuencia consistente de migraciones. Rechaza directorio activo, symlinks, permisos abiertos y sidecars. No copia, migra, restaura ni crea ninguna DB. **11 tests Python sintéticos por pasada**. Un PASS no prueba backup ni restore en producción.
- **6555:** runner focalizado 2 pasadas, validador de manifest SHA256 + prefijo histórico de auditoría **append-only** (hash/longitud anclados al corte 6551), documentación Flutter, HANDOFF/PROMPT/PRÓXIMA_TAREA y corte acumulativo. **4 tests negativos por pasada**.

**QA DEV focal nuevo:** 6 + 12 + 11 + 4 = **33 pruebas por pasada ×2 = 66 PASS**, código y bash sintaxis PASS. Regresión focal 6551, una pasada, PASS (Python 7 + Go 10 + Python 3), usando el cache de módulos Go disponible en el entorno de verificación. Ningún acceso de red externo/TESTNET, sqlite real, servicio, pago, claims ni suite integral/race. Manifest y clean-apply se deben verificar al construir ZIP.

## Evidencia operativa YA aceptada / no repetir

- TESTNET ejecuta binario **Faucet 6524**; RPC primario/ secundario HTTPS/443 en dos VPS RPC distintas r01/r02. Servicio aceptado y roles admin/operator/viewer funcionando. No desplegar ni reiniciar por estos scripts.
- PX6.1 dual RPC real PASS, 11 validadores QBFT, head 9029356 y recibo histórico 1 SCAV en bloque 8980223. Falta ejecutar captura 6549 + ECDSA offline 6550 sobre datos reales en ventana autorizada, validar historia/finalidad e independencia administrativa. No repetir pagos, roles ni prueba dual ya aceptada.
- PX5.2 MetaMask/historial WEB aceptados; integración Flutter independiente pendiente. PX5.4 restart systemd PASS; 2 paused históricos investigados y conservados, no reabrir ni reintentar.
- PX5.1 credenciales de roles verificadas, custodia organizativa pendiente; PX5.3 custodios/hardware; PX5.5 integrales/race diferidas.

## Límite de entrega y continuidad

No alterar binario Faucet 6524, servicio TESTNET, `env`, nginx, SQLite productiva, wallets ni pagos. El preflight 6553 es GET-only y requiere aprobación operativa antes de ejecutarlo online; inspector 6554 solo con respaldo seguro **fuera** de directorio activo. Para empezar cambios verdaderos de Flutter se necesitará el repositorio Flutter completo SIN secretos; la guía del corte 6555 prepara contratos y prioridades sin fingir cambios Dart. Aplicar diferencial 6552–6555 **una sola vez en DEV**, luego ejecutar runner y SHA 6555. No aplicar TESTNET ni ejecutar pruebas integrales/race por este corte. Se conserva auditoría histórica append-only, SHA y tres documentos de continuidad.
