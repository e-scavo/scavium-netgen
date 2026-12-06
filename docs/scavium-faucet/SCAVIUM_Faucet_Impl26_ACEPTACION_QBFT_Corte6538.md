# PX6.1 — Observación dual QBFT — Corte 6538

El verificador `scripts/accept-impl26-px61-qbft-6500.py` mantiene sus comprobaciones de cadena ID 1987374788, ancla 8980223, recibo exitoso de pago histórico, transacción nativa de 1 SCAV con destinatario fijado, hash de bloque común, génesis y conjuntos de validadores coincidentes en dos RPC.

**6536 añade una segunda lectura al final de la ventana** de los bloques canónicos histórico y común en **ambos RPC**. Una observación que cambie entre lecturas es rechazada. Reporta `common_head_hash`, `genesis_hash` y `canonical_recheck=PASS` exclusivamente tras concordancia real del intervalo; no se reclama 'finalidad' por ello.

Las pruebas sintéticas con dos nodos JSON-RPC `127.0.0.1` incluyen un nodo que cambia el hash de bloque durante la consulta; ese caso falla. Los métodos permanecen en la lista de lectura explícita (no hay `eth_sendRawTransaction`). Ningún RPC real fue contactado durante este corte.

Para aceptación real faltan **dos RPC operados por organizaciones o custodios demostrablemente distintos**, fuentes y procedencia verificable, evidencia de consulta real y un criterio formal/documentado de finalidad QBFT. Etiquetas diferentes y hosts distintos no bastan. El JSON de `--evidence-file` no contiene URLs, pero debe custodiarse como archivo privado.

**No declarar PX6.1 cerrado por pruebas sintéticas, confirmaciones, bloques coincidentes o `canonical_recheck=PASS`.**
