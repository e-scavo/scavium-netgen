# SCAVIUM Faucet — ESTADO Y PRÓXIMA TAREA — corte 1619

## Corte validado: implementación 26, incremental 1619 aplicado

- **Fuente de verdad del código:** ZIP completo entregado por el usuario `scavium-netgen-phaseX.impl26.iter1472-1619.zip`, SHA-256 `759431f4e8611100bb07f5203238018a4daa8cba02de48e1bf36b85d2abe896b`. Se abrió y comprobó integridad del ZIP sin errores. Contiene la base actualizada con el incremental 1619 **ya aplicado por el usuario**.
- **No volver a aplicar 1619** ni generar otro ZIP etiquetado 1619 para corregir nada sin una razón real. El siguiente cambio de código, si procede, empieza en **1620** y debe ser diferencial respecto del ZIP completo 1619 del usuario, acumulando múltiples hitos antes de entregar. El usuario decidirá cuándo aplicar.
- **`go test -count=1 -timeout=900s ./...`: PASS** reportado en `go_test(1).log` para todos los paquetes; SQLite 259.053 s. **`go test -race -count=1 -timeout=900s ./...`: PASS** reportado en `go_test_race(1).log`; SQLite 612.441 s. Son ejecuciones del usuario, no repetidas por este asistente.
- **`bash scripts/verify-impl26-iter1576-resumable-full-acceptance.sh`: PASS** en log de usuario `Texto pegado(20261121-230747).txt`: 30 paquetes en normal y 30 en race, **3.252 tests/subtests por modalidad**, evidencias JSON, inventario de 46 contratos, 35 testigos offline individuales, verificaciones transversales, 3 escenarios SIGKILL multiproceso ×3, Owner COMMIT (4 casos exit/SIGKILL y child harness ×3). El usuario adjuntó `acceptance.pass`, cuyo contenido dice `PASS complete offline acceptance: /tmp/scavium-impl26-iter1576`. El log termina con el mismo PASS.
- **Sin FAIL en los registros suministrados.** Integridad de ambos ZIP: PASS en este corte. **No se ejecutaron pruebas Go locales en este corte documental**; la validación Go corresponde al entorno del usuario.
- **Limitación importante:** `PASS complete offline acceptance` no es certificación end-to-end real de Wallet/navegador, RPC EVM, fondos, finality/reorg en nodo real ni cierre formal de 46 contratos. Atestador: **35/46 testigos individuales, 11/46 sin testigo, 0/46 certificados integralmente**.
- **Avance funcional histórico orientativo:** 82% implementado / 18% pendiente, **estimación no certificada**. La aceptación offline completa no autoriza cambiar ese porcentaje automáticamente.

## Entorno Go 1.23.2 y dependencias offline del proyecto

**OBLIGATORIO.** `go.mod` declara `go 1.23.2`. El archivo compartido `scavium-go123-dependencies-impl26-v2.zip` fue abierto y su integridad ZIP comprobada en este corte; SHA-256: `2925384283ad823285e852fc77208f7d8fd38e3274f04cce38700b7cf0d4d4c7`. El usuario indica que contiene **166 módulos Go** y metadatos históricos `.mod`. El ZIP tiene estructura `cache/download/...`. No confundir disponibilidad en este chat con disponibilidad futura.

1. **Buscar primero** el ZIP en Fuentes compartidas del proyecto SCAVIUM Faucet; verificar acceso a los bytes, apertura y extracción real, no solo el nombre listado.
2. Si está disponible, extraer en un directorio aislado, validar integridad y preparar un caché/proxy local de Go. Ejemplo orientativo: `GOMODCACHE=/ruta/cache GOPROXY=file:///ruta/cache/download GOSUMDB=off GOTOOLCHAIN=local go mod download` (ajustar la ruta a la estructura real extraída). Luego ejecutar verificaciones con `GOMODCACHE=/ruta/cache GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`; no usar Internet. Comprobar que las dependencias efectivamente resuelven antes de declarar PASS.
3. Si no se puede acceder a los bytes, solicitar al usuario adjuntar el ZIP **antes** de pruebas que requieran dependencias ausentes; no reconstruir ni pedir los 166 módulos cuando el compartido funcione.
4. Mantener **Go 1.23.2**, no actualizar innecesariamente `go.mod`, `go.sum`, dependencias ni toolchain. La versión de Go del servidor del usuario puede diferir; el contrato de este repositorio es `go 1.23.2`.
5. Mantener dependencias fuera de todos los ZIP incrementales de implementación.
6. Documentar siempre evidencia real con **PASS, FAIL, NO EJECUTADO o INTERRUMPIDO**, indicando origen usuario/local. No inferir éxito de la sola existencia de archivos.

## Indicadores (sin equiparar métricas)

| Indicador | Valor | Interpretación |
|---|---:|---|
| Avance funcional histórico | 82% | Estimación no certificada |
| Pendiente funcional histórico | 18% | Estimación no certificada |
| Contratos PhaseX en inventario | 46 | Inventario estructural |
| Testigos offline individuales PASS | 35 | Evidencia parcial por contrato |
| Contratos sin testigo individual | 11 | Faltan evidencias específicas |
| Contratos certificados integralmente | 0 | No equivalen a tests offline |
| Aceptación offline coordinada | PASS | 30 paquetes normal/race, multiproceso y Owner COMMIT |
| Pruebas EVM reales y Wallet/navegador | NO EJECUTADO | Requieren plan/entorno/permiso |

## Próxima tarea recomendada — iteración 1620 en adelante

1. Reabrir ZIP completo 1619 y comparar contra auditoría estática, matriz 46 contratos y roadmap X.1–X.7; localizar **11 contratos sin testigo** y, más importante, defectos funcionales concretos aún abiertos. No perseguir solo el contador de testigos.
2. Auditar rutas administrativas, registro y revisión de tokens, autenticación/ownership, consistencia SQLite/in-memory, rollback/auditoría, precedencia config y casos adversariales. Tras 1613–1619, proteger HTTP `404/405/503`, `Allow`, rutas con barras e IDs vacíos; no reintroducir regresiones.
3. Profundizar reconciliación, leases/fencing, reinicios y cancelación, finality/reorg, autoridad on-chain y pruebas multiproceso. Hacer cambios de producción **solo cuando haya un fallo reproducible**. Mantener la aceptación offline 1576 PASS como línea de base; repetir al final de una tanda amplia.
4. Preparar plan de pruebas EVM reales, Wallet/navegador, testnet, reorg/finality y validación operativa **sin ejecutarlas sobre fondos ni servicios reales sin permiso**. Las pruebas reales estaban diferidas hasta finalizar implementación; no reinterpretar como autorización.
5. Tras varias pasadas 1620+, entregar ZIP diferencial acumulativo con documentación, comandos, PASS/FAIL/pendientes, riesgos y porcentaje fundamentado. Si no se alcanzó un conjunto útil, seguir iterando y no pedir aplicación prematura.

## Regla de corte

No reetiquetar el 1619 como una nueva implementación; no reaplicar. No confundir la finalización de aceptación offline con cierre productivo. Mantener el ZIP completo del usuario como referencia de comparación de bytes para futuros diferenciales.
