# PhaseX / impl26 / iter835 — reconciliacion de expectativas de observaciones

Base: ZIP completo 827 + incremental acumulativo 834 (sin aplicar en el entorno del usuario).

## Auditoria incremental

1. Se cotejo la asercion interna del test 832 (tres intentos ambiguos producen una observacion durable cada uno) con su asercion final, que todavia exigia una unica observacion. Las dos condiciones eran incompatibles; el test fallaria incluso si el codigo productivo cumpliera el contrato descrito en iter834.
2. Se corrigio la asercion final para exigir tres observaciones tras los tres intentos ambiguos, preservando los chequeos por intento de estado pendiente, ausencia de prueba de confirmacion y ausencia de rebroadcast.
3. Se inspeccionaron los tests 828, 829, 830 y 831 para distinguir casos de una sola inspeccion (una observacion esperada) del caso repetido 832 (tres observaciones esperadas). No se modificaron las expectativas de los primeros.
4. Se intento ejecutar el test dirigido con GOTOOLCHAIN=local; el Go 1.23.2 disponible rechazo go.mod (requiere Go >= 1.24). No se afirma PASS funcional.

## Pendiente antes de aplicar

Ejecutar con Go >=1.24 el test dirigido 832 y toda la matriz 828-835, seguido de las suites normal y race. Corregir cualquier fallo observado. Mantener validacion operativa en cadena controlada como etapa posterior. No se ha modificado codigo productivo.

Estimaciones historicas sin cambio: PhaseX 82%, X.5 97%; el resto de porcentajes por X.* son orientativos, no medidos.
