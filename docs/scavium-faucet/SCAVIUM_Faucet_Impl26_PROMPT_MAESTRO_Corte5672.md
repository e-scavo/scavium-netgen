# SCAVIUM Faucet - Impl26 - PROMPT MAESTRO corte 5672

**Ultima base efectivamente aplicada: 5580.** **Ultima iteracion generada: 5672; ZIP acumulativo PENDIENTE 5581-5672.** Base anterior incremental generado 5581-5645, corte intermedio completo 5581-5656 NO APLICADOS. Proxima iteracion **5673**. **NO APLICAR TODAVIA.** Go 1.23.2 offline. Conservar numeracion, formato de entrega y TODOS los cambios desde 5581. SQLite integral, race general y E2E prolongados diferidos por acuerdo.

## Avances internos 5646-5672

1. **5646-5656:** `AddressStatus` en memoria y SQLite toma UN solo instante UTC por respuesta Wallet para presupuesto agregado, presupuestos token y cooldown. RED con cruce de medianoche detectado en ambos adaptadores; GREEN x3; dos rutas HTTP PASS; regresion de reloj artificial en test SQLite corregida SIN alterar escritor ni sus validaciones. Un preflight sin cooldown habilitado no toma reloj innecesariamente. Primer barrido focal: 114 principales + 68 subpruebas PASS, go vet 8 paquetes y build PASS. Corte 5656 intermedio conservado.
2. **5657-5664:** `InMemoryReadService.CreateClaim` aplica bajo mutex ventanas moviles token-scoped a claims aceptados por direccion 24h, IP 1h y huella 1h usando la cuota de IP. Cuota se reserva SOLO al commit de claim/proof; replay idempotente no paga otra vez; rechazo no quema Wallet proof ni clave. Se probo atomia con 12 solicitudes concurrentes y exactamente 2 aceptadas/10 limitadas. Rollover de ventana y clock rollback cubiertos; `POST /api/v1/claim` HTTP 429 `rate_limited` con metadata de retry validado. Este rate limiter es en memoria/no durable y cuenta aceptaciones, a diferencia del rate limiter de intentos del SQLite.
3. **5665-5669:** barrido focal final 113 principales + 78 subpruebas PASS, 5 paquetes; go vet -tests=false 8 productivos PASS; go build Faucet PASS. Primera version de test HTTP fallaba por modelo JSON equivocado en la prueba; se corrigio solo test, HTTP publico sin cambios.
4. **5670-5672:** contrato API, auditoria append-only, tres documentos de continuidad, log validaciones, manifiesto SHA256, ZIP y prueba de reconstruccion acumulativa vs 5580. Documentacion/empaquetado no se consideran implementacion funcional adicional.


## Hitos, porcentajes y bloqueos

- **PX1:** snapshots historicos reales y aceptacion externa pendientes.
- **PX5.1:** operacion real proxy/firewall/XFF/roles pendientes; pruebas nginx locales no sustituyen topologia desplegada.
- **PX5.2:** backend Wallet/cooldown/cuotas reforzado. Pendiente integracion Flutter Wallet completa, captcha, riesgo, proof/IP, campanas y aceptacion E2E.
- **PX5.3:** aprobacion independiente, custodia, rotacion y operacion real de firmantes Ed25519 pendientes.
- **PX5.4 y PX6.1:** RPC EVM externo, finality, reorg y aceptacion con nodo real pendientes.
- **PX5.5:** SQLite integral concluyente, race general y E2E prolongados/legados corren localmente por el usuario, aun diferidos.
- Global historico **82% implementado / 18% pendiente**; variacion formal +0pp vs 5645/5656. X.5 no ponderado, porcentajes individuales y porcentaje funcional separado sin ponderacion historica reproducible. No inventar incrementos. **Cero hitos generales nuevos cerrados**, dos bloques internos cerrados.
- Riesgos heredados: 7 pruebas del ZIP 5580 con hashes discordantes del manifiesto del corte 5580 y un log externo recuperado; NO sustituir esos archivos sin versiones verificables. Manifiestos historicos documentan sus cortes, no hashes del estado final evolucionado. La auditoria es append-only: verificar prefijo de 5645 y 5656 identico byte por byte.
- No alterar fallback de seguridad ni permitir revocacion ordinaria de activos verificados. No alterar go.mod/go.sum sin causa.

## Reglas de continuidad

No aplicar el ZIP todavia. Para el proximo ZIP generar `scavium-netgen-phaseX.impl26.iter5581-N.zip` respecto a **5580**, no solo cambios posteriores a 5672. Preservar historicos de cortes 5591,5605,5620,5630,5645,5656,5672. Pruebas puntuales y analisis Go offline, SIN suites SQLite integral/race general/E2E prolongadas. Priorizar contratos Wallet/backend y claims/reconciliacion de cierre amplio; ante bloqueos externos continuar tareas independientes. Actualizar auditoria APPEND-ONLY y los tres documentos con sufijo del corte siguiente.
