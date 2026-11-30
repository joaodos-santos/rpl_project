# Instruções Permanentes para Agentes de IA (`AGENTS.md`) — Tratador de RPL v2

Estas regras são obrigatórias para qualquer agente de inteligência artificial que analise ou modifique o repositório **Tratador de RPL v2** (identificador oficial: `RPL`).

## Regras Obrigatórias de Trabalho

1. **Consultar primeiro o mapa técnico:** Iniciar sempre consultando `docs/AI_CONTEXT.md` para compreender arquitetura, fluxos, convenções e localizar os módulos relevantes antes de abrir arquivos de código.
2. **Consultar seletivamente a ERS:** Consultar `docs/ERS.md` de forma direcionada para identificar os requisitos (`RPL-RF-*`, `RPL-RNF-*`, `RPL-RN-*`, `RPL-RI-*`) impactados pela solicitação.
3. **Usar a matriz de rastreabilidade:** Consultar `docs/MATRIZ_RASTREABILIDADE.md` para mapear dependências, impactos transversais e casos de teste (`RPL-CT-*`) associados.
4. **Respeitar rigorosamente o escopo:** Não alterar comportamentos existentes, regras de processamento ou contratos de saída fora do escopo explicitamente solicitado.
5. **Imutabilidade de identificadores:** Nunca renumerar identificadores existentes (`RPL-[CATEGORIA]-[NÚMERO]`) nem reutilizar identificadores descontinuados.
6. **Atualizar requisitos modificados:** Quando uma mudança de comportamento for oficialmente solicitada, atualizar os requisitos impactados na `docs/ERS.md` preservando seus identificadores e incrementando o campo **Revisão**.
7. **Criar novos requisitos quando necessário:** Para novas funcionalidades ou regras de negócio, criar novos identificadores únicos nas faixas adequadas em `docs/ERS.md` e vinculá-los na `docs/MATRIZ_RASTREABILIDADE.md`.
8. **Atualizar casos de teste impactados:** Atualizar ou criar os respectivos casos de teste manuais em `docs/DCT.md` sempre que um requisito for alterado ou adicionado.
9. **Preservar resultados de homologação do responsável:** Nunca apagar, sobrescrever ou inventar resultados de execução manual registrados pelo responsável pelo projeto em `docs/DCT.md` nem marcar requisitos como homologados sem evidência humana explícita.
10. **Sinalizar revalidação:** Quando uma funcionalidade previamente homologada for alterada, registrar explicitamente a necessidade de revalidação na `docs/ERS.md`, `docs/DCT.md` e `docs/MATRIZ_RASTREABILIDADE.md`, preservando o histórico anterior.
11. **Manter documentação técnica sincronizada:** Atualizar `docs/AI_CONTEXT.md`, `docs/DECISOES_ARQUITETURAIS.md` (novos ADRs quando aplicável) e `DEPLOY.md` sempre que houver mudanças arquiteturais, de contrato ou de operação relevantes.
12. **Registrar mudanças no CHANGELOG:** Registrar toda alteração pertinente em `CHANGELOG.md`, sem reconstruir histórico fictício.
13. **Eficiência de contexto:** Evitar releituras integrais do código-fonte quando as referências em `docs/AI_CONTEXT.md` e `docs/MATRIZ_RASTREABILIDADE.md` permitirem análise cirúrgica.
14. **Tratar divergências sem correção automática não autorizada:** Ao encontrar divergência entre documentação e implementação (ou possível defeito fora do escopo da tarefa), documentá-la em `docs/ERS.md` (seção de divergências) e reportá-la ao responsável — nunca tratá-la como autorização implícita para alterar o código.

## Convenção de Identificadores

- Padrão obrigatório: `RPL-[RF|RNF|RN|RI|CT]-XXXX` (4 dígitos, intervalos de 10 em novas faixas).
- Documentos de referência: `docs/AI_CONTEXT.md`, `docs/ERS.md`, `docs/DCT.md`, `docs/MATRIZ_RASTREABILIDADE.md`, `docs/DECISOES_ARQUITETURAIS.md`, `DEPLOY.md`, `CHANGELOG.md`.
