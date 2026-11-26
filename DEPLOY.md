# Guia de Execução Local e Deploy Offline em Produção (`gort`)

Este documento descreve como executar a **Ferramenta Única de Tratamento de RPL** em ambiente local de desenvolvimento/testes e como empacotar e atualizar a aplicação **100% offline** no servidor INTRAER (`gort`).

---

## 1. Ambiente Local (Desenvolvimento e Testes)

O arquivo `docker-compose.yml` é exclusivo para desenvolvimento e validação local (`APP_ENV=development`), com build direto do código-fonte e portas expostas localmente.

### Subir a aplicação localmente
```bash
docker compose up -d --build
```

- **Frontend:** `http://localhost:8000`
- **Backend API:** `http://localhost:8080/api/v1/health`

### Armazenamento local
| Diretório local | Montagem no container | Finalidade |
| :--- | :--- | :--- |
| `./backend/config/cindactas` | `/opt/app/config/cindactas` | Arquivos `rules.json` e `aerodromos.txt` por FIR |
| `./detalhados` | `/opt/app/detalhados` | Persistência exclusiva de `*_DETALHADO.txt` por FIR (`SBBS/`, `SBCW/`, `SBRE/`, `SBAZ/`) |
| `./tmp_storage` | `/tmp/rpl-jobs` | Arquivos temporários para download imediato (limpeza automática após **2h**) |

*(Os diretórios `detalhados/` e `tmp_storage/` são ignorados no `.gitignore`.)*

### Executar os testes automatizados (Go)
```bash
# Com Go instalado localmente:
cd backend && go test -v ./...

# Ou via container Docker (sem precisar do Go instalado no host):
docker run --rm -v "$(pwd):/workspace" -w /workspace/backend golang:1.22-alpine go test -v ./...
```

---

## 2. Deploy e Atualização Offline em Produção (Servidor INTRAER `gort`)

Em produção, o servidor `gort` **não possui acesso à internet**. As imagens são construídas com dupla tag (`:<versao>` + `:latest`) na máquina local e transportadas manualmente em um único `.tar.gz`.

O arquivo `tratarpl.yml` (compatível com **Docker Compose v3.3**) não possui diretiva `build:` e aponta sempre para `:latest` — portanto **não precisa ser editado a cada nova versão**:
- `rpl_frontend` (`tratador_rpl_frontend:latest`): `VIRTUAL_HOST=rpl.tiop.cindacta3.intraer`, `VIRTUAL_PORT=80`, `APP_ENV=production`, `restart: always`, conectado à rede externa `rdecntrs-gort` (`proxy-network`) e à rede interna `rpl-internal`.
- `rpl_backend` (`tratador_rpl_backend:latest`): isolado na rede `rpl-internal` (com alias `backend`), `APP_ENV=production`, `restart: always`, montando:
  - `/tiop/dados-containers/tratarpl/config:/opt/app/config/cindactas`
  - `/tiop/dados-containers/tratarpl/detalhados:/opt/app/detalhados`

### Seed automático de configuração na primeira subida
A imagem do backend embarca os arquivos padrão (`rules.json` e `aerodromos.txt`) em `/opt/app/default-config`.  
Ao iniciar, o servidor verifica `/opt/app/config/cindactas` e **copia automaticamente apenas os arquivos ausentes**, sem **nunca sobrescrever** arquivos já existentes no volume montado.

---

### Fluxo completo de publicação e atualização

#### Passo 1 — Empacotar as imagens na máquina local (com acesso à internet)
Na raiz do repositório, informe a versão desejada (ex.: `4.0`):

```bash
./scripts/export-prod.sh 4.0
```

O script constrói e marca ambas as tags (`:4.0` e `:latest`) para `tratador_rpl_backend` e `tratador_rpl_frontend` e gera o pacote único:
- `tratador_rpl_v4.0.tar.gz`

#### Passo 2 — Transportar manualmente os arquivos para o servidor `gort`
Leve o arquivo `tratador_rpl_v4.0.tar.gz` para o diretório de deploy no `gort` (ex.: `/tiop/deploy/tratarpl`).

> **Somente na primeira implantação**, copie também `tratarpl.yml` e `scripts/atualizar-rpl.sh` (com permissão de execução `chmod +x atualizar-rpl.sh`) para esse diretório e crie as pastas persistentes:
> ```bash
> mkdir -p /tiop/dados-containers/tratarpl/config /tiop/dados-containers/tratarpl/detalhados
> ```

#### Passo 3 — Executar o script de atualização no servidor `gort`
No diretório de deploy no `gort`, execute:

```bash
./atualizar-rpl.sh tratador_rpl_v4.0.tar.gz
```

O script executa automaticamente, em ordem segura (`set -euo pipefail`):
1. Valida a existência do pacote `.tar.gz` e do `tratarpl.yml` (detectando `docker compose` v2 ou `docker-compose` v1).
2. Carrega as imagens com `docker load -i tratador_rpl_v4.0.tar.gz`.
3. Derruba os containers atuais da stack com `down --remove-orphans`.
4. Inspeciona todos os containers do servidor e remove com `docker rm -f` qualquer container conflitante (incluindo versão legada) que utilize `VIRTUAL_HOST=rpl.tiop.cindacta3.intraer`.
5. Sobe a nova versão com `up -d` e exibe o status com `ps`.
6. Remove automaticamente o arquivo `tratador_rpl_v4.0.tar.gz` ao concluir com sucesso.

#### Conferência pós-atualização
```bash
docker logs --tail=50 rpl_backend
```
Verifique a inicialização em `:8080` (`env=production`) e acesse `http://rpl.tiop.cindacta3.intraer`.
