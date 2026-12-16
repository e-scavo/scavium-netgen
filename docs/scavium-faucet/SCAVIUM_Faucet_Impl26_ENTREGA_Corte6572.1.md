# Entrega incremental — SCAVIUM Faucet Implementación 26 / PhaseX 6572.1
Base exclusiva: scavium-netgen-phaseX.impl26.iter6572.implementado.zip, SHA256 04a1e8a6403e095e8830577d6051f4ba885941c8f4e37cdc998f781d7b390fc2. Incluye las mejoras 6571.1 ya aplicadas; no se revertirán. ZIP parcial sólo nuevos/modificados, con preimágenes y auditoría append-only. No binarios/config/secrets/DB/migraciones/dependencias.

## Cambio
Corrección precommit de worker ante contención real de SQLite (received recovery y exclusive reservation); pin/discard de conexión si resultado COMMIT/rollback ambiguo, no reenvío. Bounded backoff y nuevo preflight; tercero consecutivo fatal. Nuevos diagnósticos de compatibility por digest sin cambiar contrato. Evidencia SCPROV1 43/43 consolidada. Véase AUDITORIA_SQLITE y WALLET_ACEPTACION del corte.

## DEV
Validar checksum del incremental antes de aplicar sobre base 6572 (rutas scavium-netgen/), después desde raíz:

```bash
python3 scripts/impl26/verify_impl26_delivery_6572_1.py --check-cut-6572.1
set -o pipefail
FOCUSED_PASSES=2 GO_TEST_TIMEOUT=600s GO_BUILD_TIMEOUT=600s bash scripts/check-impl26-functional-6572.1.sh 2>&1 | tee /tmp/scavium-impl26-6572.1-dev.log
resultado=${PIPESTATUS[0]}
printf 'Resultado focal: %s\n' "$resultado"
```

Si PASS, ejecutar `make clean && make build` en DEV. No suite integral durante este desarrollo. El runner focal valida inventario de 99 funciones, 2 pasadas; local Go 1.23.2 offline del proyecto, dependencias intactas. En extracción local sin VCS el build requirió GOFLAGS=-buildvcs=false; no alterar toolchain ni hashes del usuario. Log real incluido. La aceptación DEV del operador con Go 1.24.13 todavía no consta.

Histórico: usar verificador 6572.1, no ejecutar el de 6572 directamente en árbol nuevo. El ZIP aplicado ya tenía 6571.1 y 6572 como ramas paralelas; 6571.1 original audit no disponible, entradas no audit y replay 6572 PASS. Se conserva prefijo exacto del audit actual; no se simula la rama de audit perdida.

## Atención operativa
Aplicar en DEV y retornar resultado focal/compilación. No desplegar automáticamente. TESTNET 6572 ya pagó exactamente una vez; no repetir ni recargar saldo para probar. Despliegue posterior con procedimiento Phase30, respaldo, rollback y smoke read-only sobre el claim original; debe autorizarse aparte. No modificar Besu, nodos, DB ni configuración. No cerrar disponibilidad operativa sin evidencia. Resta además 503 owner previo, 404 original no atribuible, autoridad histórica y gates PhaseX tradicionales.
