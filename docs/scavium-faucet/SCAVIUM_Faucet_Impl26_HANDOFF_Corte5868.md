# SCAVIUM Faucet - Implementacion 26 - HANDOFF corte 5868

**ULTIMA BASE APLICADA POR EL USUARIO: 5822. ULTIMO GENERADO: 5868 (NO aplicado).**
**ZIP acumulativo:** `scavium-netgen-phaseX.impl26.iter5823-5868.zip`, todos los cambios frente al ZIP 5822. **Proxima iteracion: 5869.** Mantener prefijo de auditoria previo, misma nomenclatura, tres documentos de continuidad y manifest.

## Cambios realizados 5857-5868

- **5857 RED:** 6 variantes de cambio legacy en campana disabled (name/token/scope/budget/starts_at/ends_at, sin avanzar `updated_at`) aceptaban replay stale de `request_key` de disable.
- **5858 GREEN:** resultado nuevo de disable incluye snapshot completo de la campana, comparado en el mismo `sql.Tx` antes de recuperar el resultado. Siguen admitidos recibos legacy v1 (`{"status":"disabled"}`) usando su contrato previo version/disabled; no pueden descubrir drift sin version y NO se reescriben.
- **5859 RED:** los receipts keyed create/update exitosos antes de una aprobacion on-chain verificada eran recuperados aun despues de que el token se volviera protegido; dos escenarios aceptados incorrectamente.
- **5860 GREEN:** se comprueba token registration approved/verified en la recuperacion de campaigns enabled, bajo la misma transaccion; una aprobacion pendiente no bloquea la recuperacion.
- **5861-5862:** ECDSA/Ethereum real + SQLite cerrado/reabierto valida rollback del challenge ante recibo stale, recuperacion con la MISMA firma despues de reparar drift y un unico registro de auditoria/recibo. Test de lectura retrocompatible de recibos v1.
- **5863-5867:** regresiones SQLite de disable, CAS, receipt, horarios y token inactivo; HTTP loss-response y mapeo de errores; go vet -tests=false seis paquetes, build Faucet Go 1.23.2 offline, gofmt. Todos los grupos seleccionados PASS; no suites integrales.
- **5868:** docs API, auditoria append-only, logs RED/GREEN/regresion, tres documentos de corte, manifest y comprobaciones de reconstruccion acumulativa; esta fase no es cambio productivo.

## Impacto en arquitectura

No se modifica el modelo transaccional Store/Wallet, fallback, politica proxy/XFF, go.mod/go.sum, migraciones SQLite o revocacion extraordinaria Ed25519. La migracion 069 sigue incorporada desde 5830. El formato de receipts de disable v2 es SOLO interno y la lectura v1 sigue vigente; las rutas, el JSON publico y los codigos HTTP 409/401/503 se conservan. Se modificaron `authority_activation.go`, `owner_campaign_receipt_state_iter5849.go`, se agrego `owner_campaign_disable_receipt_state_iter5858.go` y tres pruebas nuevas, mas documentos.

## Hitos y pendientes reales

- PX1: snapshots historicos y aceptacion sobre datos reales.
- PX5.1: proxy/firewall/XFF/roles de despliegue verificables.
- PX5.2: backend Owner Wallet reforzado focalmente (recibos de disable y autoridad de tokens); falta Flutter web/android, captcha, riesgo/proof-IP, adaptadores externos, E2E y aceptacion real.
- PX5.3: custodio/rotacion de claves Ed25519 y aprobadores reales independientes.
- PX5.4 y PX6.1: RPC EVM externo, finality, reorg y confirmaciones reales.
- PX5.5: SQLite integral concluyente, race general y E2E largos DIFERIDOS POR ACUERDO al usuario.
- Migracion 069: pendiente de ejecutar/validar en base real local.
- Manifiesto historico 5822: 28 entradas ausentes reportadas (27 logs por gitignore; 069 reincorporada), 10 hashes discordantes. No restaurar por conjetura; diferencias gofmt son posibilidad no confirmada sin originales comparables.

**Global historico 82% implementado/18% pendiente (+0 pp), X.5 sin ponderacion anterior consistente, 0 hitos generales nuevos cerrados. NO APLICAR TODAVIA.** Recomendacion: continuar hasta cierre de integracion mayor, sin obligar ahora a validaciones largas del usuario.
