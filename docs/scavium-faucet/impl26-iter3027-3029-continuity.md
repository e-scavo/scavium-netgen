# Implementación 26 — iteraciones 3027–3029 (base aplicada 3020)

## 3027 — PX1.3, lectura de snapshots históricos
- El comparador 2903 rechaza un directorio raíz simbólico y entradas no regulares del árbol (incluidos FIFO), además de los enlaces internos previamente cubiertos.
- La lectura de cada archivo usa `O_NOFOLLOW` y `fstat` para rechazar una sustitución por enlace o entrada especial entre el inventario y la apertura; calcula SHA-256 por streaming.
- Se rechazan nombres ZIP con separador Windows (`\`) o segmentos vacíos/`.`/`..`, para evitar rutas ambiguas en comparaciones entre plataformas.

## 3028 — PX6.1, manifiesto de aceptación
- `verify` rechaza manifiestos simbólicos o no regulares, también si la sustitución ocurre durante la apertura (`O_NOFOLLOW` + `fstat`).
- Se preserva el esquema y los hashes existentes; no se convierte la aceptación offline en certificación EVM real.

## 3029 — pruebas adversariales y cierre documental
- Ampliados los tests 2904 con raíz simbólica, FIFO y ruta ZIP Windows; ampliados los tests 3022 con manifiesto simbólico y JSON corrupto.
- Pruebas focalizadas: tests 2904, 3022, 1580 y 1581 PASS; sintaxis Python y Bash PASS.
- No se ejecutaron tests Go integrales ni race ni EVM real. PX1.3 continúa **sin certificar**: se requieren los snapshots históricos completos originales de antes/después de PhaseX.1, no el delta 3021–3029.
- PX6.1 continúa **sin certificar** hasta ejecución integral normal/race y revisión de evidencias; 0/46 E2E formales certificados.
- Porcentajes históricos: global 82% / pendiente 18%; avance X.5 no recalculado sin matriz de evidencia.
- No aplicar todavía: el incremental 3021–3029 es acumulativo desde 3020, pendiente cierre funcional amplio.
