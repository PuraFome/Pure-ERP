---
title: Exportação e encerramento de tenant
layout: default
lang: pt-BR
---

# Exportação e encerramento de tenant

## Escopo do MVP

As operações de exportação e encerramento são administrativas e devem ser executadas por operador autorizado, fora da interface da loja. `cmd/tenant-lifecycle` gera um arquivo JSON com os dados vinculados ao ID do tenant selecionado. A ferramenta usa uma lista explícita das tabelas tenant-scoped e filtra cada consulta pelo ID escolhido; tabelas novas precisam ser classificadas e adicionadas ao inventário. Um teste CockroachDB confere as colunas de nomes sensíveis em cada tabela exportada e exige sua inclusão na lista de redaction. Hashes de senha, tokens, chaves de idempotência, metadados internos de lease fiscal, sessões e projeções de autenticação não são exportados. O teste CockroachDB com dois tenants valida linhas reais, redaction dos campos internos e ausência de registros da outra loja. A exportação não substitui o backup do banco.

Com `MIGRATOR_DATABASE_URL` apontando para o banco correto, gere a exportação e confira o arquivo antes de encerrar a loja:

```sh
go run ./cmd/tenant-lifecycle --action export --tenant-id <uuid> --output <arquivo.json>
go run ./cmd/tenant-lifecycle --action close --tenant-id <uuid>
```

A exportação remove hashes de senha, tokens, chaves de idempotência e sessões ativas. O arquivo de destino deve ser armazenado e entregue por canal protegido, conforme a solicitação aprovada.

O encerramento muda o estado do tenant para `closing`, grava auditoria, revoga as sessões associadas e invalida desafios de login ainda pendentes. A implementação atual tenta bloquear a linha do tenant durante a conclusão do login, mas isso exige privilégio `UPDATE` que a role `runtime` não possui; `TestAccountInvitationsAndPasswordRecoveryDB` reproduz o erro e confirma que nenhum login é criado. A correção sincronizará a conclusão do login pelo registro do desafio, que o encerramento já invalida, preservando os privilégios mínimos de runtime. O encerramento não apaga registros, não afeta outras lojas e pode ser verificado antes de qualquer política de descarte. O teste confirma que a segunda loja continua ativa, mantém suas linhas e mantém sua sessão válida.

## Exclusão e backups

A exclusão física fica pendente da política aprovada de retenção e descarte. Vendas, devoluções, caixa, auditoria e outros registros podem estar sujeitos a requisitos de conservação; apagar em cascata sem prazo e fundamento definidos seria irreversível.

Backups administrativos contêm o cluster multi-tenant completo. Eles não são exportações de uma única loja. A restauração deve ocorrer em ambiente isolado; qualquer entrega de dados de tenant deve usar a exportação filtrada e ter sua integridade conferida.

## Verificação e operação

O teste CockroachDB cria duas lojas com dados representativos, exporta e encerra uma delas, verifica que o arquivo não contém IDs nem valores da outra, confirma que as sessões da loja encerrada são revogadas e compara os registros da segunda loja antes e depois. O teste também mantém a loja não selecionada ativa.

Consulte o [runbook do piloto](pilot-operations.md) e a [prova de backup e restauração](backup-restore.md) antes de executar operações administrativas em produção.
