# SCAVIUM Faucet - corte de continuidad impl26 iter1523

- **Base de aplicacion:** repositorio completo iter1471; ZIP diferencial acumulativo iter1523 incluye todos los archivos intervenidos desde 1472, no requiere aplicar los ZIP intermedios.
- **No aplicar todavia:** el usuario desea acumular mas hitos antes de instalar. Continuar desde el acumulativo 1523.
- **Hitos nuevos:** 1520-1522: barreras de cancelacion en `PersistentReadService.CreateClaim`, antes de validacion, despues de generar ID y antes del escritor; 1523: barrera de cancelacion antes de mutar reclamo/idempotencia en memoria tras reloj.
- **Validacion real:** Go 1.23.2 offline: pruebas nuevas PASS; `go test -count=1` de faucet/httpapi/abuse/iputil PASS; `go test -race -count=1` de los mismos paquetes PASS. Aceptacion 1396 completa sobre 1523 PENDIENTE. No atribuir certificaciones X.1-X.7 nuevas.
- **Avance:** 82% global historico estimado / 18% pendiente, no recalculado. 20/46 testigos offline individuales, 26 sin testigo, 0/46 contratos certificados integralmente.
- **Pendientes principales:** integracion Wallet/navegador, EVM controlada/real, finality/reorg, recuperacion y aceptacion funcional X.1-X.7, full-acceptance sobre acumulativo.

## Entorno Go 1.23.2 y dependencias offline del proyecto

Buscar primero `scavium-go123-dependencies-impl26-v2.zip` en las Fuentes compartidas del proyecto. Comprobar acceso a bytes y extraccion real; listado no garantiza disponibilidad. El archivo contiene 166 modulos y metadatos `.mod`. Si esta accesible, restaurar mediante proxy local de modulos y ejecutar con `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local` una vez restaurada la cache; si no esta accesible, pedir adjuntarlo antes de pruebas con dependencias ausentes. Conservar Go 1.23.2 y no actualizar innecesariamente `go.mod`, `go.sum` o modulos. Mantener ZIP de dependencias separado de incrementales. No regenerar ni solicitar los 166 modulos si el ZIP funciona. Registrar PASS, FAIL y PENDIENTE por separado. Esta seccion complementa, no reemplaza, las reglas historicas de iteracion acumulativa, auditoria estatica y continuidad impl26.


Corte de trabajo interno 1531 (NO APLICADO): cancelacion en fronteras persistentes; PASS focalizadas y race de cuatro paquetes; acceptance 1396 pendiente. Base acumulativa diferencial desde 1471. Dependencias offline Go 1.23.2 en ZIP separado.
