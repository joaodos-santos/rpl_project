#!/usr/bin/env bash
set -euo pipefail

TAR_FILE="${1:-}"

COMPOSE_FILE="tratarpl.yml"
TARGET_VHOST="rpl.tiop.cindacta3.intraer"

if [[ -z "$TAR_FILE" ]]; then
  echo "Uso: ./atualizar-rpl.sh <arquivo.tar.gz>"
  echo "Exemplo: ./atualizar-rpl.sh tratador_rpl_v4.0.tar.gz"
  exit 1
fi

if [[ ! -f "$TAR_FILE" ]]; then
  echo "Erro: arquivo '$TAR_FILE' não encontrado."
  exit 1
fi

if [[ ! -f "$COMPOSE_FILE" ]]; then
  echo "Erro: '$COMPOSE_FILE' não encontrado neste diretório."
  exit 1
fi

# Detecta se o servidor usa 'docker compose' (v2) ou 'docker-compose' (v1)
if docker compose version >/dev/null 2>&1; then
  COMPOSE_CMD="docker compose"
elif command -v docker-compose >/dev/null 2>&1; then
  COMPOSE_CMD="docker-compose"
else
  echo "Erro: docker-compose não encontrado no servidor."
  exit 1
fi

echo "==> [1/5] Carregando imagens de '$TAR_FILE'..."
docker load -i "$TAR_FILE"

echo "==> [2/5] Derrubando containers atuais do compose..."
$COMPOSE_CMD -p tratarpl -f "$COMPOSE_FILE" down

echo "==> [3/5] Verificando containers conflitantes com VIRTUAL_HOST=$TARGET_VHOST..."
for cid in $(docker ps -aq); do
  if docker inspect --format '{{range .Config.Env}}{{println .}}{{end}}' "$cid" 2>/dev/null | grep -qx "VIRTUAL_HOST=${TARGET_VHOST}"; then
    cname=$(docker inspect --format '{{.Name}}' "$cid" | sed 's/^\///')
    echo "    Removendo container conflitante '$cname' ($cid)..."
    docker rm -f "$cid"
  fi
done

echo "==> [4/5] Subindo nova versão..."
$COMPOSE_CMD -p tratarpl -f "$COMPOSE_FILE" up -d
$COMPOSE_CMD -p tratarpl -f "$COMPOSE_FILE" ps

echo "==> [5/5] Deploy concluído com sucesso! Removendo '$TAR_FILE'..."
rm -f "$TAR_FILE"
echo "Pronto."
