# SCAVIUM Faucet — Implementación 26 — corte 6572

## Alcance y base

Único incremental acumulativo contra el ZIP completo 6571 del operador, SHA256 `58d917571ec5e34556f6b921f1b7f924bfecbee648fdef1c676ba4ff9975290f`. Incluye los avances de ambos checkpoints de desarrollo, las integraciones y las correcciones de esta última continuación. No requiere aplicar ningún checkpoint. Contrato congelado 6572 r2, SHA256 `9e292cfa66df0207ecba84963f674a98275126c023fac66905d2a7119b7df973`, sin cambios; se reproduce con sus fixtures y verificador en `contrato-6572/`.

## Implementación

- LP1 byte a byte, EIP-191 de intención específica, challenge genérico para emisión/consultas y challenge específico de uso exclusivo para negocio managed. Esquemas exactos y digests separados de solicitud/intención, CAS y firmas de prueba del contrato. Reemplazo cercado mediante generación durable, estados de ejecución, recibo/auditoría/resultado atómicos. Recuperación por GET, no repetición automática de POST.
- Migraciones aditivas 116 (`owner_intent`), 117 (`owner_lifecycle`) y 118 (`owner_lifecycle_barriers`). Clasificación conservadora por registro, evidencia de aprobación y publicación, identidad/economía y ausencia de contradicciones. Legacy y SCV conservan su circuito; ambiguos bloqueados sin perder lectura económica propia. No se promueven automáticamente tokens legacy habilitados. Arranque fail-closed ante alias estáticos o esquema/control incoherente.
- Borrador de campaña disabled, edición managed, políticas origin/current persistidas, ERC-20 y SCV financiables antes de habilitar distribución. Identidad, confirmaciones, destinatario y unicidad global del hash, canonicalidad y elegibilidad en commit. Ledger y distribuidor 6562–6566 conservados; 201 con snapshot pendiente recuperable por hash y receipt; nunca segunda transferencia para solucionar HTTP.
- Activación token y campaña como operaciones independientes, candidato financiado, autoridad owner/rol actual revalidada, saldo compartido y controles finales. Deshabilitación voluntaria, hold/release administrativo durable con CAS y auditoría; release no reactiva. Rutas anteriores no permiten eludir el control. Revocación extraordinaria independiente preservada.
- Barreras SQLite de admisión, firma y broadcast, incluyendo separación entre autorización de inicio y cierre de un envío previamente autorizado. Hold no borra créditos, reservas, receipts ni conciliaciones históricas. Las nuevas admisiones y autorizaciones de envío bajo hold son rechazadas. Las ya emitidas siguen recuperación segura.
- Integración productiva de capability, rutas HTTP, roles, alias de API, proyecciones aditivas, orden y titularidad de listados históricos, deadlines de operación/escritura por ruta y diagnósticos acotados. No se cambiaron políticas globales WAL/FULL, presupuestos económicos históricos ni custody.

## Validación

Ver log sellado `SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6572.log` e inventario exacto `scripts/impl26/focused_go_selection_6572.json`. Go 1.23.2 offline local, 328 principales por pasada, incluidas las 174 de 6571. Se ejecutan dos pasadas y no la suite general. Los 96 ejemplos HTTP de r2 son fixtures documentales, no 96 peticiones a TESTNET; la prueba Go contrasta respuestas reales seleccionadas, además de los vectores LP1 y negativos, fronteras SQLite, carreras y pérdida de respuesta real en loopback. Wallet/Dart no se modifica ni se ejecuta en este corte; la aceptación Flutter impl26 es separada. No constituye aceptación operativa de SCPROV1 económica.

## Aplicación DEV exclusivamente

Desde raíz del repositorio 6571, aplicar el ZIP sobre `scavium-netgen/` conservando rutas; ejecutar:

```bash
python3 scripts/impl26/verify_impl26_delivery_6572.py --check-cut-6572
FOCUSED_PASSES=2 GO_BUILD_TIMEOUT=600s GO_TEST_TIMEOUT=600s bash scripts/check-impl26-functional-6572.sh
make clean && make build
```

No se debe cambiar configuración del editor para conservar los hashes. El verificador revisa también los imports normalizados. La comparación independiente usa copias de archivos, no hardlinks. El histórico de 6571 se verifica en sombra con preimágenes y prefijo del audit; no se reescriben manifiestos anteriores. El ZIP no contiene binarios, credenciales ni DB.

## Operación posterior

Consultar `SCAVIUM_Faucet_Impl26_WALLET_OWNER_ECONOMICO_Corte6572.md` y el contrato congelado. No desplegar ni realizar financiación/activación/reclamos sin aceptación DEV y autorización posterior. No repetir registro/reverificación/publicación SCPROV1 ya cerrados. No ejecutar SQL manual para resolver depósitos. Retiros, devolución y rotación permanente incompatible quedan pendientes de diseño MAINNET. X.5: referencia histórica 82%/18% hasta revisión formal de hitos.

## Resultado local definitivo

- 328/328 pruebas principales por pasada, dos pasadas: 656/656 principales y 1.254/1.254 subtests (627 por pasada); cero fallos y cero omisiones.
- Verificación documental r2: 96 ejemplos HTTP, 10 vectores de firma, 26 negativos y 6 secuencias de recuperación. Contraste funcional Go seleccionado adicional a la verificación documental.
- `go vet`: PASS. Guard de canonicalidad: 320 archivos productivos, 50 paquetes, 47 selectores de transacción, una excepción QBFT revisada, cero infracciones.
- Compilación local de Faucet y accounting-reconcile, y `make build` de los 17 ejecutables con `BIN_DIR` temporal: PASS.
- Verificador de integridad: 11 pruebas positivas/negativas, incluido histórico 6571, contrato y fixtures; 46 fuentes Go normalizadas.
- No suite general ni TESTNET. El ZIP se sella después de las pruebas; la evidencia externa de reconstrucción independiente complementa el log incluido sin dependencia circular de hashes.
