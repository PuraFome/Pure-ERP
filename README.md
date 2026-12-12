# Pure ERP

ERP web de código aberto para pequenas lojas. Cadastre produtos, acompanhe o estoque, opere o caixa e registre vendas em um ambiente multiempresa.

[![CI](https://github.com/PuraFome/Pure-ERP/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/PuraFome/Pure-ERP/actions/workflows/ci.yml)
[![Licença: AGPL-3.0-only](https://img.shields.io/badge/licen%C3%A7a-AGPL--3.0--only-blue.svg)](LICENSE)

> **Estado do projeto:** MVP em desenvolvimento. Ainda há validações operacionais e gates de produção pendentes. O sistema não está pronto para uso comercial nem para emissão fiscal em produção. Consulte o [estado e plano do MVP](docs/index.md#estado-da-implementação).

[Documentação](docs/index.md) · [Instalação local](#início-rápido) · [Desenvolvimento](#desenvolvimento) · [Contribuição](#contribuição) · [Licença](#licença)

## O que o Pure ERP oferece

- **Produtos e estoque:** categorias, pesquisa por nome, SKU e código de barras, importação CSV com prévia, saldo e histórico auditável de movimentações.
- **Caixa e vendas:** terminais, abertura e fechamento de sessões, pagamentos divididos, recibos não fiscais e devoluções com aprovação de reembolso.
- **Relatórios:** resumo diário e exportações CSV de produtos, estoque, movimentações, vendas e devoluções.
- **Acesso por função:** autenticação, permissões verificadas no servidor, TOTP para administradores, convites e recuperação de senha.
- **Catálogo público:** publicação opcional de produtos e imagens, acessível sem conta.
- **Interface:** temas claro e escuro, preferência pelo tema do sistema e traduções para 25 idiomas.

Convites e recuperação de senha exigem SMTP configurado. Emissão de NFC-e/SEFAZ e solicitações de reposição pelo catálogo ainda não estão disponíveis.

## Visão da aplicação

Captura da tela de vendas no tema claro:

![Tela de vendas do Pure ERP](docs/screenshots/pt-BR/sales-light.png)

Outras telas, temas e idiomas estão na [documentação visual](docs/index.md#telas-atuais).

## Início rápido

### Requisitos

- Git
- Docker Desktop com Docker Compose
- PowerShell para os comandos abaixo

Clone o repositório e entre na pasta:

```powershell
git clone https://github.com/PuraFome/Pure-ERP.git
Set-Location Pure-ERP
```

Crie `.env` e gere uma chave local para proteger os segredos TOTP. Mantenha a mesma chave nas próximas inicializações:

```powershell
if (-not (Test-Path .env)) { New-Item -ItemType File .env | Out-Null }
if (-not (Select-String -Path .env -Pattern '^MFA_ENCRYPTION_KEY=' -Quiet)) {
  $key = [Convert]::ToBase64String([System.Security.Cryptography.RandomNumberGenerator]::GetBytes(32))
  Add-Content .env "MFA_ENCRYPTION_KEY=$key"
}
```

Para enviar convites e links de recuperação, configure `SMTP_HOST`, `SMTP_PORT`, `SMTP_FROM` e, quando necessário, `SMTP_USERNAME` e `SMTP_PASSWORD`. O servidor SMTP precisa oferecer STARTTLS.

Inicie o CockroachDB, aplique as migrações e rode a API:

```powershell
docker compose up -d --build db workspace
docker compose run --rm migrate
docker compose exec workspace go run ./cmd/api
```

Em outro terminal, inicie a interface:

```powershell
docker compose exec workspace npm --prefix web start -- --host 0.0.0.0
```

A interface estará em [http://localhost:4200](http://localhost:4200) e a verificação de saúde da API em [http://localhost:8080/healthz](http://localhost:8080/healthz). A primeira empresa requer provisionamento manual. Consulte os [passos completos de configuração](docs/index.md).

> Este fluxo configura um ambiente local de desenvolvimento. Ele não configura uma implantação de produção.

## Desenvolvimento

Rode as verificações no container `workspace`:

```powershell
docker compose exec -T workspace go test ./...
docker compose exec -T workspace npm --prefix web test -- --watch=false
docker compose run --rm --no-deps -v pure-erp_playwright-cache:/root/.cache/ms-playwright workspace npm --prefix web run test:e2e
```

Os testes de integração com CockroachDB precisam das migrações aplicadas e das variáveis `DATABASE_URL` e `MIGRATOR_DATABASE_URL`. `TestRecordMovementConcurrentDB` comprova que o perfil de estoque não pode reduzir saldo por ajuste físico e que um admin autenticado com sessão TOTP pode confirmar a contagem. `TestCashMovementRequestDB` também tenta aprovar pela API, como admin de uma empresa, uma solicitação de outra: a resposta é `NotFound`, o pedido estrangeiro permanece pendente e nenhum movimento é criado; esse cenário passou dez execuções consecutivas. As limpezas de `TestReportsDB` e `TestCoreTenantIsolationDB` preservam RLS e repetem a transação quando o CockroachDB pede retry serializável. Consulte o [plano do MVP](docs/index.md) para a cobertura atual e as demais validações pendentes. O CI também verifica formatação e análise Go, contratos Protocol Buffers, build da interface, traduções, documentação e fluxos Playwright.

Para alterar contratos, edite os arquivos em `proto/` e regenere os clientes:

```powershell
docker compose exec -T workspace npm exec --prefix web -- buf generate
```

## Tecnologias

| Camada | Tecnologias |
| --- | --- |
| API | Go, Connect RPC e Protocol Buffers |
| Interface | Angular e Angular Material |
| Banco de dados | CockroachDB, transações serializáveis e Row-Level Security por empresa |
| Ambiente local | Docker Compose |

Consulte a [arquitetura, rotas e referências de código](docs/index.md#rotas-e-código) e a [documentação completa](docs/).

## Contribuição

Issues e pull requests são bem-vindos. Antes de propor uma mudança maior, descreva o problema e o escopo. Pull requests devem resumir as alterações e informar as verificações executadas.

Mudanças visíveis na interface devem atualizar os 25 idiomas. Mudanças de comportamento devem atualizar a documentação em `docs/`. Para detalhes, consulte o [plano do MVP](docs/index.md).

## Licença

O código original do Pure ERP está disponível sob a **GNU Affero General Public License v3.0 somente** ([AGPL-3.0-only](LICENSE)). A seção 13 trata da oferta do código-fonte correspondente aos usuários que interagem pela rede com uma versão modificada.

O arquivo [`LICENSE`](LICENSE) contém o texto integral. Dependências e componentes de terceiros podem ter licenças e avisos próprios.
