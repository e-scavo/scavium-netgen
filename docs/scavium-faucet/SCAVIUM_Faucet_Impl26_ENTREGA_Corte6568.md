# SCAVIUM Faucet — Implementación 26 / PhaseX — Entrega 6568

## Resultado y base

Corrección conjunta del ACK ERC-20, liquidación financiera de todos los caminos terminales pertinentes, metadatos de recuperación, lectura de pruebas y recuperación del resultado HTTP. Incluye una utilidad oficial para conciliar el reclamo histórico confirmado sin retransmisión, mediante plan revisable, digest, transacción atómica y auditoría append-only.

Única base de código: ZIP completo 6567 del proyecto, SHA256 `5714a0af050199b13b78749a5060c5e449fe74c83e803a069144ce0730e76604`. El incremental se llama `scavium-netgen-phaseX.impl26.iter6568.incremental.zip`, mantiene el prefijo `scavium-netgen/` y contiene sólo archivos nuevos/intervenidos y sus preimágenes. No cambia dependencias ni entrega un repositorio completo.

## Archivos leídos y análisis

Se revisaron las reglas y comandos de `.agent`, handoff/X.5/contratos 6565–6567, auditoría estática vigente, manifiestos y verificadores. El recorrido técnico incluyó:

- `internal/httpapi/handler.go`, diagnósticos, CORS y tests de admisión 6567.
- `internal/faucet/persistent_service.go`, contrato `ClaimResponse`, idempotencia, consumo atómico de proof y lectura pública.
- `internal/worker/worker.go`, supervisión `internal/app/app.go` y `main.go`.
- `internal/chain/sender.go`, `watcher.go`, inspección de journals y canonicalidad publicada.
- `internal/store/sqlite/store.go`, `signed_attempts_iter77.go`, lectura ACK 2749/6262/6264 y lectura pública 6488.24.
- Reserva y financiación `campaign_funding_6562.go`, resolución firmada 83/84, resolución fenced 312/313 y auditoría de pruebas 317.
- Esquemas/migraciones pertinentes, herramientas de mantenimiento, `Makefile` y pruebas existentes que cubren estas fronteras.

El reproducer del ACK ejecutado sobre base 6567 intacta falló por comparación económica ERC-20 contra el sobre EVM. La implementación actual pasa ese mismo caso y sus negativos. La recuperación omitía columnas del token y liquidación de gas; el lector de prueba también comparaba contrato/cero. El HTTP posterior al commit requería tratar una intención persistida como recuperable, sin modificar la seguridad de Enqueue.

La excepción interna exacta del Enqueue histórico no se inventa. Las nuevas trazas acotadas permiten distinguir clase SQLite/contexto/estado en futuras observaciones; el fallo de ACK y la carrera posterior al commit sí son reproducibles localmente. La ruta de salida del proceso está comprobada en código y conserva su parada de seguridad.

## Ciclos y pruebas efectivamente realizadas antes del sellado

1. Verificador de la base 6567 PASS; reproducción aislada del ACK ERC-20 con FAIL esperado.
2. Corrección y pruebas de ACK, confirmación/fallo observados e históricos, recuperación directa, fenced, batch y reapertura SQLite.
3. Revisión cruzada: corrección adicional del lector de prueba; fortalecimiento de la reparación contra cambio final de receipt, alias físicos SQLite y replay con profundidad diferente. Se conserva en log un fallo de fixture por una clave de idempotencia correctamente protegida; se corrigió el fixture, no el control del producto.
4. Prueba integrada de worker real, ACK real, reapertura física, otro worker sin nuevo envío y watcher real. Una invocación del sender sintético, cero envíos RPC y saldos exactos.
5. Selección central completa: **125 funciones de prueba y 246 subcasos PASS**, nueve paquetes. Los subcasos se cuentan aparte, no como funciones adicionales.
6. `-race` focal de aplicación concurrente del mismo digest: PASS.
7. Guardia tipada de canonicalidad: **290 fuentes productivas, 48 paquetes, 0 violaciones**; 47 usos legítimos de hash TX y una excepción histórica QBFT específica.

Los resultados y comandos reales están en `SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6568.log`. No se ejecutó la suite integral diferida. El runner final aplica las mismas selecciones en dos pasadas y agrega integridad, replay histórico, copia entre filesystems y compilación del servicio y del mantenimiento. El cierre de la entrega exige PASS sobre el ZIP extraído encima de una copia independiente de la base; el log externo de cierre conserva esa comprobación sin alterar retrospectivamente el ZIP sellado.

## Formato, integridad y reproducción histórica

Go 1.23.2, módulos offline; `gofmt` y organización de imports con goimports antes del manifiesto. El verificador 6568 utiliza inventarios cerrados y SHA256, preserva cada preimagen y reconstruye 6567 para ejecutar su verificación histórica. No usa hardlinks. El prefijo original de auditoría se conserva exactamente: 2778683 bytes, SHA256 `cbea019870dde6c615d6afe18aa9d583aecb90ad45588cf35c26cdd5739dc2ce`.

El manifiesto anterior 6567 queda intacto, SHA256 `6c3edd7d4e3904b4ea6b7ff3601086f40708f30b835fa213ffc111173a74bd4a`. Los scripts históricos no se editan para aceptar los nuevos bytes. Ante divergencia, el verificador identifica el archivo y sus hashes esperado/real.

## Aplicar y continuar

**Aplicar en DEV y ejecutar el runner 6568**, siguiendo `SCAVIUM_Faucet_Impl26_HANDOFF_Corte6568.md`, que incluye extracción, validación y comandos Git completos. Después, desplegar por el procedimiento operativo vigente y revisar el plan de reparación del claim original. No repetir transferencia, depósitos, activación ni claims.

Hay una nueva migración aditiva 114 y un binario de mantenimiento incorporado a `make build`. El CLI no migra una base ni arranca el Faucet; plan es lectura y apply requiere el digest explícito. La reparación debe realizarse en la ventana operacional descrita en el handoff.

## Wallet y estado real

El contrato `SCAVIUM_Faucet_Impl26_WALLET_CLAIM_RECOVERY_Corte6568.md` mantiene impl22 y añade recuperación GET por clave, junto al GET por ID existente. El POST conserva campos y admisión; la incertidumbre posterior al commit devuelve 503 `claim_unavailable` con la identidad durable. Se entrega documentación para Wallet, sin modificar su repositorio Flutter.

On-chain del primer claim: **PASS recibido del operador**. Contabilidad y recuperación HTTP reales: **pendientes**. El fixture verifica los importes esperados —gas gastado `51527000`, disponible `548473000`, un SCTEST1 distribuido y uno disponible—, sin presentar ese fixture como una modificación de TESTNET. Global/X.5 conserva 82% / 18% histórico sin inventar ponderación nueva; los estados precisos están en X.5/6568.
