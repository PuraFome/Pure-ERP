# Pure ERP

ERP de código aberto para pequenas lojas. Gerencie produtos, estoque, caixa e vendas em uma aplicação web multiempresa, com interface em 25 idiomas.

[![CI](https://github.com/PuraFome/Pure-ERP/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/PuraFome/Pure-ERP/actions/workflows/ci.yml)
[![Licença AGPL-3.0-only](https://img.shields.io/badge/licen%C3%A7a-AGPL--3.0--only-blue.svg)](LICENSE)

> **Status:** MVP em desenvolvimento. O sistema ainda precisa de validação operacional e não está pronto para uso comercial nem emissão fiscal em produção. Acompanhe os [gates e o estado do MVP](docs/index.md#estado-da-implementação).

[Documentação](docs/index.md) · [Instalação local](#instalação-local) · [Desenvolvimento](#desenvolvimento) · [Contribuição](#contribuição) · [Licença](#licença)

## Funcionalidades

- **Produtos e estoque:** categorias, pesquisa por nome/SKU/código de barras, importação CSV com prévia, saldos e histórico auditável de movimentações.
- **Caixa e vendas:** terminais, abertura e fechamento de sessões, pagamentos divididos, recibos não fiscais e devoluções com aprovação de reembolso.
- **Relatórios:** resumo diário e exportação CSV de produtos, saldos, movimentações, vendas e devoluções, com filtros.
- **Acesso e segurança:** autenticação, permissões por função, sessões protegidas, TOTP obrigatório para administradores, convites e recuperação de senha.
- **Catálogo público:** publicação opcional de produtos sem expor a quantidade exata em estoque.
- **Interface:** temas claro e escuro, além do tema do sistema; traduções para 25 idiomas.

Convites e recuperação de senha dependem de SMTP configurado. Emissão de NFC-e/SEFAZ e solicitações de reposição pelo catálogo ainda não estão disponíveis. Consulte a [documentação do MVP](docs/index.md) para detalhes e limitações.

## Capturas de tela

Veja as telas atuais nos temas claro e escuro na [documentação visual](docs/index.md#telas-atuais). As imagens são geradas pelos fluxos Playwright do projeto.

## Instalação local

O ambiente de desenvolvimento usa Docker Compose. Instale o Docker Desktop com Compose e o Git, clone o repositório e entre na pasta:

```powershell
git clone https://github.com/PuraFome/Pure-ERP.git
Set-Location Pure-ERP
```

Crie `.env` e gere uma chave local para criptografar os segredos TOTP. Preserve essa chave nas próximas inicializações:

```powershell
if (-not (Test-Path .env)) { New-Item -ItemType File .env | Out-Null }
if (-not (Select-String -Path .env -Pattern '^MFA_ENCRYPTION_KEY=' -Quiet)) {
  $key = [Convert]::ToBase64String([System.Security.Cryptography.RandomNumberGenerator]::GetBytes(32))
  Add-Content .env "MFA_ENCRYPTION_KEY=$key"
}
```

Para habilitar convites e recuperação de senha, configure `SMTP_HOST`, `SMTP_PORT`, `SMTP_FROM` e, se necessário, `SMTP_USERNAME` e `SMTP_PASSWORD` no `.env`. O servidor SMTP deve oferecer STARTTLS.

Inicie o banco, aplique as migrações e execute a API:

```powershell
docker compose up -d --build db workspace
docker compose run --rm migrate
docker compose exec workspace go run ./cmd/api
```

Em outro terminal, inicie a interface:

```powershell
docker compose exec workspace npm --prefix web start -- --host 0.0.0.0
```

A aplicação estará em [http://localhost:4200](http://localhost:4200), e a verificação de saúde da API em [http://localhost:8080/healthz](http://localhost:8080/healthz). O provisionamento da primeira empresa é manual. Consulte os [passos completos de configuração](docs/index.md).

> Este procedimento é para desenvolvimento e avaliação. Ele não configura uma implantação de produção.

## Desenvolvimento

Execute as verificações no container `workspace`:

```powershell
docker compose exec -T workspace go test ./...
docker compose exec -T workspace npm --prefix web test -- --watch=false
docker compose run --rm --no-deps -v pure-erp_playwright-cache:/root/.cache/ms-playwright workspace npm --prefix web run test:e2e
```

Para os testes de integração com CockroachDB, primeiro aplique as migrações e depois rode a suíte com a URL de conexão descrita em [Testes e limites](docs/index.md#testes-e-limites). O CI também valida formatação e análise Go, contratos Protocol Buffers, build da interface, traduções e documentação.

A prova de isolamento dos CSVs no CockroachDB verifica produtos, saldos, movimentos e vendas/devoluções entre dois tenants, nas duas direções. Os detalhes e limites atuais estão em [Testes e limites](docs/index.md#testes-e-limites).

A integração do catálogo público compara respostas HTTP de dois tenants e confirma que slug, moeda e produtos não se misturam; tenant suspenso recebe `404`. A matriz adversarial de outros handlers e a validação no cluster de produção ainda estão pendentes.

A integração de movimentações de caixa usa pedidos reais em dois tenants e verifica que a listagem de cada empresa não mostra os pedidos da outra. Restam verificações adversariais em outros handlers e a validação no cluster de produção.

A integração CSV confirma que duas lojas podem usar a mesma chave de idempotência sem colisão, que os replays retornam os resultados próprios e que os dados estrangeiros ficam invisíveis.

A autenticação rejeita e revoga sessões de tenants suspensos, em encerramento ou em provisionamento; a integração também confirma que reativar um tenant não restaura sessões revogadas. A matriz adversarial de outros handlers e a validação no cluster de produção seguem pendentes nos [gates do MVP](docs/index.md#testes-e-limites).

O [runbook de backup e restauração](docs/backup-restore.md) registra a prova local nas 33 tabelas públicas. O destino de backup e os objetivos de recuperação de produção ainda dependem do ambiente escolhido.

A [auditoria de acessibilidade](docs/accessibility.md) registra 17 scans axe-core aprovados nos fluxos principais, relatórios e catálogo público, nos temas claro, escuro e escuro do sistema, pt-BR/en-GB e viewports desktop/móvel. A revisão manual de teclado, leitor de tela e tradução ainda é necessária antes do lançamento.

Para alterar contratos, edite os arquivos em `proto/` e regenere os clientes:

```powershell
docker compose exec -T workspace npm exec --prefix web -- buf generate
```

## Arquitetura

O backend usa Go e Connect RPC; a interface usa Angular. Protocol Buffers gera os clientes Go e TypeScript. CockroachDB armazena os dados com transações serializáveis e Row-Level Security por empresa. Docker Compose define o ambiente local e separa credenciais de execução e migração.

Veja a [visão geral da arquitetura e das rotas](docs/index.md#rotas-e-código) e a [documentação completa](docs/).

## Contribuição

Issues e pull requests são bem-vindos. Descreva o problema e o escopo antes de propor mudanças maiores. Pull requests devem resumir a alteração e informar as verificações executadas.

Mudanças visíveis na interface devem atualizar os 25 idiomas. Mudanças de comportamento devem atualizar a documentação em `docs/`. Consulte o [plano do MVP](docs/index.md) antes de trabalhar em áreas ainda não definidas.

## Licença

O código original do Pure ERP está licenciado sob a **GNU Affero General Public License v3.0 somente** (AGPL-3.0-only). A seção 13 da licença trata da disponibilização do código-fonte correspondente a usuários que interajam pela rede com uma versão modificada.

Leia o texto integral em [`LICENSE`](LICENSE). Dependências e componentes de terceiros podem ter licenças e avisos próprios.
