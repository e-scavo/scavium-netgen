# SCAVIUM Faucet — Implementación 26 — PRÓXIMA TAREA Corte6451

**Base aplicada 6428 confirmada. Último acumulativo generado `6429–6451`, NO aplicado. Iniciar código 6452 y entregar `6429–N` desde 6428.** Política permanente `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`: terminar hitos funcionales generales primero; hardening marginal después, con seguridad de pagos/proxy/journal/fences intacta.

## Prioridades autónomas concretas

1. **PX5.4 y PX6.1:** integrar un ensayo localizado worker/reconciliador ante journal detached (sin marcador) usando recepción canónica con reversión/reorg simulado, sin alterar rutas de pago ni permitir rebroadcast ambiguo. Inspección solo lectura ya implementada; separar claramente *diagnóstico de operador* de *reconciliación autorizada*. Validación EVM real continúa externa.
2. **PX5.2/PX5.1:** preparar aceptación controlada en navegador y despliegue real usando contratos Go HTTPS-proxy y nginx real local del 6451; verificar CAPTCHA/IP/claim/wallet con credenciales reales de prueba cuando exista infraestructura, pero seguir con trabajo independiente si no está. Flutter Web/Android no está incluido.
3. **PX5.3:** buscar sólo el contrato faltante de aceptación de promoción/expiración pública de claves; las dos firmas ya se verifican localmente y la promoción, revocación y custodia privadas siguen externas/autorizadas.
4. **PX1:** completar prueba 069–101/rollback/restore con copia legada representativa del usuario cuando esté disponible; no reescribir SQL. Mientras tanto continuar en los demás pendientes.
5. **PX5.5/transversal:** diferir SQLite integral general, `go test ./...`, race general, E2E largos y contención prolongada. Atender sólo bloqueantes reales de cierre.

## Aceptación pendiente (sin estimar porcentajes individuales)

PX1: copia SQLite real migrada/restaurada consistente. PX5.1: firewall+TLS+roles+nginx/host/XFF reales. PX5.2: navegador/wallet+CSP+CAPTCHA/proof-IP, Flutter Web/Android E2E. PX5.3: dos custodios independientes y promoción/rechazo clave vieja en producción controlada. PX5.4: recuperación worker/RPC real sin dobles pagos, journal/fences correctos y autorizaciones humanas; PX5.5: integrales acordadas. PX6.1: reorg/finality EVM real. Transversal: pruebas contención y linaje sostenidas.

**Global histórico 82% / pendiente 18% (+0pp al corte 6451), X.5 no ponderado, cero hitos generales 100% cerrados.** No inventar mejoras porcentuales a partir de pruebas sintéticas. Archivar cada ejecución focal real. Mantener ZIP acumulativo, audit append-only, 3 docs, política, manifest SHA256, DIFF, CRC y reconstrucción byte a byte; indicar APLICAR o NO APLICAR al finalizar.
