# Iter2513–2515 — cruce normativo de los 46 contratos PhaseX

Fuente normativa exacta: `phasex-impl26-iter1227-1229-crossphase-acceptance-matrix.md`.
Fuente de testigos: `scripts/verify-impl26-iter1461-contract-evidence.py`.

Se ejecutó `python3 scripts/verify-impl26-iter2513-contract-crosswalk.py --output docs/scavium-faucet/phasex-impl26-iter2513-contract-crosswalk.json`.
Resultado: 46 criterios normativos, 42 asociaciones explícitas a pruebas Go presentes en el repositorio, 4 sin asociación en el ejecutor histórico: PX1.1, PX1.2, PX1.3, PX6.1. El cruce estático **no ejecuta** esas 42 pruebas, ni las certifica.

Se ejecutó `python3 scripts/verify-impl26-iter2514-contract-crosswalk-test.py`: PASS. Rechaza IDs desconocidos, mapeos duplicados, pruebas inexistentes y paquetes ausentes. La prueba del documento histórico `verify-impl26-iter1956-phasex1-documentation.py` distingue PX1.1/PX1.2 (evidencia estructural offline) de PX1.3 (revisión histórica pendiente) y PX6.1 (aceptación ejecutada pendiente); su prueba adversarial 1957 pasó.

**Estado contractual: 0/46 formalmente certificados.** La estructura de los documentos PX1.1/PX1.2 no implica validación semántica ni revisión de ausencia de cambios de runtime. Los cuatro faltantes siguen sin testigo en el ejecutor 1461, aunque 1956 aporte evidencia documental parcial de dos.

Próximos hitos: integrar testigos PX1.1/PX1.2 en un ejecutor diferenciado de documentación; establecer baseline histórico verificable para PX1.3; ejecutar acceptance completa con evidencia JSON para PX6.1; continuar crash/commit y fencing; ejecutar pruebas EVM/Wallet reales solo al finalizar implementaciones y con autorización.
