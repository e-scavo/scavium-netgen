# HANDOFF — SCAVIUM Faucet Implementación 26 / PhaseX — Corte 6528

**Fecha**: 2026-12-06. **DEV aplicado**: 6524; **TESTNET aplicado**: 6524; nuevo diferencial **6525–6528 probado LOCAL, NO APLICADO**. Próxima numeración principal 6529. BASE para aplicar: ZIP completo 6524 aplicado por usuario + diferencial 6525–6528 una sola vez.

## Evidencia operativa reciente (usuario)

- DEV 6524: runner 6519–6520 PASS x2, runner 6521–6524 PASS x2, `make clean && make build` PASS 16 ejecutables, exit 0.
- TESTNET Phase30 6524: release `20261206T192704Z-phase30`, binario SHA256 `ec07364bb6194ebd45e8c6947bbbf1aa15a4e8a2fc529b1997e7f5ed7d03ef80`, faucet.js SHA `af1073bc4ed6bcacafc2a57f85fb8b0d4165d1c48a8132a1f594b44ecc03b24b`, backup `/var/backups/scavium-faucet/scavium-faucet-backup-20261206T192704Z-phase30-pre.tar.gz` verificado. Migración exit 0, health/ready/status/tokens/admin-smoke PASS, admin anónimo 401, historical claim public PASS, PID 627389 en los registros de inicio. No hay observación autónoma posterior del VPS.
- Browser real TESTNET: reclamo `claim_e982cdf56e6c1377e70b66174e33d115` confirmado, 1 SCAV nativo, TX `0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497`, dirección `0xC59cb44013B6671fe4d11A4257053d944Caa5aBB`, historial y «Check this claim» PASS sin nueva transferencia. CAPTCHA muestra éxito visual. MetaMask no conecta porque falta añadir red SCAVIUM Testnet en la extensión (operador lo confirmó); no calificar como bug de código. Un criterio concreto de PX5.2 ya fue aceptado, no todo el hito.
- Roles: `accept-impl26-px51-roles-readonly-6520.py` en VPS `status=PARTIAL`: admin AUTHENTICATED, operator NOT_CONFIGURED, viewer NOT_CONFIGURED, autorización POST en vivo NOT_TESTED. Accesos GET `/admin/whoami` 401/401/200 coherentes. Operador aprobó habilitar tres roles para equipo.

## Cambios locales 6525–6528

- **6525**: `scripts/prepare-impl26-px51-team-roles-6525.py` (plan + preparación de candidato root-only y secretos operator/viewer independientes, mantiene admin, sin reinicio).
- **6526**: activación explícita `--activate` con comprobación anti-drift, backup y reversión del env + intento de restart ante fallo; autenticación GET real por loopback de 3 roles; pruebas Python de fallos/reversión. Ninguna acción administrativa POST ni operación sobre DB por este script.
- **6527**: extiende `accept-impl26-px61-qbft-6500.py` con etiquetas opcionales de operadores, estado de independencia declarado no verificado, campo `finality_evidence` sin prueba y evidencia JSON modo 0600 local; sin URL en reporte; tests sintéticos negativos.
- **6528**: runner focal `scripts/check-impl26-functional-6525-6528.sh` y documentación de aceptación y continuidad. Runner local x2 PASS: en cada pasada Python roles 16, Python QBFT 12, Go httpapi/admin PASS. Sin VPS, RPC reales, SQLite ni transferencias.

## Qué falta realmente

1. PX5.1: desplegar script 6525 bajo control operador; inspección `--plan`, preparación `--prepare` root-only, repartir roles en vault, `--activate` dentro de ventana coordinada con reinicio/backup, GET `whoami` tres roles y matriz; no configurar tokens sólo para «maquillar» PASS. Ver `ACEPTACION_ROLES_Corte6528.md`.
2. PX6.1: dos RPC con **operadores realmente independientes**, recibo y validadores coherentes en observación real; documentar procedimiento verificable de finality QBFT. Script actual NO prueba independencia ni finalidad. Ver `ACEPTACION_QBFT_Corte6528.md`.
3. PX5.2: configurar red SCAVIUM Testnet en MetaMask, comprobar wallet sin `Send Funds`, auditar los criterios restantes de matriz. Consulta histórica web ya PASS.
4. PX1: copia legada SQLite real consistente offline para rehearsal/restore; PX5.3 dos custodios/hardware; PX5.4 failover supervisado; PX5.5 suite integral/race diferidas.

**Porcentaje global histórico**: 82%, pendiente 18%. **PX X.5**: no recalculable sin ponderación auditada. **Hitos generales nuevos cerrados en 6525–6528**: 0. Se conservó criterio funcional web ya aceptado sin inflar global.

**Recomendación de aplicación**: se puede **seguir acumulando** código desde 6529, porque el bloque nuevo no modifica binario Go. Para cerrar PX5.1, es oportuno aplicar el ZIP en DEV y trasladar sólo el script operativo 6525 al VPS, no redeplegar binario 6524 ni nginx; ejecutar `--plan` primero. Nunca activar sin autorización específica, distribución segura de credenciales, backup y ventana de mantenimiento.
