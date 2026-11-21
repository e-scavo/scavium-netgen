# SCAVIUM Faucet impl26 — corte acumulativo 1487

Base de usuario: repositorio completo iter1471. **No aplicar todavía** salvo autorización del usuario. Diferencial acumulativo: 1472–1487, que incluye todo el diferencial iter1483 y los archivos nuevos/modificados de iter1484–1487.

## Estado

- 46 contratos PhaseX X.1–X.7; 20 con testigos offline individuales; 0 completamente certificados.
- Última aceptación integral ejecutada por el usuario: iter1471 PASS (1396 full acceptance). Aceptación de este acumulativo: PENDIENTE.
- Avance global histórico estimado: 82%, restante 18%; no se recalcula sin cierre funcional medible.
- Iter1472–1479: testigos y documentos. Iter1480–1483: validación productiva de IP de cliente. Iter1484–1487: canonicalización de IP y equivalencia literal del proxy confiable.
- `iputil`, `httpapi`, `abuse` go test normal/race: PASS local; cobertura offline 1479: PASS; proxy real y aceptación integral: PENDIENTE.

## Entorno Go 1.23.2 y dependencias offline del proyecto

El archivo `scavium-go123-dependencies-impl26-v2.zip` contiene 166 módulos y metadatos `.mod`. Buscarlo primero entre las Fuentes compartidas del proyecto, verificar acceso real a sus bytes y restaurar caché/proxy local. Ejecutar offline con `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`. Si no está accesible, solicitar adjuntarlo. No regenerar ni volver a solicitar los 166 módulos cuando el archivo funciona. Mantenerlo separado de los incrementales y no modificar go.mod/go.sum ni elevar versión Go 1.23.2 sin necesidad. Documentar PASS, FAIL y pendientes separadamente.

## Reglas de continuidad

Mantener íntegramente el prompt maestro anterior, implementación 26, auditoría estática histórica, incremental diferencial acumulativo, no romper contratos existentes y ejecutar múltiples pasadas internas antes de proponer aplicar. No confundir testigos offline con certificación funcional. Prioridades: integración Wallet/navegador, EVM controlada, finality/reorg, recuperación y certificación X.1–X.7; detectar brechas reproducibles antes de tocar producción.


Corte de trabajo interno 1531 (NO APLICADO): cancelacion en fronteras persistentes; PASS focalizadas y race de cuatro paquetes; acceptance 1396 pendiente. Base acumulativa diferencial desde 1471. Dependencias offline Go 1.23.2 en ZIP separado.
