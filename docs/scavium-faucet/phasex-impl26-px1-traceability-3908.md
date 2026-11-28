# Implementación 26 — PX1.1/PX1.2/PX1.3: contrato original y trazabilidad (iter3908–3910)

**Fuente normativa del alcance:** `phasex-extensions-roadmap.md` y matriz histórica `phasex-impl26-iter1227-1229-crossphase-acceptance-matrix.md`. No reinterpretar PX1.3 como soak de leases: esa prueba pertenece a la aceptación operativa de recuperación, no al contrato original de PhaseX.1.

| Requisito | Contrato original | Evidencia verificable | Estado |
|---|---|---|---|
| PX1.1 | Roadmap PhaseX definido | Archivo de roadmap con propósito, límites e invariantes | Evidencia estática PASS; aceptación formal pendiente |
| PX1.2 | Alcances X.1–X.7 documentados | Siete secciones `## PhaseX.N` presentes | Evidencia estática PASS; aceptación formal pendiente |
| PX1.3 | PhaseX.1 no introdujo cambios runtime | Declaración explícita en roadmap y matriz histórica impl25 | Declaración documental PASS; **comparación de commit/baseline original pendiente** |

## Reproducción

`python3 scripts/verify-impl26-px1-doc-contract.py` imprime JSON de cada criterio; código 0 indica que las afirmaciones documentales comprobables están presentes. El JSON **no** convierte el punto histórico PX1.3 en certificado de ausencia de cambios runtime: eso requiere comparar los commits de introducción de PhaseX.1 con la base inmediatamente anterior.

## Separación de pendientes

- **PX1.1/PX1.2:** revisión/acta de aceptación documental; ya existe evidencia estática reproducible, no hace falta una prueba EVM para estos contratos.
- **PX1.3:** localizar revisión histórica y demostrar diff sin cambios runtime en la incorporación inicial de X.1; si no se conserva esa revisión, registrar limitación de evidencia y aceptación explícita.
- **Leases prolongados:** mantener como pendiente operacional de reconciliación/recuperación (PX6.1/X.5 según el escenario), sin asignarlo a PX1.3.
- **X.5:** criterios originales PX5.1–PX5.5 (owner APIs, prueba wallet, propiedad, auditoría durable, transacciones) y aceptación E2E adicional de pago/recovery; no mezclar el denominador histórico de cinco requisitos con todos los escenarios posteriores sin definir pesos.

Global 82% estimado sin actualización; X.5 no medido; base aplicada 3616. SQLite integral y race general diferidos por acuerdo. No aplicar todavía.
