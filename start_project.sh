#!/usr/bin/env bash
# Lance le back (Go) et le front (Vite) en local, sans Docker.
set -e
cd "$(dirname "$0")"

fail() {
  echo "$1"
  echo "Alternative sans rien installer d'autre que Docker : docker compose up --build"
  exit 1
}

command -v go >/dev/null || fail "Go est introuvable (version 1.23 ou plus)."
command -v node >/dev/null || fail "Node.js est introuvable (version 22 conseillée)."
command -v npm >/dev/null || fail "npm est introuvable."

# Sous WSL, le npm de Windows est visible dans le PATH mais ne sait pas travailler dans le système de fichiers Linux
case "$(command -v npm)" in
  /mnt/*) fail "Le npm détecté est celui de Windows ($(command -v npm)). Installez Node.js côté Linux (par exemple avec nvm : https://github.com/nvm-sh/nvm).";;
esac

[ -d sources/front/node_modules ] || (cd sources/front && npm install)

# Arrête le back quand on quitte le script
(cd sources/go && go run ./cmd) &
BACK_PID=$!
trap 'kill $BACK_PID 2>/dev/null' EXIT

echo "Interface sur http://localhost:5173 (Ctrl+C pour tout arrêter)"
cd sources/front && npm run dev
