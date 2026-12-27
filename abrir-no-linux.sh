#!/bin/sh
cd "$(dirname "$0")" || exit 1
chmod +x sistema/farol-linux 2>/dev/null
if [ -x sistema/farol-linux ]; then exec ./sistema/farol-linux; fi
# pendrive montado sem permissão de execução: roda uma cópia temporária
T=$(mktemp -d) && cp sistema/farol-linux "$T/" && chmod +x "$T/farol-linux" && "$T/farol-linux" --base "$PWD"
rm -rf "$T"
