# Implementación 26 — continuidad 3035–3039


## Corte 3039 — PX6.1, iteraciones 3035–3039 (base aplicada 3020)

- **3035:** el marcador `acceptance.pass` debe coincidir exactamente con la ruta de la ejecución que se atesta. Se rechaza la reutilización de un marcador de otra ejecución.
- **3036:** el manifiesto incorpora el inventario de directorios de evidencia, incluso vacíos; agregar o quitar directorios después de publicar invalida la verificación.
- **3037:** lectura acotada del marcador mediante descriptor con `O_NOFOLLOW` y `fstat`, rechazo de bytes sobrantes y entradas no regulares.
- **3038:** validación estricta del conjunto de campos del manifiesto para impedir atributos de certificación ajenos al esquema; pruebas adversariales ampliadas.
- **3039:** regresiones focalizadas PASS: test adversarial 3022, comparador histórico 2904, snapshot 1580, gate de aceptación 1581, `py_compile` y `bash -n`. Sin ejecución integral Go/race ni EVM real.
- **Límites:** PX1.3 sigue sin los dos snapshots históricos originales; PX6.1 no certificado hasta ejecución integral normal/race; E2E formal 0/46. Avance global 82% histórico, pendiente 18%; X.5 no recalculado por falta de matriz verificable.
- **Entrega:** incremental acumulativo 3021–3039 sobre base aplicada 3020. No aplicar todavía.
