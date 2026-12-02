# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO corte 5800

**ULTIMA BASE APLICADA 5580. ULTIMO GENERADO 5800 NO APLICADO. PROXIMA ITERACION 5801. NO APLICAR TODAVIA.** Mantener siempre ZIP `scavium-netgen-phaseX.impl26.iter5581-N.zip` como diferencial acumulativo respecto de 5580. No volver a base 5456 ni entregar solo 5791-N. Preservar todos los cambios entre 5581 y 5800, y el prefijo literal historico de `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` (append-only). Incluir tres documentos de corte con nombres historicos, log de validaciones y manifiesto de hashes dentro del ZIP, mas SHA256 del ZIP externamente. Comprobar CRC, manifest, diferencias y nombres.

## Corte funcional 5791-5800

- 5791 RED memoria/SQLite: proof se consumia por token ausente, campana ausente/ajena o duplicado determinista.
- 5792 GREEN: preflight de negocio opcional en administradores oficiales; revalidacion final de autoridad y unicidad permanece en escritor.
- 5793 seguridad: el preflight de negocio NO puede enumerar existencia antes de autenticacion. `CheckWalletProof` verifica firma real sin consumir challenge, en memoria y persistente; la comprobacion final `VerifyWalletProof` continua consumiendolo. E2E firmado SQLite comprobo rechazo inicial 400 sin consumo, posterior creacion 201, duplicado 400 sin consumo de nuevo proof, firma invalida 401 sin oraculo de IDs y creacion de segundo ID. PASS.
- 5794 RED/GREEN: CAS unkeyed obsoleto ahora responde 409 antes de consumo, permite retry con version actual y firma original. Offsets RFC3339 equivalentes PASS; keyed CAS conserva replay transaccional.
- 5795 validaciones de check no consumidor en memoria y SQLite, PASS.
- 5796 regresiones: correccion de disable owner de token ya inactivo (permitida), sin aflojar permisos; tests heredados 3970, 3936, 5504 PASS.
- 5797-5798: pruebas focales seleccionadas en HTTP/admin/Faucet/SQLite, 334 principales y 298 subpruebas PASS (repeticiones -count=2), `go vet -tests=false` ocho paquetes PASS y `go build ./cmd/scavium-faucet/...` PASS. Go 1.23.2 offline deps v2.
- 5799-5800: auditoria append-only, API, tres documentos, hashes, log y ZIP. Solo documentacion/consolidacion.

**NO atribuir atomicidad completa proof+campana:** si falla la escritura despues del consumo definitivo del challenge, todavia puede requerirse un proof nuevo. No cambiar protocolo de firma unilateralmente. No tocar revocacion ordinaria verificada, fallback estatico, politica de proxy, go.mod/go.sum ni migrations sin necesidad.

**PENDIENTES:** PX1 snapshots/aceptacion; PX5.1 proxy/firewall/XFF/roles desplegados; PX5.2 Flutter Wallet final, captcha/riesgo/campanas/proof-IP/E2E, atomicidad owner; PX5.3 Ed25519 custodia/rotacion/aprobacion independiente; PX5.4/PX6.1 EVM externo finality/reorg; PX5.5 SQLite integral concluyente, race general y E2E historicos locales del usuario, SIEMPRE DIFERIDOS. Migracion 069 incluida, validacion productiva pendiente; Campaign1178 FAIL preexistente base 5705 (no alterar seguridad); siete hashes incongruentes 5580 preservados historicamente. **Global 82%/18% delta 0pp; X.5 no ponderado, cero hitos generales nuevos cerrados. NO APLICAR TODAVIA.**
