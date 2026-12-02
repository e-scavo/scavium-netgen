# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 5630

**Ultima base efectivamente aplicada por el usuario: 5580. Ultima iteracion generada: 5630. Proxima iteracion: 5631.** ZIP acumulativo `scavium-netgen-phaseX.impl26.iter5581-5630.zip` respecto a 5580, incluyendo 5581-5591, 5592-5605 y 5606-5620 NO aplicados. **NO APLICAR TODAVIA**; hito general PX5.2 abierto pese al cierre transaccional backend. Mantener numeracion y prefijo historico de auditoria.

**Proxima iteracion 5631:** evaluar pendientes independientes de claims/reconciliacion y contratos Wallet/backend: verificar paralelismo entre presupuesto, cooldown, proof y rate-limit en el writer SQLite sin reintroducir dependencias de mocks ni utilitarios marginales. Corregir fallas reales en ciclos con pruebas focales. No detener por RPC externo/Flutter y NO ejecutar suites integrales locales.

## Hitos y avance global

- PX1: snapshots historicos reales y aceptacion original pendientes.
- PX5.1: falta despliegue/proxy/firewall/XFF/roles verificados externamente.
- PX5.2: backend SQLite cooldown atomico cerrado como bloque focal; pendiente integracion Flutter Wallet y aceptacion completa con captcha/risk/campanas/proof/IP.
- PX5.3: custodia, rotacion Ed25519 y aprobacion independiente bajo controles reales pendientes.
- PX5.4/PX6.1: nodo RPC EVM externo y E2E finality/reorg pendientes.
- PX5.5: SQLite integral concluyente, race general y ~46 E2E historicos del usuario diferidos.

**Porcentaje global historico 82% implementado /18% pendiente; cambio +0 pp formales.** X.5 y porcentajes por hito/funcional separado no poseen ponderacion verificable: no inventar cifras. Ningun hito general nuevo cerrado.

**Politica de pruebas y seguridad:** Go1.23.2 Linux amd64 offline (`GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`, `GOMODCACHE=/mnt/data/impl26-5581-work/deps` como ejemplo). Ejecutar pruebas puntuales; SQLite integral, race general y E2E prolongados corren localmente por acuerdo. No declarar validado el entorno EVM externo ni Flutter. No habilitar revocacion ordinaria de tokens verificados, ni relajar custodia Ed25519 o proxy/XFF. Auditoria `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` append-only (nunca insertar encabezados arriba).

**Incidente heredado 5580:** el ZIP pasa CRC pero siete tests no coincidieron con los SHA del manifiesto historico y el log 5580 se recupero desde un adjunto. No se cambiaron tests especulativamente. Manifiestos anteriores son registros de sus cortes y no deben compararse con ficheros productivos evolucionados. Verificar cada nuevo ZIP con el manifiesto Corte5630, CRC y SHA256 final; el diferencial 5581-N se compara siempre contra la base aplicada 5580.

**Packaging:** generar ZIP `scavium-netgen-phaseX.impl26.iter5581-N.zip` con todos los cambios frente a 5580; comparar contra ultimo incremental generado 5630, confirmar tres documentos nuevos de continuidad, auditoria byte-prefix, SHA256 de cada archivo, CRC ZIP, manifest y SHA256 ZIP externo.
