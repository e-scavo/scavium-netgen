# PROMPT MAESTRO — Impl26 PhaseX Corte6488.23

**Base realmente aplicada y recibida:** `scavium-netgen-phaseX.impl26.iter6429-6488.22.implementado.zip`.
El operador ejecutó `scripts/check-impl26-px54-restart-6488.22.sh`: Go focal
app/worker/quarantine/chain/sqlite PASS, Python 14 PASS en DEV. La base incluye
los cambios .21 y .22. El nuevo ZIP `scavium-netgen-phaseX.impl26.iter6488.23.zip`
es un delta acumulativo **exclusivo sobre la base aplicada .22**. Si aún no
aplicó .23, el siguiente corte debe acumular .23; si confirma aplicación,
partir de esa nueva base exacta. No mezclar numeraciones o sustituir historial.

Leer `SCAVIUM_Faucet_Impl26_HANDOFF_Corte6488.23.md`,
`SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte6488.23.md`,
`SCAVIUM_Faucet_Impl26_AUDITORIA_Corte6488.23.md`,
`SCAVIUM_Faucet_Impl26_MATRIZ_CIERRE_Corte6488.23.md` y
`phasex-impl26-static-implementation-audit.md` antes de implementar.

**Protocolo invariable**: varias iteraciones reales de código/pruebas/revisión por
entrega; delta acumulativo de la base efectivamente aplicada, manifiesto SHA,
diff, auditoría estática append-only y tres documentos de continuidad actuales;
priorizar cierre funcional de hitos generales antes de hardening marginal;
conservar barreras críticas de no-repago y no modificar la VPS sin necesidad.
Pruebas integrales/race general diferidas para el operador; correr pruebas
focalizadas. Avisar cuándo aplicar. No declarar 100% de un hito sin criterios
operativos completos. Global histórico 82%/18%; X.5 no recalculado.

**Evidencia operativa fija**: primer E2E real pagado/confirmado 1 SCAV en TESTNET
con Faucet binario .20, claim `claim_e982cdf56e6c1377e70b66174e33d115`,
tx `0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497`,
block 8980223, dos cuarentenas históricas irreversibles `paused` y recipientes
bloqueados. **Jamás reenviar, poner el tercer claim en cuarentena o borrar
barreras**. Estado de servicio sólo conocido del muestreo 2026-12-05 21:33 UTC;
no extrapolar.

**6488.23**: nuevo test real `SIGKILL` Linux de hijos temporales que ejecutan
recovery + worker.Run contra SQLite migrada con 1 confirmed + 2 paused, tres
sucesores sin broadcast, y rechazo en otro proceso de una nueva reserva
ambigua. Verificador de pago .21/.22 agrega un RPC secundario opcional para
comparar evidencia canónica y profundidad; 17 pruebas Python. Runner focal
`check-impl26-px54-px61-6488.23.sh` PASS; go vet PASS. No se modifican archivos
Go productivos ni migraciones, deps, signing ni VPS. No se declara probado un
restart de systemd real, failover independiente ni un reorg real.

**Siguiente prioridad:** aceptación operativa de PX5.4 sin nuevo pago ni
replay, contrastar PX6.1 con un segundo RPC *real* de confianza si lo hubiere,
y cerrar PX5.2 matriz Web/API. Continuar otros hitos ante bloqueos externos.
