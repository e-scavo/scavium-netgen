# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO Corte6318

**ULTIMA BASE APLICADA CONFIRMADA: 6143. ULTIMO GENERADO: 6144-6318 (NO ASUMIR APLICADO). PROXIMA ITERACION: 6319.** Mantener incremental acumulativo 6144-N desde 6143 hasta confirmacion expresa de aplicacion; tras confirmacion de 6318, iniciar 6319-N. Conservar numeracion, auditoria append-only, tres documentos de corte, DIFF, manifiesto SHA256 y reconstruccion independiente.

### Cambios reales 6307-6318

1. `verifyAbuseMaintenanceSequence6299`: bloquea IDs `<=0` que los cursores de las paginas omitirian; test RED dos variantes, GREEN x2. Sin cambios en migraciones.
2. `InspectDurableAck2749`: verifica almacenamiento fisico TEXT de direccion e importe de requests en el mismo snapshot; test RED dos variantes BLOB, GREEN x2. El fixture de asignacion `amount_wei=1` no es RED (afinidad TEXT de SQLite); fue retirado del conteo.
3. Preview/backfill directos: nueva guarda transaccional `rejectUnreachableAbuseIDs6313` para callers que eluden preflight; RED preview y apply, GREEN x2, no mutacion de evidencias.
4. Cursor invertido `afterID>throughID` rechazado por ambas APIs; RED dos variantes, GREEN x2, rango vacio legitimo permitido.
5. CLI: 4 modos bloqueados ante IDs historicos inalcanzables, sin mutacion x2 PASS. ACK SIGKILL/restart y pruebas de mantenimiento seleccionadas x2 PASS; vet y builds PASS.

Cuatro ciclos reales con ocho RED concluyentes. No ejecutar SQLite integral, `go test ./...`, race general, E2E largos (diferidos por acuerdo); sin pruebas sobre SQLite real, RPC real, Flutter/hardware/infra. Hitos: PX1 upgrade real 069-101; PX5.1 despliegue infra; PX5.2 backfill real en copia/Web/Android/captcha/proof-IP; PX5.3 independencia custodios Ed25519; PX5.4 RPC EVM real; PX5.5 integrales diferidas; PX6.1 reorg/finality real; transversales contencion/linaje/drift. Global historico 82%, pendiente 18%, PX5/X.5 sin denominador ponderado, cero hitos generales cerrados.

**APLICAR** acumulativo 6144-6318 directo sobre 6143 con respaldo SQLite; no ejecutar backfill en produccion ni suites integrales todavia. Guardas son fail-closed ante metadatos alterados, no prueba de autenticidad frente a atacante con control completo de archivo SQLite.
