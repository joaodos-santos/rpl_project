#!/usr/bin/env bash
set -euo pipefail

if [ "$#" -ne 1 ] || [ -z "${1// }" ]; then
  echo "Uso: $0 <versao>" >&2
  echo "Exemplo: $0 4.0" >&2
  exit 1
fi

VERSION="$1"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"

BACKEND_VER="tratador_rpl_backend:${VERSION}"
BACKEND_LATEST="tratador_rpl_backend:latest"
FRONTEND_VER="tratador_rpl_frontend:${VERSION}"
FRONTEND_LATEST="tratador_rpl_frontend:latest"
OUTPUT_FILE="${ROOT_DIR}/tratador_rpl_v${VERSION}.tar.gz"

echo "==> [1/3] Construindo imagem do backend (${BACKEND_VER} e ${BACKEND_LATEST})..."
docker build \
  -t "${BACKEND_VER}" \
  -t "${BACKEND_LATEST}" \
  -f "${ROOT_DIR}/backend/Dockerfile" \
  "${ROOT_DIR}/backend"

echo "==> [2/3] Construindo imagem do frontend (${FRONTEND_VER} e ${FRONTEND_LATEST})..."
docker build \
  -t "${FRONTEND_VER}" \
  -t "${FRONTEND_LATEST}" \
  -f "${ROOT_DIR}/frontend/Dockerfile" \
  "${ROOT_DIR}/frontend"

echo "==> [3/3] Exportando imagens (tags :${VERSION} e :latest) para ${OUTPUT_FILE}..."
docker save \
  "${BACKEND_VER}" \
  "${BACKEND_LATEST}" \
  "${FRONTEND_VER}" \
  "${FRONTEND_LATEST}" \
  | gzip > "${OUTPUT_FILE}"

SIZE="$(du -h "${OUTPUT_FILE}" | cut -f1)"
echo ""
echo "Pacote offline gerado com sucesso!"
echo "  Arquivo : ${OUTPUT_FILE} (${SIZE})"
echo "  Tags    : ${BACKEND_VER}, ${BACKEND_LATEST}, ${FRONTEND_VER}, ${FRONTEND_LATEST}"
if command -v sha256sum >/dev/null 2>&1; then
  echo "  SHA-256 : $(sha256sum "${OUTPUT_FILE}" | awk '{print $1}')"
fi
echo ""
echo "Próximos passos no servidor INTRAER (gort):"
echo "  1. Transporte manualmente tratador_rpl_v${VERSION}.tar.gz para o diretório de deploy no gort"
echo "  2. Execute no servidor: ./atualizar-rpl.sh tratador_rpl_v${VERSION}.tar.gz"
