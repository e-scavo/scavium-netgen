# Implementación 26 — continuidad 3040–3042

**Base aplicada:** 3020. **Acumulativo no aplicado:** 3021–3042. **Próxima iteración:** 3043.

- **3040 / PX6.1:** el manifiesto rechaza cambios en `scope` y exige tipos precisos para archivos de ledger, JSONL normal/race y marcador PASS, así como directorios de etapas transversal, multiproceso y owner. Pruebas adversariales de suplantación de archivo/directorio y scope: PASS.
- **3041 / PX6.1:** el ejecutor 1576 ahora instala limpieza `EXIT` tras adquirir el lock. Un error posterior a escribir `acceptance.pass`, incluida la publicación de la atestación, revoca tanto marcador como manifiesto. Regresión de fallo simulado de publicación: PASS.
- **3042 / PX6.1:** ampliación de la regresión para simular fallo en la verificación *después* de publicar; limpieza comprobada. Regresiones focalizadas 1581, 3022, 2904, 1580: PASS. `bash -n`, `py_compile` y CRC del ZIP: PASS.

**Límites:** ninguna suite Go normal/race integral ni blockchain EVM real ejecutada; PX1.3 requiere snapshots originales; 0/46 certificaciones E2E. La atestación offline no prueba que el contenido semántico de cada etapa sea correcto por sí mismo. Avance histórico 82 % / 18 %; X.5 sin porcentaje actualizado respaldado.

**Pendientes:** cerrar PX1.3 con snapshots auténticos, completar PX1.1/PX1.2, certificar PX6.1 con aceptación integral normal/race, crash SQLite Commit, recuperación multiproceso RPC/journal/ACK, finality/reorg EVM y 46 contratos E2E.

**Aplicación:** NO APLICAR AÚN. Continuar iterando desde 3043, acumulando desde 3020.
