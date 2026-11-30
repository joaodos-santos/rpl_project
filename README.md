# Tratador de RPL v2 (`RPL`)

Ferramenta web única para validação prévia, tratamento automatizado, auditoria de planos e análise operacional de arquivos **RPL-RVSM** (Planos de Voo Repetitivos) para os 4 Centros Regionais do DECEA/SISCEAB: **CINDACTA I (SBBS)**, **CINDACTA II (SBCW)**, **CINDACTA III (SBRE)** e **CINDACTA IV (SBAZ)**.

> **Estado do projeto:** Em desenvolvimento — baseline documental preliminar (`v0.1.0`), ainda não homologada.

---

## Principais Funcionalidades

- **Seleção unificada dos 4 CINDACTAs** com mapas oficiais das FIRs e consulta de vigência em UTC ao Portal do CGNA.
- **Upload com validação prévia** (estrutura, cabeçalho, FIR e detecção de arquivo já processado) e **Nome do RPL** obrigatório (padrão SAGITARIO, até 8 caracteres alfanuméricos).
- **Motor declarativo externo (`rules.json`)** com `sync.RWMutex`, pré-tratamento comum (PBN, REA `A→F`, remoção de `DCT`), múltiplas modificações cumulativas e suporte a simulação *dry-run* (`SimulateRule`).
- **Gestão unificada de `aerodromos.txt` (BDS)** para os 4 CINDACTAs com escrita atômica e hot-reload imediato.
- **Geração dos 4 arquivos padronizados** (`_CORRIGIDO.txt`, `_REMOVIDOS.txt`, `_ESTATISTICA.txt`, `_DETALHADO.txt`) com armazenamento separado (temporário com limpeza automática > 2h + persistência exclusiva de `*_DETALHADO.txt` por FIR).
- **Lista dinâmica paginada de planos lidos** (filtros em tempo real por `CALLSIGN`, `ADEP`, `ADES`, status e acordeão com comparativo Original vs. `_CORRIGIDO.txt`).
- **Dashboard Analítico Operacional** (KPIs sobre planos resultantes, ciclo cronológico real de 7 dias, distribuição horária EOBT dia a dia e rankings).
- **Tela isolada de Consulta de Regras** em português didático (`SE → ENTÃO`), com impacto no arquivo da sessão e modal pesquisável de CALLSIGNs afetados.
- **Wiki Operacional externalizada (`wiki.md`)** lida em tempo real do disco e renderizada localmente sem CDNs externas.
- **Deploy 100% offline** para o servidor INTRAER (`gort`) com seed automático não-destrutivo de configurações.

---

## Stack

- **Backend:** Go `1.22` (biblioteca padrão, zero dependências externas).
- **Frontend:** React `18` + TypeScript `5` + Vite `5`, servido por Nginx `1.27-alpine` (zero CDNs externas).
- **Containers e Deploy:** Docker, `docker-compose.yml` (local), `tratarpl.yml` (produção Compose `3.3`), `scripts/export-prod.sh` e `scripts/atualizar-rpl.sh`.

---

## Execução Rápida (Ambiente Local)

```bash
# Subir backend (:8080) e frontend (:8000) localmente
docker compose up -d --build

# Executar testes automatizados do backend via Docker
docker run --rm -v "$(pwd):/workspace" -w /workspace/backend golang:1.22-alpine go test -v ./...
```

Para instruções completas de ambiente local e deploy offline no servidor `gort`, consulte [DEPLOY.md](DEPLOY.md).

---

## Documentação de Engenharia

| Documento | Descrição |
|---|---|
| [docs/ERS.md](docs/ERS.md) | Especificação de Requisitos de Software (`RPL-RF`, `RPL-RNF`, `RPL-RN`, `RPL-RI`) e divergências identificadas |
| [docs/DCT.md](docs/DCT.md) | Documento de Casos de Teste manuais (`RPL-CT-XXXX`) para validação e homologação |
| [docs/MATRIZ_RASTREABILIDADE.md](docs/MATRIZ_RASTREABILIDADE.md) | Rastreabilidade bidirecional entre requisitos, implementação e casos de teste |
| [docs/AI_CONTEXT.md](docs/AI_CONTEXT.md) | Mapa técnico otimizado para agentes de inteligência artificial |
| [docs/DECISOES_ARQUITETURAIS.md](docs/DECISOES_ARQUITETURAIS.md) | Registro de Decisões Arquiteturais (`ADR-0001` a `ADR-0008`) |
| [AGENTS.md](AGENTS.md) | Regras permanentes de governança para alterações assistidas por agentes de IA |
| [DEPLOY.md](DEPLOY.md) | Guia operacional de execução local e implantação offline no servidor `gort` |
| [CHANGELOG.md](CHANGELOG.md) | Histórico de alterações registradas no repositório |
