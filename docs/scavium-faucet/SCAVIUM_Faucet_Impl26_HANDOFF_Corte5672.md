# SCAVIUM Faucet - Impl26 - HANDOFF corte 5672

**Ultima base efectivamente aplicada: 5580.** **Ultima iteracion generada: 5672; ZIP acumulativo PENDIENTE 5581-5672.** Base anterior incremental generado 5581-5645, corte intermedio completo 5581-5656 NO APLICADOS. Proxima iteracion **5673**. **NO APLICAR TODAVIA.** Go 1.23.2 offline. Conservar numeracion, formato de entrega y TODOS los cambios desde 5581. SQLite integral, race general y E2E prolongados diferidos por acuerdo.

## Cronologia demostrable de ciclos internos

- 5646: dos RED reales de elegibilidad con reloj cruzando medianoche, muestras inconsistentes por respuesta.
- 5647: GREEN de respuestas con timestamp unico tanto memoria como persistente.
- 5648: regresion legacy SQLite con timestamp futuro artificial; reparado reloj del test manteniendo validacion de writer.
- 5649: ambas rutas HTTP Wallet prueban presupuesto y token a misma fecha UTC.
- 5650: ajuste por regresion: preflight cooldown sin decision temporal no consume reloj.
- 5651: cooldown residual y cuotas por token/global con mismo instante.
- 5652: barrido focal 114 + 68 PASS.
- 5653: vet/producto y build PASS.
- 5654-5656: contrato API, tres docs, manifiesto y ZIP intermedio verificado.
- 5657: cuatro RED reales de falta de rate limiting para claims aceptados de memoria.
- 5658-5660: escenarios IP+fingerprint token-scoped, concurrencia 12 solicitudes y no quemar cuota con proof invalido.
- 5661: GREEN x3 tras helper de ventanas moviles atomicas por mutex; cuotas comprometidas solo junto al claim, no en preflight.
- 5662: integracion con regresiones historicas Faucet PASS.
- 5663: prueba HTTP real 429 + `retry_after_seconds`, replay idempotente y vencimiento; fallo inicial por struct JSON ERRONEO EN TEST, corregido con JSON real top-level; GREEN x3.
- 5664: prueba reloj retrocedido, fallo cerrado en ventana y recuperacion a 24h, PASS x3.
- 5665-5668: barrido focal 113 principales, 78 subpruebas, cero errores y cinco paquetes PASS.
- 5669: go vet productivo 8 paquetes PASS; go build Faucet PASS.
- 5670-5672: auditoria, docs, manifest, ZIP y pruebas de integridad; sin nuevo codigo productivo.

**Archivos productivos modificados:** `internal/faucet/service.go`, `persistent_service.go`; **nuevo codigo productivo** `internal/faucet/memory_ratelimit_iter5661.go`. Nuevos tests `faucet/eligibility_clock_snapshot_iter5646_test.go`, `faucet/claim_memory_rate_limit_iter5657_test.go`, `httpapi/wallet_snapshot_clock_iter5649_test.go`, `httpapi/claim_memory_rate_limit_iter5663_test.go`; corregido test de timestamp artificial en `faucet/persistent_service_test.go`. Los cambios de documentacion se agregan en `docs/scavium-faucet/api.md` y auditoria historica, sin eliminar los cortes previos.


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

## Proximos pasos

Buscar cierres funcionales en reconciliacion/claims y verificaciones SQLite transaccionales focales, contratos Wallet/backend, y escenarios de idempotencia/finality que no requieran nodos externos. Respetar bloqueo temporal de pruebas integrales. Para continuar, revisar el ZIP 5581-5672, esta HANDOFF, PROXIMA_TAREA, PROMPT_MAESTRO y auditoria estatica.
