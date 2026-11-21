# PhaseX impl26 — iter1466–1468: endurecimiento de evidencia X.7

## Alcance

Se fortalece el validador de los 12 testigos offline ya mapeados, sin promover
ningún contrato a certificación integral. Antes se aceptaba cualquier `Package`
que terminara en el sufijo esperado, lo que permitía atribuir un transcript de
otro módulo al paquete autorizado. También podían incluirse pruebas adicionales
no seleccionadas sin invalidar la evidencia.

El validador exige ahora la identidad exacta del paquete Go, el conjunto
seleccionado de pruebas, ciclos `run`/`pass` únicos y ordenados y ausencia de
subtests, pruebas inesperadas y acciones `skip`/`fail`. Se mantiene compatibilidad
con el test histórico 1465 que sintetiza únicamente el `pass` de paquete.

## Verificación

```sh
python3 scripts/verify-impl26-iter1462-contract-evidence-test.py
python3 scripts/verify-impl26-iter1465-crosspackage-evidence-test.py
python3 scripts/verify-impl26-iter1466-evidence-hardening-test.py
```

## Limitaciones de la entrega

El ZIP 1465 recibido es **parcial**, sin `go.mod`, sin la matriz de aceptación
original y sin el árbol completo del proyecto. No se pueden ejecutar pruebas Go,
la generación real de evidencia de los 46 contratos, ni el acceptance integral
con este archivo aislado. El parche se debe aplicar sobre el repositorio
completo que ya incorpora el 1465 y allí ejecutar las suites generales.

Estado: 12/46 testigos offline mapeados; 0/46 certificaciones finales.
No se declara aumento del porcentaje global sin aceptación integral.
