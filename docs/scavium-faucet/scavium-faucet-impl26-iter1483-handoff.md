# Continuidad SCAVIUM Faucet — implementación 26 / corte de autoría 1483

**Leer íntegramente** `scavium-faucet-impl26-iter1479-master-prompt.md`, `scavium-faucet-impl26-iter1479-handoff.md`, `scavium-faucet-impl26-iter1050-master-prompt.md`, handoff 1285, `.agent/rules.md`, matriz X.1–X.7 y auditoría estática. Este documento es ADITIVO, no reemplaza reglas previas.

## Entorno Go 1.23.2 y dependencias offline del proyecto

Buscar `scavium-go123-dependencies-impl26-v2.zip` entre Fuentes compartidas y comprobar acceso real a bytes y extracción. Si accesible, restaurar `cache/download/` en un GOPATH aislado y usar `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`; no actualizar `go.mod`, `go.sum`, toolchain ni módulos. Mantener dependencias separadas de incrementales. Si inaccesible, pedir el ZIP adjunto antes de intentar suites sin dependencias. Documentar PASS/FAIL/TIMEOUT/PENDIENTE sin inferencias.

## Corte acumulativo

Base completa del usuario: 1471, con aceptación 1396 PASS reportada por usuario. Incremental acumulativo 1479 (no aplicado todavía por usuario en esta conversación) contiene 1472–1479, 20/46 testigos offline, 0 certificados. El presente diferencial de trabajo 1480–1483 se añade a esa base, sin sustituirla; solo entregar un ZIP que acumule todos los archivos intervenidos desde 1471. El usuario indicó **no aplicar aún** y seguir acumulando hitos.

Cambio productivo: `cmd/scavium-faucet/internal/iputil/iputil.go` valida XFF/X-Real-IP únicamente desde peer confiable; nuevo `iputil_iter1480_1483_test.go`. Tests offline de iputil/httpapi/abuse y race focalizado PASS. La integración real de proxy, full acceptance 1396 y certificación X.1–X.7 sobre este corte están pendientes.

## Próxima prioridad

Buscar brechas funcionales productivas reproducibles (wallet, EVM/finality/reorg, recuperación y auditoría); no sumar testigos sin aportar cobertura útil. Mantener contratos, persistencia, tests existentes, documentación histórica y ZIP solo de archivos nuevos/intervenidos. Avance 82% histórico, 18% pendiente; no confundir testigos con certificación.


Corte de trabajo interno 1531 (NO APLICADO): cancelacion en fronteras persistentes; PASS focalizadas y race de cuatro paquetes; acceptance 1396 pendiente. Base acumulativa diferencial desde 1471. Dependencias offline Go 1.23.2 en ZIP separado.
