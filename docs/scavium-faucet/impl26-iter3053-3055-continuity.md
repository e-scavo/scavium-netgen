# Implementación 26 — continuidad 3053–3055

**Base aplicada:** 3020. **Incremental acumulativo NO aplicado:** 3021–3055. **Próxima iteración:** 3056.

- **3053 / PX6.1:** se reemplazó la allowlist de extensiones del fingerprint por inventario de todos los archivos regulares fuente, excluyendo únicamente árboles conocidos de resultados y cachés. Evita reutilizar una aceptación tras cambiar assets con extensiones desconocidas.
- **3054 / PX6.1:** se limitó la exclusión de `logs` y otros resultados a la raíz, de modo que recursos homónimos anidados dentro de `cmd/` sí invalidan el fingerprint. Se añadieron regresiones para extensiones desconocidas, directorios de resultados y archivos ocultos relevantes.
- **3055 / validación:** PASS: pruebas Python 3049, 1580, 3047, 1581, 3022 y 2904. Validaciones de sintaxis y ZIP verificadas. No se ejecutó `go test ./...`, `go test -race ./...` ni EVM real.

**Limitaciones:** la exclusión explícita de directorios de runtime puede requerir revisión si cambian las ubicaciones de salida. No se certificó la semántica de las evidencias ni los 46 contratos E2E. PX1.3 necesita snapshots históricos auténticos; PX6.1 requiere aceptación normal/race; siguen pendientes crash/Commit, multiproceso y EVM real.

**Estimación histórica:** 82 % global implementado / 18 % pendiente, sin recalibración; X.5 sin porcentaje nuevo verificable. **NO APLICAR TODAVÍA.**
