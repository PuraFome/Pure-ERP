# Pure ERP

Monorepo do MVP de estoque e vendas, conforme os requisitos versão 1.5.

## Ambiente local

O único pré-requisito no host é Docker Desktop. A imagem de desenvolvimento fixa Go 1.26.11 e Node.js 24.23.0. O CockroachDB 26.2 inicia como nó único com TLS; o Compose cria identidades/certificados separados para `runtime` e `migrator`. CA, certificados privados e dados ficam em volumes Docker, fora do repositório.

```powershell
docker compose up -d --build db workspace
docker compose run --rm migrate
docker compose exec workspace go run ./cmd/api
```

Em outro terminal:

```powershell
docker compose exec workspace npm --prefix web start -- --host 0.0.0.0
```

A interface abre em `http://localhost:4200`, a verificação da API em `http://localhost:8080/healthz`, o SQL em `localhost:26257` e o painel CockroachDB em `http://localhost:8081`. O cluster local usa TLS, mas não representa uma configuração de produção.

As dependências do frontend podem ser restauradas no container `workspace` com `npm ci --prefix web`. Os contratos Protocol Buffers ficam em `proto/`; os clientes Go e TypeScript gerados são versionados em `gen/go/` e `web/src/app/gen/`. Após alterar um `.proto`, gere os clientes com `npm exec --prefix web -- buf generate` na raiz.

## Migrações e Fase 2

As migrações versionadas ficam embutidas no comando `cmd/migrate` e são executadas pela role `migrator`, separada da role de runtime. O serviço Compose de migração é pontual e monta os certificados privilegiados apenas durante sua execução. Rode-o depois de iniciar o banco e antes da API. A primeira migração cria identidade, memberships, sessões, TOTP, convites, configuração da empresa, categorias e produtos; as tabelas tenant-scoped usam `ENABLE` e `FORCE ROW LEVEL SECURITY`.

O pacote `internal/tenant` abre transações `SERIALIZABLE`, valida o UUID e associa `SET LOCAL application_name` à transação para que as políticas RLS filtrem as linhas. O chamador deve obter o tenant de uma membership autenticada; o pacote não transforma IDs de payload em autorização. A tabela global `auth_user_tenant_index` contém somente IDs e existe para descobrir as lojas após a senha ser validada; qualquer tenant escolhido continua sujeito à revalidação da membership por RLS antes de emitir uma sessão. Não há tenant nem empresa de demonstração provisionados. País, região, locale, moeda e fuso precisam ser fornecidos no provisionamento e validados conforme a matriz de mercados.

Operações mutáveis do Connect exigem o token no cookie `__Host-pure-erp-csrf` e no cabeçalho `X-CSRF-Token`. O cliente obtém o cookie em `GET /api/csrf`. `PUBLIC_ORIGIN` é obrigatório e deve ser a origem exata do frontend; o Compose local define `http://localhost:4200`. O proxy de desenvolvimento preserva o host original para manter essa validação.

## Reproduzir o spike de isolamento

O spike executa contra a role `runtime` com certificado próprio. A role `migrator` prepara as tabelas de demonstração; em seguida, o comando Go testa isolamento A/B, ausência e reset do contexto, `WITH CHECK`, contexto inválido e retry após conflito `SERIALIZABLE`:

```powershell
docker compose exec -T db /cockroach/cockroach sql --certs-dir=/cockroach/certs --user=migrator --database=pure_erp --host=localhost:26257 --file=/docker/spikes/tenant_rls.sql
docker compose exec workspace go run ./cmd/tenant-rls-spike
```

Essas tabelas são específicas do spike local; o resultado não substitui a validação de plano/região, backup, restore e isolamento no CockroachDB Cloud escolhido para o piloto.

Esta interface é o scaffold da etapa de fundação. Estoque, vendas, autenticação por tenant e catálogo público ainda não estão implementados. Os arquivos de tradução dos 24 idiomas da UE são esqueletos sem tradução humana; builds de produção ficam bloqueados até a revisão completa de cada locale. Acesso/plano/região CockroachDB Cloud, backups, restauração, matrizes jurídica/fiscal por mercado e prontidão comercial continuam como gates definidos nos requisitos 1.5.

`docker compose down --volumes` remove o banco local, os certificados e os dados de desenvolvimento.
