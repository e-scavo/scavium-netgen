# SCAVIUM Faucet — Implementación 26 — HANDOFF Corte6488

**Base aplicada confirmada: 6428.** Corte previo generado: 6429–6478 (NO aplicado). Corte actual generado: **6429–6488** (pendiente de confirmación). Próximo código **6489**, diferencial siguiente `6429–N` hasta nueva base expresamente aplicada. Política permanente de cierre: `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md` y PROMPT MAESTRO Corte6488.

## Iteraciones internas reales

| Iteración | Implementación o verificación | Evidencia |
|---|---|---|
| 6479 | CLI de aceptación en testing: GET públicos, cadena/host, TLS, salida sin secretos | Go HTTPAPI/SQLite PASS |
| 6480 | Modo firmado opt-in: challenge personal_sign, claim/idempotencia/lookup, dirección derivada | Go SQLite firmado x2 PASS |
| 6481 | Gating explícito de fondos, clave 0600, symlink/host/HTTP remoto y dry-run; sin tx EVM | Go guards PASS |
| 6482 | Proveedor CAPTCHA HTTP simulado: rechazo sin escritura y reclamo válido único | Go CAPTCHA/SQLite PASS |
| 6483 | Validación exacta del mensaje de challenge antes de firmar, nonce/TTL | Go focal PASS |
| 6484 | TLS de CA confiable obligatorio, ID persistente visible ante fallo posterior | Go focal PASS |
| 6485 | Generador local de wallet de test: dirección pública, no overwrite, clave solo disco 0600 | Go focal PASS |
| 6486 | Regresiones focalizadas HTTPAPI/PX1/PX5.4, Go x2, go vet y compilación | VALIDACIONES_Corte6488.log PASS |
| 6487 | Runbook con comandos separados read-only y modo firmado opt-in | phasex-impl26-staging-acceptance-6488.md |
| 6488 | Auditoría append-only, tres documentos, DIFF/manifest/CRC y reconstrucción independiente | INTEGRIDAD_Corte6488.log |

**Pruebas NO realizadas:** despliegue real, red externa, real navegador/CAPTCHA/wallet, EVM, SQL legado representativo, custodios. Diferidas por acuerdo: go test ./..., SQLite integral, race general y E2E prolongados.

## Hitos y faltantes de cierre

| Hito | Capacidad local actual | Código/integración pendiente | Prueba real/bloqueo |
|---|---|---|---|
| PX1 | Ensayo SQLite 068→101, restore e inventario read-only | Ajustes solo si aparecen incompatibilidades en legado | Copia SQLite 068 consistente + restore verificado |
| PX5.1 | nginx/TLS local, preflight RPC/proxy, staging read-only | Adaptar topología al entorno real si difiere | HTTPS/firewall/roles/XFF/listeners externos |
| PX5.2 | Web wallet/CAPTCHA/proof-IP, alta red, CLI test firmado | Flutter Web/Android no está en este repositorio | Browser/wallet/CAPTCHA/RPC público reales, claim y recibo |
| PX5.3 | Rotación Ed25519 doble firma/preflight | Promoción bajo custodia real | Independencia custodios/hardware y rechazo clave vieja |
| PX5.4 | Inspector read-only y worker fenced local | Procedimiento con autorización operativa real | EVM/worker y recibos reales sin duplicación |
| PX5.5 | Focales PASS | Integrales y aceptación generales diferidas | Usuario ejecuta suites largas al acordar |
| PX6.1 | Reorg/finality sintético | Validación de consenso real | EVM real, fork/finality |
| Transversal | ACK/journal/SQLite local | Contención multiproceso y hardening residual | Carga y multiproceso reales |

**No hay hitos generales cerrados al 100%. Avance histórico 82% / pendiente 18% (+0pp sin recálculo auditado).** PX5/X.5 no ponderado.

**Recomendación: APLICAR ESTE ACUMULATIVO SOLO EN TESTING**, no producción. Confirmar expresamente la aplicación para fijar una nueva base. No pasar claves privadas por chat ni empaquetarlas; generar test wallet local con CLI o referenciar archivo 0600 de cuenta descartable. El modo firmado realmente puede crear un reclamo y, si dry-run=false, puede provocar transferencias de SCAV de prueba. Registrar solo evidencia sin secretos. Con testing preparado, retomar cierre funcional y evitar hardening marginal.
