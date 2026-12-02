# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO corte 5790

**BASE APLICADA 5580. ULTIMO GENERADO 5790 NO APLICADO. PROXIMA ITERACION 5791. NO APLICAR TODAVIA.** Entregar `scavium-netgen-phaseX.impl26.iter5581-N.zip` como diferencial acumulativo contra el ZIP aplicado 5580. No volver a base 5456 ni iniciar desde 5781. Mantener el historico y el prefijo literal de `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` (append-only), los tres documentos de continuidad, manifiesto y SHA256 externo; verificar CRC, hashes y archivos incluidos. Ejecutar multiples ciclos reales de codigo, revisiones y pruebas focales, sin prolongar solo utilitarios marginales.

## Nuevo avance 5781-5790

- **5781 RED / 5782 GREEN:** owner keyed disable sin `DisableOwnerCampaignKey` consumia challenge antes de devolver 503; se precomprueba capacidad, proof no gastado, tests y regresiones PASS.
- **5783 RED / 5784 GREEN:** owner create con `request_key` y update con key/CAS sobre fallback de memoria consumian prueba pese a ser siempre rechazadas. Contrato opcional `OwnerCampaignMutationAvailable(action,keyed,versioned)` en los administradores oficiales; preflight en HTTP antes de validar proof. SQLite anuncia interfaces de writers realmente disponibles y memoria declara sin replay/CAS. No sustituye autorización final ni afecta adapters externos sin contrato opcional.
- **5785:** integración real firma Ethereum + challenge SQLite, primer POST owner keyed a admin no durable -> 503, mismo proof sobre admin SQLite -> una campaña creada; reuso de challenge -> 401. PASS x3.
- **5786:** tests de matriz de capacidades in-memory y SQLite PASS x3.
- **5787-5788:** pruebas focales HTTP/admin/SQLite/Faucet 164 principales + 152 subpruebas PASS, `go vet -tests=false` 8 paquetes PASS, `go build ./cmd/scavium-faucet/...` PASS, Go 1.23.2 offline deps v2.
- **5789-5790:** documentacion, auditoria append-only, manifiesto, tres archivos de continuidad y ZIP con CRC/SHA, NO codigo funcional adicional.

## Restricciones y pendientes

DIFERIDOS POR ACUERDO: SQLite integral completa, `go test -race` general y E2E prolongados; usuario los ejecuta localmente al aplicar. Evitar tocar revocacion ordinaria verificada, fallback estatico, proxy/XFF, go.mod/go.sum sin motivo. Conservar migracion 069 para probar con datos reales. Campaign1178 FAIL preexistente en base 5705; siete hashes historicos del manifiesto 5580 discrepantes, NO inventar reparacion.

PX1 snapshots originales y aceptacion; PX5.1 proxy/firewall/XFF/roles desplegados; PX5.2 Flutter Wallet final, captcha/riesgo/proof-IP/campanas/E2E y posible atomicidad proof+owner mutation; PX5.3 Ed25519 custodia/rotacion/aprobacion independiente; PX5.4/PX6.1 EVM externo finality/reorg; PX5.5 suites integrales. **Global historico 82%/18% (delta 0 pp); X.5 no ponderado, cero hitos generales nuevos cerrados. NO APLICAR TODAVIA.**
