# SCAVIUM Faucet - HANDOFF Corte6488.10

**Estado confirmado por usuario:** desarrollo ZIP 6488.9 aplicado; VPS testing migrada a 6488.9, inicio disponible a los 39s, smoke completo PASS; `staging-acceptance` publico read-only PASS dos veces; endpoints admin runtime/wallet sin autenticacion HTTP 401/401. Servicio active, HOME firmado corregido. No volver a migrar la VPS por este correctivo.

**Corte actual generado:** 6488.10, solamente CLI de mantenimiento. Defecto: condicion en `main()` comparaba os.Args[0] (ejecutable) con `--generate-test-wallet`, por lo tanto la opcion nunca se reconocia. Se usa `walletGenerationRequest(os.Args[1:])` y se prueban aceptacion y rechazo de argumentos. Se ejecuto el binario real para generar wallet de test en archivo 0600 y rechazar sobrescritura. Go test focal -count=2 PASS, vet PASS, build PASS. Sin claves incluidas.

**Accion:** aplicar delta 6488.10 solo al arbol de desarrollo 6488.9, reconstruir `bin/staging-acceptance`; no requiere modificar binario Faucet de VPS. Elegir y configurar proveedor CAPTCHA valido antes de reclamo real; probar navegador/wallet y registrar recibos del worker y watcher. No enviar claves ni credenciales.

PX1 SQLite legado/rollback real, PX5.1 firewall/XFF/roles completos, PX5.2 CAPTCHA/browser/Flutter y claim, PX5.3 custodios/hardware, PX5.4 EVM/recovery real, PX6.1 finality/reorg real, PX5.5 integrales diferidas y transversal contencion sostenida permanecen pendientes. Global 82%/18% historico sin recalculo; 0 hitos generales 100%.

Auditoria append-only y politica de cierre funcional vigentes. Proxima iteracion de codigo normal 6489 tras aceptacion real, o 6488.11 si aparece fallo bloqueante de testing.
