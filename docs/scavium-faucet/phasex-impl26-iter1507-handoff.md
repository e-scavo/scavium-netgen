# Continuidad impl26 — acumulativo 1502

Base de aplicación futura: repositorio completo **1471**, no 1498. El diferencial acumulativo 1502 incluye los cambios 1472–1502. No aplicar hasta que el usuario solicite el corte.

## Entorno Go 1.23.2 y dependencias offline del proyecto

Buscar `scavium-go123-dependencies-impl26-v2.zip` en Fuentes compartidas y verificar acceso real a sus bytes. Contiene 166 módulos y metadatos históricos `.mod`. Restaurar un proxy local de módulos y poblar caché; después probar con `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`, `GOTOOLCHAIN=local` y Go 1.23.2. Si el ZIP no es accesible, pedir adjuntarlo. No actualizar go.mod/go.sum ni empaquetar dependencias en el incremental.

## Corte y verificaciones

- 1471: aceptación integral offline 1396 PASS reportada por usuario.
- 1472–1479: 20 testigos offline mapeados; 0 contratos certificados.
- 1480–1495: defensas IP y CORS con pruebas focalizadas.
- 1496–1498: progreso de paginación y cancelación entre páginas.
- 1499–1502: límites de página y cancelación del snapshot; Go faucet + race PASS local.
- Aceptación integral 1396 sobre 1502: PENDIENTE. No presentar 1471 como aceptación del acumulativo.
- Global histórico: 82% estimado; 18% pendiente, sin nueva medición verificable. 26 contratos sin testigo individual, 46 sin certificación integral.

Mantener todas las reglas previas de iteración interna acumulativa, auditoría estática, contratos, no romper comportamientos probados, ZIP diferencial sólo de archivos intervenidos/nuevos, e informar PASS/FAIL/PENDIENTE por separado. Próximo objetivo: flujos de persistencia/recuperación y evidencia EVM real o controlada.

## Continuidad 1503-1507 (adicional a las instrucciones anteriores)

Base de aplicacion: repositorio acumulativo 1471. El ZIP diferencial acumulativo 1507 incluye todos los archivos intervenidos desde 1472. No aplicar todavia: el usuario solicita acumular mas hitos antes de la aplicacion. Nuevas defensas productivas: overflow y cancelacion en historial persistente (legacy y paginado). PASS focalizado `go test` faucet y `go test -race` faucet/httpapi/iputil/abuse, Go 1.23.2 offline. Aceptacion 1396 completa sobre 1507 pendiente. Mantener la seccion 'Entorno Go 1.23.2 y dependencias offline del proyecto' y el ZIP de 166 modulos separado. Progreso historico 82% (no recalcado), 20/46 testigos offline, 0/46 certificados.


Corte de trabajo interno 1531 (NO APLICADO): cancelacion en fronteras persistentes; PASS focalizadas y race de cuatro paquetes; acceptance 1396 pendiente. Base acumulativa diferencial desde 1471. Dependencias offline Go 1.23.2 en ZIP separado.
