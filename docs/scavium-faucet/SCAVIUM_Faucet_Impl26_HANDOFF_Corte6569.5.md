# SCAVIUM Faucet — Implementación 26 — Handoff técnico — 6569.5

## Qué recibe el operador

Un único incremental acumulativo sobre el ZIP completo 6569.4. Reúne las correcciones y la información de continuidad; no necesita aplicar el ZIP documental anterior. La nueva aceptación se efectúa en DEV, sin despliegue.

La fuente inicial se verificó con el verificador 6569.4: 28 archivos, cadena y prefijo históricos PASS. Su SHA 256 es `b5139234b857f106670bb11417318d8dab5e35ad9f3ac258dd4746d67d2a80c9`.

## Cierre de la limpieza

De los 127 diagnósticos únicos combinados,19 se corrigen y 108 se clasifican como entradas deliberadas para pruebas negativas. Se conservan esas 108 advertencias crudas; no se afirma salida cero de Staticcheck. Los 53 archivos señalados por gofmt quedan corregidos y la lectura de los 2710 Go actuales no encuentra pendientes de formato.

La revisión semántica cubre 69 archivos: 53 de formato con AST equivalente y 16 con transformaciones puntuales. Los bytes Unicode son idénticos en ejecución; Fatalf mantiene sus argumentos; constantesHTTP mantienen 403/405; se retiran auxiliares realmente no usados y comprobaciones redundantes.

Las 108 ubicaciones revisadas están en 66 archivos y 71 tests. El inventario fija 168 archivos fuente, sus hashes y fragmentos de guardas productivas. También registra límites de aserciones genéricas: rechazo observado y causa aislada no son afirmaciones equivalentes. No se eliminan escenarios negativos para reducir el contador.

## Validación

Dos pasadas focales locales: **95 principales +50 subpruebas por pasada**, sin fallos u omisiones. Los tests con procesos siguen ejecutando los hijos reales y sus escenarios de crash/recuperación. Los casos sin cambios semánticos de formato se comprobaron por AST y compilación/vet, sin ampliar innecesariamente la selección.

El runner compila una vez por paquete y ejecuta cada principal con todos sus subtests en proceso independiente, sin caché de resultados. Defaults nuevos 600s por prueba y 600s por compilación. Se preserva el rechazo de selección vacía, prueba faltante/extra, FAIL, SKIP e inventario incompleto.

El clasificador tiene 34 pruebas Python focalizadas con fixtures sintéticos identificados como tales. Prueba que se rechacen una ubicación nueva, regla adicional, fuente modificada, nil reemplazado, omisión, duplicado indebido y reporte malformado. Los informes reales 6569.4 son rechazados sobre 6569.5: contienen los avisos ya corregidos y seis posiciones previas desplazadas por gofmt. Los archivos originales del usuario permanecen intactos.

El verificador de entrega agrega siete pruebas de integridad del corte y replay completo del predecessor. El log externo del ZIP final registra su ejecución exacta tras aplicar el paquete a otra extracción de 6569.4.

La toolchain local es Go 1.23.2. La aceptación del operador se mantiene en Go 1.24.13. Staticcheck 2025.1.1 y gopls v0.19.0 no se ejecutaron localmente; no se confunde una comparación sintética del parser con una corrida real de esas herramientas.

## Inventarios y archivos principales

| Ruta | Función |
|---|---|
| scripts/impl26/warnings_inventory_6569_5.json | Clasificación completa, posiciones, guardas, hashes y correcciones |
| scripts/impl26/verify_warnings_6569_5.py | Comprobación de fuente y reportes opcionales |
| scripts/impl26/focused_go_selection_6569_5.json |95 nombres exactos, fijados por hash en el runner |
| scripts/check-impl26-functional-6569.5.sh | Validación focal completa del corte |
| scripts/impl26/verify_impl26_delivery_6569_5.py | Integridad actual y reconstrucción histórica obligatoria |
| docs/scavium-faucet/historical-cuts/6569.5/ | Preimágenes exactas |
| SCAVIUM_Faucet_Impl26_AST_REVIEW_Corte6569.5.json | Resultado independiente de comparación semántica |

El prefijo de auditoría 6569.4 conserva 2794372 bytes y SHA 256 `69bbeff72378a7fa9ee9374906bd72e95a0167b22d60e533bf8b96a84d34f6a5`. El manifiesto anterior conserva SHA 256 `64becd7578e03da31b1486871fb92ed818faa6be1ded353c066004b739410f84`. Se reconstruye la historia con copias, sin hardlinks ni nuevos valores aceptados en runtime.

## Cronología de integración preservada

| Corte | Aporte |
|---|---|
|6559 | Correcciones del flujo proof/campañas y aceptación inicial de integración |
|6560 | Diagnósticos sanitizados de almacenamiento |
|6561 | Reserva atómica de proof para evitar la promoción SQLite lectura→escritura |
|6562 | Ledger financiero, financiación owner, depósitos y reservas token/gas |
|6563 | Diagnósticos e inspector financiero de solo lectura |
|6564 | deposit_policy y compatibilidad pública por par token/campaña |
|6565 | Identidad canónica publicada por RPC y guard de arquitectura |
|6566 | Consulta firmada de depósitos por hash |
|6567 | Admisión wallet_proof y reservas/consumo atómico con políticas |
|6568 | ACK ERC 20, gas real terminal, recuperación HTTP y conciliación contable |
|6568.1 | Fixtures durables y presupuestos individuales de pruebas |
|6569 | Catálogos de descubrimiento y autoservicio/publicación owner |
|6569.1 | Carrera de reloj de Allow y runner |
|6569.2 | Presupuesto de compilación y progreso |
|6569.3 | Correcciones estáticas selectivas |
|6569.4 | Retirada auditada de 15 declaraciones productivas sin uso |
|6569.5 | Correcciones restantes, clasificación nil, formato y validación acumulativa |

## Operación: no volver a trabajo ya aceptado

Último TESTNET confirmado en el chat anterior: 6569.2 activo. APPLY histórico, replay idempotente y POST-APPLY PASS. Los documentos sellados redactados antes de esa confirmación no redefinen el estado actual como pendiente.

Piloto sctest1/sctest1-pilot-1: 2 SCTEST1 acreditados,1 distribuido,1 disponible. Gas contable 600000000 acreditado,51527000 consumido,548473000 disponible y 248473000 de reserva liberada. Autoapprove=true confirmado; SCTEST1 existente es legacy distribuible. La nueva publicación provisional sigue requiriendo su aceptación con un registro nuevo autorizado; publicar no habilita distribución.

La limpieza no consume fondos, no envía claims, no repite APPLY y no despliega. Los resúmenes recuperados de Wallet siguen como evidencia histórica de coordinación; no se revisó un ZIP nuevo de Wallet en este corte.

## Seguimiento

Implementación del inventario de limpieza cerrada. Pendiente aplicar/aceptar 6569.5 en DEV y medir de nuevo los analizadores fijados. La referencia global histórica X.5 permanece 82%/18%; el cierre de advertencias se informa por cantidades propias, sin inventar avance funcional.
