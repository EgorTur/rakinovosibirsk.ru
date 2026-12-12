#!/usr/bin/env bash
# Запуск локального превью сайта: http://localhost:8080
# Останавливается по Ctrl+C.
set -euo pipefail
PORT="${1:-8080}"
cd "$(dirname "$0")"

if ss -ltn 2>/dev/null | grep -q ":${PORT} "; then
  echo "Порт ${PORT} уже занят — сайт, скорее всего, уже открыт: http://localhost:${PORT}"
  exit 0
fi

echo "Сайт: http://localhost:${PORT}   (Ctrl+C — остановить)"
exec python3 -m http.server "$PORT"
