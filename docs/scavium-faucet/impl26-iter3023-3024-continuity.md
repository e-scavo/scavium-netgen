# SCAVIUM Faucet Impl26 — continuidad 3023–3024


## Corte 3024 — endurecimiento PX6.1 (acumulado 3021–3024, base 3020)

- **3023:** la auditoría adversarial detectó que `acceptance.pass` era requisito de presencia pero no estaba incluido en los hashes del manifiesto; se incorporó al inventario obligatorio y se corrigió el orden de publicación (primero PASS, después manifiesto). Una alteración posterior del marcador ahora invalida la verificación. Se detectó también que los symlinks anidados podían omitirse silenciosamente en el recorrido de evidencia; se sustituyó por recorrido explícito sin seguir enlaces y con rechazo de enlaces a cualquier profundidad, incluidos directorios. Se rechazan archivos no regulares en las etapas.
- **3024:** pruebas adversariales extendidas: mutación de `acceptance.pass`, symlink de directorio anidado, además de los casos 3022; PASS. Regresiones `verify-impl26-iter1581-full-acceptance-gate-test.py` PASS y `verify-impl26-iter1580-acceptance-snapshot-test.py` PASS; `bash -n` y compilación Python PASS.
- **Alcance:** protección de evidencias offline de PX6.1, no certificación EVM real, no ejecución integral normal/race, ni cierre PX1.3. Los 46 E2E siguen sin certificarse. Estimación histórica 82%/18%, sin recálculo; no aplicar todavía.
- **Próxima tarea:** robustecer la invariancia de snapshots históricos PX1.3 con baseline reproducible y pruebas negativas; después consolidar aceptación integral PX6.1 sin elevar resultados parciales a certificación.
