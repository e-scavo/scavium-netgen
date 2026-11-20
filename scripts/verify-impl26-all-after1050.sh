
#!/usr/bin/env bash
set -uo pipefail

# SCAVIUM Faucet - Impl26
# Ejecuta scripts de iteraciones > 1050 en orden numerico.

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SCRIPTS="$ROOT/scripts"
LOG_DIR="$ROOT/logs/impl26-verification"

mkdir -p "$LOG_DIR"

STAMP="$(date +%Y%m%d-%H%M%S)"
LOG="$LOG_DIR/verify-after1050-$STAMP.log"

PASS=0
FAIL=0
SKIP=0
TOTAL=0

cd "$ROOT" || exit 1

echo "========================================"
echo "SCAVIUM Faucet - Impl26"
echo "Verificacion de iteraciones > 1050"
echo "========================================"
echo "Root: $ROOT"
echo "Log:  $LOG"
echo

# Descubrir scripts, extraer iteracion y ordenar numericamente.
mapfile -d '' FILES < <(
    find "$SCRIPTS" -maxdepth 1 -type f \
        \( -name '*.sh' -o -name '*.py' -o -name '*.js' \) \
        -print0 |
    while IFS= read -r -d '' file; do
        name="${file##*/}"

        if [[ "$name" =~ iter([0-9]+) ]]; then
            iter=$((10#${BASH_REMATCH[1]}))

            if (( iter > 1050 )); then
                printf '%010d\t%s\0' "$iter" "$file"
            fi
        fi
    done |
    sort -z -t $'\t' -k1,1n -k2,2 |
    cut -z -f2-
)

echo "Scripts encontrados: ${#FILES[@]}"
echo

if (( ${#FILES[@]} == 0 )); then
    echo "No se encontraron scripts."
    exit 1
fi

for file in "${FILES[@]}"; do
    name="${file##*/}"
    TOTAL=$((TOTAL + 1))

    echo "========================================"
    echo "[$TOTAL/${#FILES[@]}] $name"
    echo "========================================"

    case "$file" in
        *.sh)
            cmd=(bash "$file")
            ;;
        *.py)
            cmd=(python3 "$file")
            ;;
        *.js)
            cmd=(node "$file")
            ;;
        *)
            SKIP=$((SKIP + 1))
            continue
            ;;
    esac

    start=$SECONDS

    {
        echo
        echo "========================================"
        echo "START: $name"
        echo "DATE: $(date -Is)"
        echo "========================================"
    } >> "$LOG"

    # Ejecutar y registrar salida.
    "${cmd[@]}" > >(tee -a "$LOG") \
                 2> >(tee -a "$LOG" >&2)

    rc=$?
    elapsed=$((SECONDS - start))

    if (( rc == 0 )); then
        PASS=$((PASS + 1))
        echo "PASS - $name (${elapsed}s)"
        echo "RESULT: PASS (${elapsed}s)" >> "$LOG"
    else
        FAIL=$((FAIL + 1))
        echo "FAIL - $name (exit=$rc, ${elapsed}s)"
        echo "RESULT: FAIL (exit=$rc, ${elapsed}s)" >> "$LOG"
    fi

    echo
done

echo "========================================"
echo "RESULTADO FINAL"
echo "========================================"
echo "TOTAL: $TOTAL"
echo "PASS:  $PASS"
echo "FAIL:  $FAIL"
echo "SKIP:  $SKIP"
echo "LOG:   $LOG"
echo "========================================"

{
    echo
    echo "FINAL SUMMARY"
    echo "TOTAL=$TOTAL"
    echo "PASS=$PASS"
    echo "FAIL=$FAIL"
    echo "SKIP=$SKIP"
} >> "$LOG"

if (( FAIL > 0 )); then
    exit 1
fi

exit 0
