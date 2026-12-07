# SCAVIUM Faucet — HANDOFF Impl26 PhaseX, corte 6558 (2026-12-07)

**FUENTE EFECTIVA:** el operador confirmó ZIP completo DEV **6555 aplicado** y runner `check-impl26-functional-6552-6555.sh` **66 PASS** (33 por pasada, dos), SHA `verify_impl26_delivery_6555.py` **16/16 PASS**, `historical_audit_prefix=PASS`, `Resultado final: 0`. Archivo base: `scavium-netgen-phaseX.impl26.iter6552-6555.implementado.zip` (7.036 entradas inspeccionadas, ZIP íntegro). Los textos anteriores que indicaban 6555 sin aplicar son históricos. Este incremental **6556–6558 todavía NO está aplicado por operador**. Próxima iteración **6559**, subiteraciones correctivas `.N` si fuese necesario.

## Decisiones de producto vigentes

- **Testnet funcional + wallet Flutter inicial en paralelo**, sin subordinación a alta disponibilidad de Mainnet. La fuente Dart/Flutter aún **no está en este ZIP**, así que NO hay actualizaciones reales de wallet; guía Flutter 6555 permanece vigente. Al recibir proyecto Flutter sin secretos, comenzar trabajo efectivo allí mientras avanza Faucet.
- **PX1:** no pedir SQLite legacy de instalación anterior inexistente; su ausencia no bloquea la primera Testnet. Sigue pendiente aceptación real de integridad/restore de copia consistente actual; Mainnet necesita plan de restauración demostrable.
- **PX5.4:** reinicio/recovery systemd real aceptado, 2 claims `paused` históricos investigados/aceptados; no abrir/reintentar. Segunda VPS **Faucet** exigible para failover distribuido antes de Mainnet, no gate de uso Testnet. DOS VPS **RPC** existentes son diferentes.
- **PX6.1:** dos RPC HTTPS/443 reales, 11 validadores, recibo histórico y canonicidad aceptados. La nueva prueba criptográfica REAL de 6549+6550 aún requiere ejecución supervisada y resultado sobre TESTNET; independencias administrativas/membresía/finality formal permanecen por aceptar.
- PX5.1 roles admin/operator/viewer y negativos Go aceptados; custodia organizativa pendiente. PX5.2 web MetaMask/historial aceptados, wallet Flutter aparte. PX5.3 custodios/hardware; PX5.5 integrales/race diferidas.

## Implementaciones 6556–6558, sin operaciones de producción

- **6556:** `rehearse_px1_first_install_restore_6556.py` copia una SQLite backup ya existente y verificada por 6554 a carpeta temporal 0700; abre **solo copia** RW, verifica integridad, FK, escritura/rollback y conteos/marcadores, borra clon, confirma origen inalterado. Pruebas focales con fixtures. NO accede a SQLite viva ni ejecuta migraciones ni realiza restore de servicio.
- **6557:** `accept_px61_qbftproof_6557.py`, wrapper root-only de captura 6549 con RPC configurados + verificación Go 6550 offline, confirmación obligatoria, ruta privada exclusiva, resultados agregados y rechazo de fallos. **No se ha ejecutado con RPC real durante el desarrollo.** No certifica finality organizativa ni custodia RPC.
- **6558:** runner focal ×2, regresión elegida y verificador SHA incremental; además verifica que archivos originales 6555 siguen intactos y los primeros 2.735.859 bytes de auditoría conservan SHA256 fijo. Manuales de aceptación PX1/PX6.1 + tres documentos de continuidad.

QA DEV: ver `SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6558.log`. No suites integrales/race. No TESTNET, red externa, SQLite real, reclamos, pagos, recompensas ni entorno. El porcentaje sigue en **82% completado/18% pendiente** y X.5 sin denominador ponderado auditado. **0 hitos generales nuevos cerrados**: lo implementado habilita evidencia real, no la sustituye. Se recomienda aplicación única **en DEV** tras verificar ZIP; TESTNET binario 6524 sin redeploy.
