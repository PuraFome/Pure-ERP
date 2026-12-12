---
title: Backup e restauração — prova local
layout: default
lang: pt-BR
---

# Backup e restauração — prova local

## Escopo

O projeto precisa provar que um backup do banco consegue ser restaurado e que os dados restaurados correspondem à origem. O teste local usará o CockroachDB do Docker Compose, criará um backup lógico em `nodelocal`, restaurará esse backup em um banco temporário e comparará as contagens de todas as tabelas públicas. O banco temporário e o arquivo do teste serão removidos ao final.

O procedimento é somente para desenvolvimento. `nodelocal` armazena os arquivos no próprio nó do CockroachDB e não serve como destino de produção. A prova local não valida armazenamento fora do cluster, criptografia e retenção de backups, monitoramento de falhas, recuperação pontual, RPO/RTO, nem restauração na conta, região ou versão que serão escolhidas para produção.

## Pré-requisitos

- Docker Desktop e Compose ativos.
- Serviço `db` do projeto saudável e migrações aplicadas.
- Certificado de cliente `root` disponível somente dentro do container `db`.

## Execução prevista

A automação será executada na raiz do repositório com:

```powershell
./scripts/verify-backup-restore.ps1
```

O script deve falhar se o CockroachDB não estiver saudável, o backup ou a restauração falharem, a lista de tabelas divergir ou qualquer tabela tiver contagens diferentes. A restauração usa um nome de banco temporário e não substitui `pure_erp`.

Cada execução cria um identificador aleatório `pure-erp-restore-drill-<32 hex>` em `nodelocal://1`. O cleanup aceita somente esse formato, confere que `readlink -f` resolve para o diretório gerado diretamente sob `/cockroach/cockroach-data/extern` e remove somente aquele backup temporário.

## Resultado local

Em 12 de dezembro de 2026, a prova passou no container `cockroachdb/cockroach:v26.2.0`: backup de `pure_erp`, restauração sob nome temporário e comparação de contagem nas 34 tabelas públicas, após a migration 000028. O banco restaurado e os arquivos de backup temporários foram removidos ao final. Isso confirma o fluxo no nó único local, não a recuperação do ambiente de produção.

A migration 000029 adiciona a fila de solicitações do catálogo após essa execução. Repetir o ensaio de backup/restauração no schema atualizado e registrar a nova contagem antes de considerar coberta a tabela da fila.

## Gate de produção

Depois de selecionar o ambiente CockroachDB do piloto, repetir a prova no destino de backup escolhido e em um ambiente isolado de restauração. Registrar o plano/região, permissões, criptografia, retenção e expurgo; medir RPO/RTO e alertas de falha; confirmar que schema, roles, secrets e configuração da aplicação podem ser recompostos com segurança. O proprietário ainda precisa disponibilizar o acesso ao cluster e aprovar as metas operacionais.
