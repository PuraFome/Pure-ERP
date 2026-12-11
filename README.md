# Pure ERP

[![CI](https://github.com/PuraFome/Pure-ERP/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/PuraFome/Pure-ERP/actions/workflows/ci.yml)
[![Licença: AGPL-3.0-only](https://img.shields.io/badge/licen%C3%A7a-AGPL--3.0--only-blue.svg)](LICENSE)

ERP open source para pequenas lojas. O Pure ERP reúne produtos, estoque, caixa e vendas em uma aplicação web multiempresa, com interface disponível em 25 idiomas.

**Estado:** MVP em desenvolvimento. O software ainda não está pronto para operação comercial ou emissão fiscal em produção. Consulte o [plano do MVP](docs/index.md#estado-da-implementação) para acompanhar o que está implementado e o que falta.

[Documentação](docs/index.md) · [Instalação](#instalação) · [Desenvolvimento](#desenvolvimento) · [Contribuição](#contribuição) · [Licença](#licença)

## Recursos

- **Produtos e categorias:** cadastro, busca por nome, SKU e código de barras, ativação e importação inicial por CSV com prévia.
- **Estoque:** saldos, entradas, ajustes auditáveis, histórico de movimentações e isolamento entre empresas.
- **Caixa:** terminais, abertura e fechamento de sessões e pedidos de suprimento ou retirada com aprovação.
- **Vendas:** carrinho, pagamentos divididos, recibo não fiscal e devoluções com controle de estoque e aprovação de reembolsos.
- **Relatórios:** resumo diário para administradores e exportação CSV de produtos, saldos, movimentos e vendas, com filtros de período, estado e pagamento.
- **Catálogo público:** publicação opcional de produtos por loja, sem expor quantidades exatas de estoque.
- **Acesso:** autenticação, perfis de permissão por função, proteção de sessão, TOTP obrigatório para administradores, convites e recuperação de senha.
- **Interface:** tema claro, escuro ou do sistema e traduções para 25 idiomas.

Convites e recuperação de senha estão implementados; o envio depende de SMTP configurado. A emissão fiscal brasileira (NFC-e/SEFAZ) e as solicitações de reposição pelo catálogo ainda não estão disponíveis. O projeto segue em MVP e requer validação operacional antes de uso comercial. Consulte os [requisitos do produto](requisitos_mvp_estoque_vendas.md) e o [estado detalhado do MVP](docs/index.md).

## Capturas de tela

As capturas da aplicação nos temas claro e escuro estão na [documentação visual](docs/index.md#telas-atuais). Elas são geradas pelos fluxos Playwright do projeto.

## Instalação

O ambiente local roda com Docker Compose. Você precisa do Docker Desktop com Compose e do Git. Os serviços de interface, API, banco de dados e migrações são executados nos containers do projeto.

Clone o repositório e entre na pasta:

```powershell
git clone https://github.com/PuraFome/Pure-ERP.git
Set-Location Pure-ERP
```

Crie uma chave local para criptografar os segredos TOTP. Mantenha o mesmo valor em `.env` nas próximas inicializações:

```powershell
if (-not (Test-Path .env)) { New-Item -ItemType File .env | Out-Null }
if (-not (Select-String -Path .env -Pattern '^MFA_ENCRYPTION_KEY=' -Quiet)) {
  $key = [Convert]::ToBase64String([System.Security.Cryptography.RandomNumberGenerator]::GetBytes(32))
  Add-Content .env "MFA_ENCRYPTION_KEY=$key"
}
```

Para habilitar o envio de convites e links de recuperação, preencha `SMTP_HOST`, `SMTP_PORT`, `SMTP_FROM` e, quando exigido pelo servidor, `SMTP_USERNAME` e `SMTP_PASSWORD` no mesmo arquivo `.env`. O servidor precisa oferecer STARTTLS. Sem SMTP, o restante do ambiente continua disponível, mas convites ficam desabilitados.

Inicie o banco, aplique as migrações e rode a API:

```powershell
docker compose up -d --build db workspace
docker compose run --rm migrate
docker compose exec workspace go run ./cmd/api
```

Em outro terminal, inicie a interface:

```powershell
docker compose exec workspace npm --prefix web start -- --host 0.0.0.0
```

A interface ficará em [http://localhost:4200](http://localhost:4200); a verificação de saúde da API fica em [http://localhost:8080/healthz](http://localhost:8080/healthz). O provisionamento inicial de uma empresa é manual. Veja os [passos completos e parâmetros](docs/index.md).

> Esse ambiente serve para desenvolvimento e avaliação. Ele não configura uma implantação de produção.

## Desenvolvimento

Execute as verificações no container `workspace`:

```powershell
docker compose exec -T workspace sh -c 'test -z "$(gofmt -l $(git ls-files "*.go"))"'
docker compose exec -T workspace go test ./...
docker compose exec -T workspace npm exec --prefix web -- buf lint
docker compose exec -T workspace npm --prefix web test -- --watch=false
```

Para formatar arquivos Go alterados, use `docker compose exec -T workspace gofmt -w caminho/do/arquivo.go` antes de enviar a mudança.

Na primeira execução dos testes Playwright, instale o Chromium no volume persistente e rode a suíte em um container temporário:

```powershell
docker compose run --rm --no-deps -v pure-erp_playwright-cache:/root/.cache/ms-playwright workspace npm exec --prefix web -- playwright install chromium
docker compose run --rm --no-deps -v pure-erp_playwright-cache:/root/.cache/ms-playwright workspace npm --prefix web run test:e2e
```

Para os testes de integração com CockroachDB, aplique primeiro as migrações e execute:

```powershell
docker compose run --rm migrate
docker compose run -T --rm -v pure-erp_cockroach-runtime-certs:/cockroach/runtime-certs:ro -e "DATABASE_URL=postgres://runtime@db:26257/pure_erp?sslmode=verify-full&sslrootcert=/cockroach/runtime-certs/ca.crt&sslcert=/cockroach/runtime-certs/client.runtime.crt&sslkey=/cockroach/runtime-certs/client.runtime.key" migrate go test ./... -count=1
```

O CI também verifica contratos Protocol Buffers, formatação e análise Go, build da interface e cobertura dos idiomas e da documentação. Para alterar contratos, edite os arquivos em `proto/` e regenere os clientes:

```powershell
docker compose exec -T workspace npm exec --prefix web -- buf generate
```

## Arquitetura

O backend usa Go e Connect RPC; a interface usa Angular. Os contratos Protocol Buffers geram clientes Go e TypeScript. CockroachDB armazena dados com transações serializáveis e Row-Level Security por empresa. Docker Compose define o ambiente local e separa credenciais de execução e de migração.

Veja a [visão geral da arquitetura e das rotas](docs/index.md#rotas-e-código) e a [documentação do projeto](docs/).

## Contribuição

Issues e pull requests são bem-vindos. Para propor uma mudança maior, abra uma issue com o problema e o escopo. Ao enviar um pull request, descreva a alteração e as verificações executadas.

Mudanças visíveis para usuários devem atualizar os 25 idiomas. Mudanças de comportamento também devem atualizar os requisitos ou a documentação em `docs/`, conforme o caso. Consulte o [plano do MVP](docs/index.md) antes de iniciar trabalho em uma área ainda não definida.

## Licença

O código original do Pure ERP é disponibilizado sob a **GNU Affero General Public License v3.0 somente** (AGPL-3.0-only). A licença exige que usuários que interajam pela rede com uma versão modificada possam obter o código-fonte correspondente, conforme a seção 13.

Leia o texto integral em [`LICENSE`](LICENSE). Dependências e outros componentes de terceiros podem ter licenças e avisos próprios.
