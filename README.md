# Pure ERP

ERP web de código aberto para pequenas lojas. Cadastre produtos, acompanhe o estoque, opere o caixa e registre vendas em um ambiente multiempresa.

[![CI](https://github.com/PuraFome/Pure-ERP/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/PuraFome/Pure-ERP/actions/workflows/ci.yml)
[![Licença: AGPL-3.0-or-later](https://img.shields.io/badge/licen%C3%A7a-AGPL--3.0--or--later-blue.svg)](LICENSE)

> **Status:** MVP em desenvolvimento. Ainda há validações operacionais e gates de produção pendentes. O sistema não está pronto para operação comercial nem para emissão fiscal em produção. Consulte o [estado e o plano do MVP](docs/index.md#estado-da-implementação).

[Documentação](docs/index.md) · [Início rápido](#início-rápido) · [Desenvolvimento](#desenvolvimento) · [Contribuição](#contribuição) · [Licença](#licença)

## Recursos

- **Produtos e estoque:** categorias, busca por nome, SKU e código de barras, importação CSV com prévia, saldo e histórico de movimentações.
- **Caixa e vendas:** terminais, abertura e fechamento de sessões, pagamentos divididos, recibos não fiscais, devoluções e aprovação de reembolsos.
- **Relatórios:** resumo diário e exportações CSV de produtos, estoque, movimentações, vendas e devoluções.
- **Acesso por função:** autenticação, permissões verificadas no servidor, TOTP para administradores, convites e recuperação de senha.
- **Catálogo público:** publicação opcional de produtos e imagens; solicitações de itens indisponíveis com aviso de privacidade, retenção e fila interna.
- **Demonstração fiscal:** tela com registros fictícios e aviso de que não há emissão nem autorização fiscal real.
- **Interface:** temas claro e escuro, preferência pelo tema do sistema e traduções para 25 idiomas.

Convites e recuperação de senha exigem SMTP configurado. A emissão integrada de NFC-e/SEFAZ está fora do escopo deste MVP: a tela fiscal contém apenas dados fictícios e não gera documento válido. Consulte o [estado e plano do MVP](docs/index.md) e a [evolução fiscal posterior](docs/nfce-sp-mvp.md).

A interface agora oferece um link para saltar os controles globais e focar o conteúdo principal. Playwright verifica a navegação por Tab/Enter e o rótulo nos 25 locales; revisão com leitor de tela e conteúdo traduzido ainda está pendente. Confira o [plano de acessibilidade](docs/accessibility.md).

## Telas

![Tela de vendas do Pure ERP no tema claro](docs/screenshots/pt-BR/sales-light.png)

Veja outras telas, temas e idiomas na [documentação visual](docs/index.md#telas-atuais).

## Início rápido

### Requisitos

- Git
- Docker Desktop com Docker Compose
- PowerShell (para os comandos abaixo)

Clone o projeto e entre na pasta:

```powershell
git clone https://github.com/PuraFome/Pure-ERP.git
Set-Location Pure-ERP
```

Crie `.env` e gere a chave local usada para proteger os segredos TOTP. Guarde essa chave e reutilize-a nas próximas inicializações:

```powershell
if (-not (Test-Path .env)) { New-Item -ItemType File .env | Out-Null }
if (-not (Select-String -Path .env -Pattern '^MFA_ENCRYPTION_KEY=' -Quiet)) {
  $key = [Convert]::ToBase64String([System.Security.Cryptography.RandomNumberGenerator]::GetBytes(32))
  Add-Content .env "MFA_ENCRYPTION_KEY=$key"
}
```

Para enviar convites e links de recuperação, configure `SMTP_HOST`, `SMTP_PORT` e `SMTP_FROM`. Se o servidor exigir autenticação, configure também `SMTP_USERNAME` e `SMTP_PASSWORD`. O servidor SMTP deve oferecer STARTTLS.

Inicie o banco de dados e os serviços de desenvolvimento, aplique as migrações e rode a API:

```powershell
docker compose up -d --build db workspace
docker compose run --rm migrate
docker compose exec workspace go run ./cmd/api
```

Em outro terminal, inicie a interface:

```powershell
docker compose exec workspace npm --prefix web start -- --host 0.0.0.0
```

A interface estará em [http://localhost:4200](http://localhost:4200) e a verificação de saúde da API em [http://localhost:8080/healthz](http://localhost:8080/healthz). A primeira empresa precisa ser provisionada manualmente; veja os [passos completos de configuração](docs/index.md).

> Este fluxo é para desenvolvimento local e não configura uma implantação de produção.

## Desenvolvimento

Execute as verificações no container `workspace`:

```powershell
docker compose exec -T workspace go test ./...
docker compose exec -T workspace npm --prefix web test -- --watch=false
docker compose run --rm --no-deps -v pure-erp_playwright-cache:/root/.cache/ms-playwright workspace npm --prefix web run test:e2e
```

Os testes de integração com CockroachDB exigem banco ativo, migrações aplicadas e as variáveis `DATABASE_URL` e `MIGRATOR_DATABASE_URL`. Para instalar o Chromium do Playwright na primeira execução, use o mesmo volume de cache:

`TestRuntimeRoleCannotBypassTenantRLSDB` usa `AUDIT_DATABASE_URL` somente no container de integração para verificar memberships administrativas e ownership do banco/schema/tabelas. Essa conexão administrativa não é montada na API nem nos serviços de aplicação.

```powershell
docker compose run --rm --no-deps -v pure-erp_playwright-cache:/root/.cache/ms-playwright workspace npm exec --prefix web -- playwright install chromium
```

O CI também verifica `go vet`, formatação Go, contratos Protocol Buffers, build da interface, traduções, documentação e fluxos Playwright. A [documentação do MVP](docs/index.md) registra a cobertura e os gates ainda pendentes. Os testes de navegador simulam a API; eles não substituem os testes de integração com CockroachDB nem a homologação fiscal.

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

Issues e pull requests são bem-vindos. Antes de uma mudança maior, descreva o problema e o escopo. Em pull requests, resuma as alterações e informe as verificações executadas.

Mudanças visíveis na interface devem atualizar os 25 idiomas. Mudanças de comportamento devem atualizar a documentação em `docs/`. Consulte o [plano do MVP](docs/index.md) para entender o estado atual do projeto.

## Licença

O Pure ERP é distribuído sob a **GNU Affero General Public License, versão 3 ou qualquer versão posterior** ([AGPL-3.0-or-later](LICENSE)). A seção 13 da licença trata da oferta do código-fonte correspondente aos usuários que interagem pela rede com uma versão modificada.

O arquivo [`LICENSE`](LICENSE) contém os termos completos. Dependências e componentes de terceiros podem ter licenças e avisos próprios.
