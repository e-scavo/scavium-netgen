# Implementación 26 — continuidad 3043–3045

**Base aplicada:** 3020. **Acumulativo no aplicado:** 3021–3045. **Próxima iteración:** 3046.

- **3043 / PX6.1:** el verificador rechaza objetos JSON con claves repetidas, incluidas claves anidadas; evita interpretaciones ambiguas de scope, source_sha256 e inventarios.
- **3044 / PX6.1:** validación explícita de tipos, formatos SHA-256, rutas relativas seguras y ausencia de directorios duplicados en el manifiesto.
- **3045 / PX6.1:** regresiones adversariales y cruzadas ejecutadas: attestation 3022, runner 1581, PX1.3 2904, snapshot 1580: PASS. Compilación Python y sintaxis Bash: PASS. No se ejecutó la suite Go integral.

**Límites:** el contenido semántico de las evidencias no está certificado por estos cambios. PX1.3 requiere snapshots históricos auténticos; PX6.1 requiere aceptación normal/race real; SQLite crash/Commit, recuperación multiproceso y finality/reorg EVM real siguen pendientes. 0/46 certificaciones E2E. Avance histórico 82 % / 18 %; X.5 sin cifra nueva verificable.

**Aplicación:** NO APLICAR AÚN. Continuar desde 3046 sobre acumulativo 3021–3045.
