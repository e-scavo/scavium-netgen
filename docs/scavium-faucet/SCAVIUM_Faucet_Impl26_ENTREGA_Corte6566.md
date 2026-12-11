# SCAVIUM Faucet — Implementación 26 / PhaseX — Entrega incremental 6566

**Base única:** ZIP acumulativo `scavium-netgen-phaseX.impl26.iter6565.implementado.zip`. **Salida:** un ZIP parcial con prefijo `scavium-netgen/`, sólo archivos intervenidos y nuevos; incorpora preimagen histórica exacta y manifiesto SHA256, audit append-only, runner y tests.

## Alcance funcional

- Nuevo GET autenticado y de sólo lectura `/api/v1/wallet/campaigns/{campaign_id}/funding/deposits/{tx_hash}` y alias `/api/v1/faucet/wallet/campaigns/...`.
- Una lectura SQLite consistente valida propietario/campaña/token y busca el hash **globalmente**, sobre clave primaria verificada y con detección de duplicados por diferencias de mayúsculas.
- HTTP 200 `credited` con importe registrado exacto, o `not_credited` sólo tras consulta global exitosa; 400/401/404/409/503 sin revelar datos ajenos. La respuesta de ausencia es una observación temporal.
- Resolución de acreditaciones durables cuyo snapshot RPC posterior falló; no se necesita RPC para esta consulta.
- Diagnósticos internos con request ID y clases acotadas, nunca secretos o detalles de filas ajenas.
- **POST 6564, SQLite migraciones 112/113, crypto, canonicalidad 6565, balances, campañas y sender sin modificaciones.**

## QA y entrega

- Pruebas locales focales Go dos pasadas de HTTP, SQLite, canonicalidad ERC-20/SCV, política Wallet anterior y guardia tipada. La guardia inspecciona 276 fuentes de 47 paquetes: PASS, 0 violaciones.
- Compilación de binario Faucet `go build -p 1 -buildvcs=false`: PASS (sin desplegar).
- Verificación SHA del corte, reconstrucción exacta de 6565, auditoría append-only y test de tamper y copia entre filesystems: comprobados por `scripts/impl26/verify_impl26_delivery_6566.py` y su unittest. Runner exige dos pasadas salvo opción explícita `FOCUSED_PASSES=1`.
- Formato `gofmt` aplicado a todos los Go tocados antes del sellado; hashes calculados **después** de toda modificación y verificados nuevamente sobre extracción limpia del ZIP.
- Los registros efectivos están en `SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6566.log` (Go pre-sellado) y el log externo de validación limpia adjunto con la entrega.

## DEV / TESTNET

DEV 6566 implementado y sometido a pruebas offline; pendiente de aplicación/aceptación en DEV del operador. **TESTNET continúa 6565** hasta autorización independiente y despliegue Phase30. El GET de aceptación TESTNET debe hacerse **después** del nuevo despliegue, con `asset=erc20` y el hash original, conservando journal. La última observación SQLite de ese hash fue 0 créditos, por lo que se espera `not_credited`, sin acreditación. Si la observación cambió, la respuesta correcta puede ser `credited` o error; no forzar expectativas ni editar base.

No hubo nuevas transferencias, créditos, activaciones, reclamos, migraciones ni despliegues. Financiar SCV y activar/reclamar son fases posteriores distintas.

## Aplicación y comando DEV

Desde el directorio **padre** del repositorio (respetar prefijo ZIP):

```bash
cd ~/scavium
unzip -o /RUTA/scavium-netgen-phaseX.impl26.iter6566.incremental.zip
cd scavium-netgen
set -o pipefail
(
  set -e
  GO_TEST_TIMEOUT=180s bash scripts/check-impl26-functional-6566.sh
  python3 scripts/impl26/verify_impl26_delivery_6566.py --check-cut-6566
) 2>&1 | tee /tmp/scavium-impl26-6566-dev.log
printf 'Resultado final: %s\n' "${PIPESTATUS[0]}"
```

Se recomienda **no** ejecutar suite general durante desarrollo. Conservar el ZIP completo aplicado 6566 como nueva base en el siguiente turno; no aplicar un segundo incremental correctivo salvo defecto real.
