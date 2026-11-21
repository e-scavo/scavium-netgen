# SCAVIUM Faucet PhaseX impl26 - corte acumulativo 1519

**Base de aplicacion:** repositorio completo iter1471. El ZIP diferencial acumulativo 1519 contiene todos los cambios desde 1472; NO aplicarlo todavia, por decision del usuario. No aplicar ZIP intermedios por separado.

## Iteraciones 1513-1519

- 1513: contextos cancelados en endpoints de lectura in-memory.
- 1514: CreateClaim no muta con contexto cancelado antes de entrar.
- 1515: cancelacion durante generacion de ID no registra reclamo ni idempotencia.
- 1516: CreateWalletChallenge no inserta desafios con contexto cancelado.
- 1517: cancelacion durante generacion de desafio no inserta el desafio.
- 1518: VerifyWalletProof respeta cancelacion sin consumir la prueba.
- 1519: deadline vencido conserva `context.DeadlineExceeded`.

Suite faucet PASS; race faucet/httpapi/iputil/abuse PASS con Go 1.23.2 offline. Aceptacion integral 1396 sobre 1519 PENDIENTE. La evidencia es local; no equivale a certificacion funcional de contrato.

## Entorno Go 1.23.2 y dependencias offline del proyecto

Buscar `scavium-go123-dependencies-impl26-v2.zip` en Fuentes compartidas; comprobar acceso a los bytes y extraer `cache/download` a `GOPATH/pkg/mod/cache/download`. Usar `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`, sin actualizar go.mod, go.sum ni modulos. Si los bytes no son accesibles, solicitar adjuntar el ZIP. Conservarlo separado de los ZIP incrementales. Registrar PASS, FAIL y PENDIENTE sin convertir pruebas parciales en aceptacion integral.

## Pendientes y continuidad

46 contratos PhaseX, 20 con testigos offline individuales, 26 sin mapeo, 0 certificados integralmente. Integracion Wallet/navegador, EVM/finality/reorg, recuperacion y aceptacion X.1-X.7 pendientes. Global historico 82%/18% estimado. Continuar con brechas productivas reproducibles, auditoria historica acumulativa y multiples iteraciones internas. No pedir aplicacion hasta reunir mas hitos.


Corte de trabajo interno 1531 (NO APLICADO): cancelacion en fronteras persistentes; PASS focalizadas y race de cuatro paquetes; acceptance 1396 pendiente. Base acumulativa diferencial desde 1471. Dependencias offline Go 1.23.2 en ZIP separado.
