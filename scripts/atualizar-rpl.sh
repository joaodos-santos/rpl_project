#!/usr/bin/env bash
set -euo pipefail

if [ "$#" -ne 1 ] || [ -z "${1// }" ]; then
  echo "Uso: $0 <caminho-do-pacote.tar.gz>" >&2
  echo "Exemplo: $0 tratador_rpl_v4.0.tar.gz" >&2
  exit 1
fi

TAR_FILE="$1"
TARGET_VHOST="VIRTUAL_HOST=rpl.tiop.cindacta3.intraer"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Localiza tratarpl.yml no diretório atual ou junto ao script / raiz do projeto.
COMPOSE_FILE="tratarpl.yml"
if [ -f "./tratarpl.yml" ]; then
  COMPOSE_FILE="tratarpl.yml"
elif [ -f "${SCRIPT_DIR}/tratarpl.yml" ]; then
  COMPOSE_FILE="${SCRIPT_DIR}/tratarpl.yml"
elif [ -f "${SCRIPT_DIR}/../tratarpl.yml" ]; then
  COMPOSE_FILE="${SCRIPT_DIR}/../tratarpl.yml"
fi

# Detecta automaticamente Docker Compose v2 ("docker compose") ou v1 ("docker-compose").
if docker compose version >/dev/null 2>&1; then
  COMPOSE_CMD=(docker compose)
elif command -v docker-compose >/dev/null 2>&1; then
  COMPOSE_CMD=(docker-compose)
else
  echo "ERRO: nem 'docker compose' nem 'docker-compose' foram encontrados neste servidor." >&2
  exit 1
fi

echo "==> [1/6] Validando arquivos necessários..."
if [ ! -f "${TAR_FILE}" ]; then
  echo "ERRO: pacote não encontrado: ${TAR_FILE}" >&2
  exit 1
fi
if [ -z "${COMPOSE_FILE}" ] || [ ! -f "${COMPOSE_FILE}" ]; then
  echo "ERRO: arquivo tratarpl.yml não encontrado no diretório atual." >&2
  exit 1
fi
echo "    Pacote  : ${TAR_FILE}"
echo "    Compose : ${COMPOSE_FILE} (usando: ${COMPOSE_CMD[*]})"

echo "==> [2/6] Carregando imagens Docker de ${TAR_FILE}..."
docker load -i "${TAR_FILE}"

echo "==> [3/6] Derrubando containers atuais da stack..."
"${COMPOSE_CMD[@]}" -f "${COMPOSE_FILE}" down --remove-orphans

echo "==> [4/6] Verificando containers conflitantes com ${TARGET_VHOST}..."
CONFLICT_COUNT=0
while IFS= read -r cid; do
  [ -z "${cid}" ] && continue
  if docker inspect --format '{{range .Config.Env}}{{println .}}{{end}}' "${cid}" | grep -Fxq "${TARGET_VHOST}"; then
    cname="$(docker inspect --format '{{.Name}}' "${cid}" | sed 's|^/||')"
    echo "    Removendo container conflitante: ${cname} (${cid})"
    docker rm -f "${cid}"
    CONFLICT_COUNT=$((CONFLICT_COUNT + 1))
  fi
done < <(docker ps -aq)

if [ "${CONFLICT_COUNT}" -eq 0 ]; then
  echo "    Nenhum container conflitante encontrado."
fi

echo "==> [5/6] Subindo nova versão com ${COMPOSE_CMD[*]} up -d..."
"${COMPOSE_CMD[@]}" -f "${COMPOSE_FILE}" up -d
"${COMPOSE_CMD[@]}" -f "${COMPOSE_FILE}" ps

echo "==> [6/6] Removendo pacote temporário ${TAR_FILE}..."
rm -f "${TAR_FILE}"

echo ""
echo "Atualização concluída com sucesso!"
