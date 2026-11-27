# Implementación 26 — continuidad 3030–3034


## Corte 3034 — PX1.3/PX6.1, iteraciones 3030–3034 (base aplicada 3020)

- **3030 / PX6.1:** el manifiesto ahora inventaría todos los archivos de la carpeta de aceptación, no solo etapas preseleccionadas. Así, archivos de evidencia añadidos o eliminados invalidan la atestación. El propio manifiesto se excluye para evitar autorreferencia.
- **3031 / PX6.1:** los archivos se abren con `O_NOFOLLOW`, se comprueban mediante `fstat` y se calculan sus SHA-256 por streaming; se rechazan symlinks y entradas especiales fuera de las etapas obligatorias.
- **3032 / PX6.1:** se rechaza un marcador `acceptance.pass` cuyo contenido no comience con la firma textual emitida por el ejecutor 1576. Esto no sustituye la verificación de etapas ni certifica los 46 contratos.
- **3033 / PX1.3:** el comparador histórico valida también las rutas y tipos de entradas de directorio de los ZIP, evitando que nombres como `cmd/../` queden ignorados.
- **3034 / regresiones y cierre documental:** se extendieron los tests adversariales para evidencia adicional, symlink fuera de etapas y directorios ZIP ambiguos. Se corrigió el fixture del test para el inventario completo. Tests 2904, 3022, 1580 y 1581 PASS; compilación Python y sintaxis Bash PASS.
- **Límites:** no se ejecutó aceptación integral Go normal/race ni EVM real. PX1.3 sigue sin certificar sin snapshots originales completos; PX6.1 sigue sin certificar sin ejecución integral. Certificaciones E2E formales 0/46. Estimación global histórica 82% / pendiente 18%; X.5 sin porcentaje verificable actualizado.
- **Entrega:** incremental acumulativo 3021–3034 sobre corte 3020. No aplicar todavía; continuar cerrando bloques.
