# PhaseX impl26 — Iteraciones 1602–1604

## 1602: cronología de la atestación Go

El atestador offline rechaza eventos Go JSON posteriores al PASS terminal de paquete, o pruebas iniciadas antes de RUN del paquete. El ciclo individual RUN/PASS y los subtests siguen sujetos a validación. Regresión adversarial: `python3 scripts/verify-impl26-iter1602-json-chronology-test.py`.

## 1603: registro HTTP firmado

`TestWalletRegistrationHTTP1603` crea desafío de Wallet, firma con clave de prueba, envía el registro a la ruta pública real y comprueba aceptación HTTP 202; la repetición del desafío se rechaza con HTTP 400. No se sustituye la validación del servicio por una simulación del endpoint.

## 1604: barreras HTTP

`TestWalletRegistrationHTTPGuards1604` verifica método GET rechazado (405), origen no autorizado (403) y Content-Type no JSON (415). Se incorporan ambos tests al testigo individual PX4.1.

## Alcance y pendientes

27/46 contratos con testigo offline individual; 19/46 sin testigo. 0/46 certificados de extremo a extremo. Tests de httpapi y worker normales y race PASS en esta pasada. No se afirma aceptación integral, EVM real, browser Wallet, ni validación multiproceso.
