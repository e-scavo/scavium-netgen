# SCAVIUM Faucet - Implementacion 26 - HANDOFF corte 5906

**ULTIMA BASE APLICADA 5822. Estado tecnico anterior 5892. Ultima GENERADA 5906 NO aplicada.** ZIP acumulativo `scavium-netgen-phaseX.impl26.iter5823-5906.zip`, siguiente **5907**. Diferencial desde los bytes del ZIP aplicado 5822 (no solo 5893-5906). Mantener prefijo completo de la auditoria hasta 5892 sin insertar encabezados al inicio.

## Ciclos tecnicos 5893-5904

- 5893: RED de alias IPv6/mapped en blocklist in-memory, GREEN x2 tras canonicalizar `KeyTypeIP` con `net.ParseIP`; otros tipos intactos.
- 5894-5895: SQLite alias nuevo PASS; RED por fila antigua no canonica; GREEN con fallback historico de lookup indexado, sin migracion ni reescritura. Remociones normales y auditadas limpian aliases bajo transaccion.
- 5896-5898: RED de replay keyed remove aceptando re-bloqueo legacy y add aceptando alias competitivo; ambos corregidos, GREEN x3. Auditado produce exactamente una audit al quitar legacy.
- 5900: servicio persistente real + SQLite bloquea claim por IP equivalente y admite despues de desbloqueo x2 PASS.
- 5902: RED de recibo keyed historico cuyo hash refleja texto IPv6 previo a normalizacion; compatibilidad especifica sin aceptar cambio de estado, GREEN x3.
- 5901/5903: regresiones selectivas abuse/iputil, blocklist/claims SQLite y memoria, con repeticiones PASS. 5904: vet seis paquetes, build Faucet, gofmt PASS. No suite integral.
- 5905-5906: auditoria append-only, docs, logs, manifiesto y paquete acumulativo; no cuentan como ciclos de implementacion funcional.

## Estado y pendiente

Cierre FOCAL del tratamiento IP blocklist en memoria/SQLite y recibos keyed historicos, NO cierre de PX5.2 ni de hitos generales. Falta PX1 snapshots/migracion 069 sobre datos reales; PX5.1 proxy/firewall/XFF/roles reales; PX5.2 Flutter Wallet web/android, captcha/riesgo, proof-IP y E2E, wrappers; PX5.3 Ed25519 custodios independientes; PX5.4 y PX6.1 RPC externo/finality/reorg; PX5.5 integral SQLite/race/E2E prolongados DIFERIDOS localmente al usuario. Vigilar costo fallback de filas IP legacy en blocklist grande. No alterar autoridad token verificado ni go.mod/go.sum.

**Global historico 82%/18% (+0pp), X.5 sin ponderacion, 0 hitos generales nuevos cerrados. NO APLICAR TODAVIA.** Logs gitignore y hashes de 5822 se mantienen documentados sin sobrescritura.
