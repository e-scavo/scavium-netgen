# SCAVIUM Faucet — Implementación 26 / PhaseX — Entrega 6567

Fecha: 2026-12-11. Un único ZIP incremental acumulativo de archivos nuevos/intervenidos, con prefijo `scavium-netgen/`, para aplicar sobre base completa 6566 SHA `270cba01c40a83d2f2aaf54a4f74ea670580500da91d027d779320509767068d`.

## Resumen

Política explícita CAPTCHA o API firmada, anterior por defecto; proof criptográfica antes de la excepción y consumo+claim atómicos. Config pública aditiva y contrato específico Wallet Desktop/Android. Web conserva CAPTCHA. Guardias IP/global compartidas de emisión de challenges. Sin contratos financieros nuevos, migraciones SQLite, dependencias o cambios en Go module.

## Aplicar en DEV

Conservar el ZIP 6566 y partir de un árbol de trabajo conocido. Crear rama desde la rama vigente de Implementación26; no se presupone que main sea más reciente:

```bash
cd ~/scavium/scavium-netgen
git status --short
git switch -c impl26-6567-signed-admission
cd ~/scavium
unzip -o /RUTA/scavium-netgen-phaseX.impl26.iter6567.incremental.zip
cd scavium-netgen
set -o pipefail
(
  set -e
  GO_TEST_TIMEOUT=180s bash scripts/check-impl26-functional-6567.sh
  python3 scripts/impl26/verify_impl26_delivery_6567.py --check-cut-6567
) 2>&1 | tee /tmp/scavium-impl26-6567-dev.log
resultado=${PIPESTATUS[0]}
printf 'Resultado final: %s\n' "$resultado"
```

No editar scripts sellados para cambiar tiempos: `GO_TEST_TIMEOUT=240s` es válido si el entorno lo necesita. Runner por defecto 2 pasadas, con selecciones focales separadas por riesgo. Incluye compilación Faucet sin despliegue y guardia de canonicalidad, no suite integral. `make clean && make build` sigue siendo una compilación adicional opcional local del operador.

Después del PASS, registrar exactamente los archivos del manifiesto:

```bash
cd ~/scavium/scavium-netgen
python3 - <<'PYFILES'
import subprocess
from scripts.impl26 import verify_impl26_delivery_6567 as v
v.verify(v.ROOT)
subprocess.run(['git', 'add', '--', *sorted(v.REQUIRED | {v.MANIFEST})], check=True)
PYFILES
git diff --cached --stat
git commit -m "impl26 6567 signed claim admission with CAPTCHA default"
```

El commit/merge del repositorio del operador no se realiza desde esta entrega. No hacer `git add .` sobre un árbol con otros cambios no relacionados. La base ZIP aplicada sigue siendo la referencia de bytes del corte.

## Evidencias

- `SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6567.log`: ciclos focales previos al sellado.
- Log externo `scavium-netgen-impl26-6567-clean-validation.log`: aplicación limpia del ZIP sobre 6566, dos pasadas del runner, negativos SHA/copias y compilación final.
- `SCAVIUM_Faucet_Impl26_SHA256_Corte6567.txt`, `...CAMBIOS_Corte6567.json`, preimágenes y verificador: exactitud, auditoría append-only y cadena 6566.
- `...AUDITORIA_ADMISION_Corte6567.md`, `...WALLET_CLAIM_ADMISSION_Corte6567.md` y `...X5_Corte6567.md`: análisis, contrato y pendientes reales.

Go 1.23.2 y módulos offline del proyecto; formato/imports terminado antes de generar hashes. Verificadores usan copias, nunca hardlinks; la prueba entre filesystems cubre todo el árbol requerido y reconstrucciones históricas.

## Siguiente etapa

Validación del operador; posteriormente despliegue Phase30 y configuración TESTNET bajo autorización, manteniendo proveedor CAPTCHA. Después integrar/aceptar Wallet Desktop/Android. No hay comandos de ejecución de reclamos, depósitos ni activación en este paquete. Atestación nativa y CAPTCHA mediante navegador externo permanecen diferidos.
