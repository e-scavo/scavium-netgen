# SCAVIUM Faucet — PRÓXIMA TAREA tras corte 6548

## Aplicar diferencial y validar DEV

1. Aplicar `scavium-netgen-phaseX.impl26.iter6546-6548.incremental.zip` sobre **ZIP completo 6545 corregido** (no sobre la primera copia incompleta). El ZIP tiene prefijo `scavium-netgen/`; extraer desde el directorio padre del repositorio.
2. Ejecutar en DEV sin sudo ni RPC real:

```bash
cd ~/scavium/scavium-netgen
set -o pipefail
(
 set -e
 bash scripts/check-impl26-functional-6546-6548.sh
 python3 scripts/impl26/verify_impl26_delivery_6548.py --check-cut-6548
) 2>&1 | tee /tmp/scavium-impl26-6546-6548-dev.log
echo "Resultado final: ${PIPESTATUS[0]}"
```

3. Si PASS, aportar log y ZIP COMPLETO actualizado; NO suite general, race ni `make build` por estos scripts Python. Si FAIL, correctivo `6548.1` antes de 6549.

## PX6.1 — aprovechar aceptación real ya hecha

El operador ya confirmó dos VPS r01/r02, HTTPS/443, cambios productivos supervisados, roles conservados y observación dual real PASS; **NO repetir migración/reinicio/chain ID/recibo histórico**. Tras aplicar en DEV, consultar `SCAVIUM_Faucet_Impl26_ACEPTACION_PX61_Corte6548.md` para dos verificaciones nuevas: 6546 offline sobre evidencia privada que ya existe, y 6547 nuevo plan más eventual consulta estructural de sellos (solo lectura). Si no hay necesidad de prueba criptográfica adicional para política de aceptación, someter a revisión formal el criterio sin inflar pruebas. NO declarar finalidad criptográfica basada en conteo de sellos.

## Independientes

- PX1: localizar backup de SQLite **genuinamente legado** y realizar inspección + ensayo offline, no producir legado ficticio de la DB actual.
- PX5.1: confirmación privada de custodia segregada de tokens, sin exponerlos.
- PX5.2: MetaMask ya conectado, historial aceptado; no pagar de nuevo para repetir aceptación.
- PX5.4: segundo SERVIDOR Faucet diferido; no investigar de nuevo pausados aceptados. PX5.3 y PX5.5 según plan anterior.

Próxima iteración principal **6549**. Histórico global **82%** / resto **18%**; X.5 sin denominador ponderado.
