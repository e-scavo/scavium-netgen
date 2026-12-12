# SCAVIUM Faucet — Implementación 26 / PhaseX — Handoff 6568

## Base y alcance

Aplicar un único ZIP incremental 6568 sobre la base completa **6567**. Fuente: ZIP del proyecto SHA256 `5714a0af050199b13b78749a5060c5e449fe74c83e803a069144ce0730e76604`. Sólo archivos nuevos/intervenidos y preimágenes históricas; sin bases, claves, binarios o proyecto completo.

Primer claim ERC-20 de Wallet Phase10 impl22: **PASS on-chain informado por el operador**. Aceptación contable y recuperación HTTP real: pendientes. El corte corrige ACK, todos los escritores terminales pertinentes y la lectura de pruebas, añade GET por clave e incorpora reparación histórica oficial auditada.

Se preservan `go.mod`/`go.sum`. La fuente actual usa Go 1.23.2, go-ethereum 1.15.11 y SQLite 1.37.0; se usaron ese toolchain y módulos offline. No se trasladan dependencias de otra base.

## 1. Aplicar y verificar en DEV

Partir del árbol 6567 aplicado, con los cambios locales identificados. No presuponer que `main` sea más reciente que la rama activa:

```bash
cd ~/scavium/scavium-netgen
git status --short
git switch -c impl26-6568-erc20-accounting
cd ~/scavium
unzip -o /RUTA/scavium-netgen-phaseX.impl26.iter6568.incremental.zip
cd scavium-netgen
set -o pipefail
(
  set -e
  GO_TEST_TIMEOUT=180s bash scripts/check-impl26-functional-6568.sh
  python3 scripts/impl26/verify_impl26_delivery_6568.py --check-cut-6568
) 2>&1 | tee /tmp/scavium-impl26-6568-dev.log
resultado6568=${PIPESTATUS[0]}
printf 'Resultado final 6568: %s\n' "$resultado6568"
```

El runner ejecuta dos pasadas focales, canonicalidad, 13 pruebas de integridad, replay histórico y compilación del Faucet y mantenimiento. No ejecuta suite integral ni operaciones remotas. `GO_TEST_TIMEOUT=240s` permite ampliar el límite sin modificar fuentes selladas; `FOCUSED_PASSES=1` selecciona una sola pasada explícita.

Después de PASS, registrar sólo los archivos del corte:

```bash
cd ~/scavium/scavium-netgen
python3 - <<'PYFILES'
import subprocess
from scripts.impl26 import verify_impl26_delivery_6568 as v
v.verify(v.ROOT)
subprocess.run(['git', 'add', '--', *sorted(v.REQUIRED | {v.MANIFEST})], check=True)
PYFILES
git diff --cached --stat
git commit -m "impl26 6568 ERC20 ACK, atomic gas accounting and existing claim recovery"
```

Para integrar, volver a la rama base real del operador y ejecutar `git merge --ff-only impl26-6568-erc20-accounting`. Si esa rama avanzó, revisar la divergencia antes de integrar. Esta entrega no hace commits ni modifica remotos por cuenta del operador.

`make build` incorpora `bin/accounting-reconcile`. El runner compila los dos binarios afectados; no declara haber compilado todos los comandos históricos. Compilación independiente:

```bash
go build -buildvcs=false -o bin/accounting-reconcile ./cmd/scavium-faucet/maintenance/accounting-reconcile
bin/accounting-reconcile --help
```

## 2. Preparar la operación histórica después de DEV

La entrega no ejecuta despliegue, reinicio, migraciones de la base real ni conciliación remota. Usar el procedimiento Phase30 vigente, conservando backup y evidencia. La migración nueva `114_claim_accounting_audit_6568.sql` agrega el journal de reparación y sus protecciones append-only; no reescribe reclamos.

Usar una ventana de mantenimiento con el worker detenido y sin lease activa de reconciliación ni marcador de broadcast pendiente. La utilidad rechaza leases activos y marcadores pendientes; detener el worker es un requisito operativo. No borrar marcadores ni editar SQLite para hacerla pasar. No detiene/inicia servicios por sí misma. El plan puede leerse antes de migración 114; aplicar exige que el despliegue oficial haya aplicado esa migración. La utilidad nunca crea o migra una base.

Obtener de la instalación vigente:

```bash
read -r -p 'Ruta exacta de SQLite vigente: ' FAUCET_DB
read -r -p 'URL RPC de R01: ' RPC_R01
read -r -p 'URL RPC de R02: ' RPC_R02
read -r -p 'Confirmaciones exigidas, al menos el umbral vigente de Faucet: ' FAUCET_CONFIRMATIONS
```

Las URLs no admiten credenciales de usuario en su autoridad y deben identificar hosts distintos. Eso no certifica independencia administrativa; conservar la procedencia de R01/R02. La profundidad debe ser positiva y al menos `SCAVIUM_FAUCET_MIN_CONFIRMATIONS` vigente; no reducirla para lograr aceptación. Las 335 confirmaciones informadas son una observación histórica.

## 3. Plan de solo lectura para el claim exacto

Ejecutar el binario compilado para el sistema del VPS con sus permisos operativos habituales:

```bash
bin/accounting-reconcile --database "$FAUCET_DB" --claim-id claim_fc202b4b0f0d453ec3bbbf9781a38add --tx-hash 0x62e0b19a61329dbbbe33ef3145e8639240f08947f16f2ed295d097e73bc006d7 --chain-id 1987374788 --rpc-primary "$RPC_R01" --rpc-secondary "$RPC_R02" --min-confirmations "$FAUCET_CONFIRMATIONS" --report-file accounting-6568-plan.json
```

El reporte debe tener nombre nuevo y se crea con permisos `0600`; no sobreescribe evidencia. En un fallo puede quedar un archivo vacío de esa tentativa: conservarlo/renombrarlo y usar otro nombre para el siguiente reporte. El plan no escribe la base; sí genera el reporte solicitado. Timeout total predeterminado 45 s; `--timeout 90s` es válido, con límite de 10 minutos.

Revisar el JSON y comprobar:

| Campo | Resultado esperado del incidente |
| --- | --- |
| `version` | `6568` |
| `claim_id`, `tx_hash`, `chain_id` | Exactamente los de este handoff |
| `block_number`, `nonce` | `9244591`, `2310` |
| `block_hash` | `0xf3d588ddc4dd6b41f8f0e02a35bfdda1619b590c22356f873552d3734db518a3` |
| `after.token_id`, `after.token_type` | `sctest1`, `erc20` |
| `after.amount_wei` | `1000000000000000000` |
| `reserved_gas_wei` | `300000000` |
| `gas_used`, `effective_gas_price_wei` | `51527`, `1000` |
| `gas_spent_wei`, `gas_released_wei` | `51527000`, `248473000` |
| `applied` | `false` en el plan |
| `plan_sha256` | Digest de 64 hexadecimales para esta evidencia exacta |

La forma anterior `native/SCAV`, destino contrato y valor cero sólo se reconoce cuando coincide con el defecto demostrado y el journal firmado. Otra corrupción, precio contradictorio, receipt distinto, reorg, prueba insuficiente, tipos físicos incompatibles o estado ambiguo falla cerrado. No forzar aceptación editando el plan ni recalculando un digest externo.

## 4. Aplicación explícita de ese plan

Después de revisarlo y disponer de migración 114, extraer el digest sin modificarlo:

```bash
PLAN_SHA256_6568="$(python3 - <<'PYPLAN'
import json, re
with open('accounting-6568-plan.json', encoding='utf-8') as f:
    plan = json.load(f)
assert plan['version'] == 6568
assert plan['claim_id'] == 'claim_fc202b4b0f0d453ec3bbbf9781a38add'
assert plan['tx_hash'] == '0x62e0b19a61329dbbbe33ef3145e8639240f08947f16f2ed295d097e73bc006d7'
assert re.fullmatch('[0-9a-f]{64}', plan['plan_sha256'])
print(plan['plan_sha256'])
PYPLAN
)"
bin/accounting-reconcile --database "$FAUCET_DB" --claim-id claim_fc202b4b0f0d453ec3bbbf9781a38add --tx-hash 0x62e0b19a61329dbbbe33ef3145e8639240f08947f16f2ed295d097e73bc006d7 --chain-id 1987374788 --rpc-primary "$RPC_R01" --rpc-secondary "$RPC_R02" --min-confirmations "$FAUCET_CONFIRMATIONS" --apply-plan-sha256 "$PLAN_SHA256_6568" --operator "$USER" --report-file accounting-6568-applied.json
```

Sólo cambia los campos contables derivados y registra su auditoría en el mismo commit. El digest incluye el estado durable relevante; un plan obsoleto no se aplica. El avance normal del head sin cambio de evidencia no lo invalida.

Si se pierde la respuesta después del commit, repetir con **el mismo digest original**, los mismos parámetros y un nombre de reporte nuevo. `already_applied=true` exige coincidencia de audit, estado posterior, profundidad y evidencia canónica; no debita otra vez. No generar otro digest con importes cambiados para sobreescribir una liquidación.

## 5. Aceptación contable y recuperación HTTP

Recuperar el claim mediante el GET existente:

```http
GET /api/v1/claim/claim_fc202b4b0f0d453ec3bbbf9781a38add
```

Debe devolver el mismo ID, `status=confirmed`, `token_id=sctest1`, importe y TX originales. Si Wallet sólo conserva la clave, usar el GET nuevo documentado en `SCAVIUM_Faucet_Impl26_WALLET_CLAIM_RECOVERY_Corte6568.md`. `request_id` es correlación de logs, no una clave persistida de consulta.

En la consulta de financiación existente comprobar crédito ERC-20 `2000000000000000000`, distribuido `1000000000000000000`, disponible `1000000000000000000`, crédito SCV `600000000`, gas gastado `51527000`, gas disponible `548473000`, confirmados 1 y pendientes 0. El plan/aplicación verifica el gas del claim; el snapshot de financiación verifica los agregados reales de la campaña.

Conservar los reportes plan/aplicación, journal original y consultas de financiación/claim. Estos resultados cierran los dos pendientes operativos; instalar el código no los cierra. **No repetir el claim, consumir el segundo SCTEST1 ni modificar SQLite a mano.**

## 6. Documentación y verificación

- `SCAVIUM_Faucet_Impl26_AUDITORIA_CONTABLE_Corte6568.md`: causas, cobertura, evidencia y límites.
- `SCAVIUM_Faucet_Impl26_WALLET_CLAIM_RECOVERY_Corte6568.md`: contrato compatible para Wallet impl22.
- `SCAVIUM_Faucet_Impl26_X5_Corte6568.md`: estados y referencia histórica 82% / 18% sin recálculo artificial.
- `SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6568.log`: ciclos internos reales previos al sellado.
- Manifiesto SHA256, inventario CAMBIOS, preimágenes y verificador 6568: bytes actuales, auditoría append-only y cadena histórica, mediante copias independientes sin hardlinks.

El log de cierre externo registra el ZIP exacto aplicado sobre una base 6567 limpia, las dos pasadas y la compilación final. Los manifiestos 6567 y anteriores se conservan; el verificador nuevo reconstruye sus versiones de bytes originales.
