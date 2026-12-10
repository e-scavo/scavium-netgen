# SCAVIUM Faucet — Implementación 26 / protocolo 6564.1
Fecha: 2026-12-10. Base única: ZIP completo efectivamente aplicado por operador, corte 6564.

## Reglas obligatorias
- Mantener Implementación 26 / PhaseX y numeración incremental independiente de Wallet.
- Fuente de verdad: ZIP completo del operador; no reconstruir desde parches históricos ignorando sus bytes reales.
- Entregas parciales acumulativas: exclusivamente ficheros nuevos o intervenidos, con preimágenes y SHA256.
- Go: gofmt e imports finales antes de sellar manifiesto; verificar contenido tal como el operador lo usa.
- **Parámetros operativos NO se cambian en scripts sellados.** Utilizar variables de entorno para timeouts y pasadas:
  `GO_TEST_TIMEOUT=180s` por defecto, `GO_TEST_TIMEOUT=240s` si hace falta; `FOCUSED_PASSES=2`.
- El runner correcto desde 6564.1 es `scripts/check-impl26-functional-6564-1.sh`.
- Verificar antes de entregar: extracción LIMPIA del ZIP completo del operador, superposición del incremental, tests Python e integridad en dos pasadas, SHA históricos y alteraciones.
- No usar `os.link` ni hardlinks, incluyendo /tmp y otros dispositivos; usar copias byte-a-byte independientes.
- No regenerar/manipular manifiestos históricos; reconstruir preimágenes exactas en sombra independiente.
- Mantener prioridad de cierre funcional, no hardening secundario; ejecutar tests Go focales, suites integrales a criterio del operador.
- Mantener instrucciones de despliegue TESTNET separadas: **no ejecutar transferencias, depósitos, activaciones, reclamos ni despliegue remoto en correctivos DEV**.

## Corrección 6564.1
Fallo de verificación NO es EXDEV: runner de operador cambió exactamente tres `-timeout=120s` por `-timeout=180s`.
Otros 23 hashes 6564 y código productivo Go coinciden con el corte 6564.
La versión del operador queda reconocida explícitamente por SHA256 y validación de transformación exacta.
El corte histórico 6564 original se reconstruye con sus bytes originales archivados.
`verify_impl26_delivery_6564.py` delega a 6564.1 solo cuando existe manifiesto 6564.1.
Tests verifican comportamiento anterior, SHA actuales, prohibición de hardlinks y cambios maliciosos.
