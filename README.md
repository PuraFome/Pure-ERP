# Pure ERP

[![CI](https://github.com/PuraFome/Pure-ERP/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/PuraFome/Pure-ERP/actions/workflows/ci.yml)
[![Licença: AGPL-3.0-only](https://img.shields.io/badge/license-AGPL--3.0--only-blue.svg)](LICENSE)

ERP open source para pequenas lojas, com gestão de produtos, estoque, caixa e vendas em uma aplicação web multiempresa.

[Documentação](docs/index.md) · [Início rápido](#executar-localmente) · [Verificações](#verificações) · [Contribuir](#contribuir) · [Licença](#licença)

> **Status:** MVP em desenvolvimento. O projeto ainda não está pronto para operação comercial ou emissão fiscal em produção. A NFC-e e os requisitos de implantação por mercado seguem pendentes.

## O que já funciona

- Empresas e usuários com autenticação, TOTP e perfis de acesso.
- Cadastro de produtos e categorias, busca por SKU e código de barras.
- Estoque com livro-razão, ajustes auditáveis e isolamento entre empresas.
- Terminais e sessões de caixa, com pedidos de entrada e retirada de numerário.
- Vendas com pagamentos divididos, recibo não fiscal e devoluções.
- Catálogo público opcional em `/store/{slug}`, sem expor quantidades exatas de estoque.
- Interface traduzida para 25 idiomas.

**Ainda em desenvolvimento:** integração NFC-e/SEFAZ, solicitações de reposição, relatórios, importação inicial e exportação CSV, convites, recuperação de senha e preparação de infraestrutura para produção. A próxima entrega planejada é importar produtos e saldos iniciais por CSV com prévia, validação integral e confirmação transacional. O [plano do MVP](docs/index.md) apresenta o estado e os critérios por área.

## Capturas de tela

Veja as telas e os idiomas disponíveis na [documentação do projeto](docs/index.md#telas-atuais). As capturas são geradas pelos testes Playwright nos temas claro e escuro.

## Executar localmente

O ambiente de desenvolvimento usa Docker Compose. Requer Docker Desktop com Compose e Git. Os serviços de API, interface, banco e migração rodam nos containers do projeto.

Gere uma chave local para criptografar os segredos TOTP. Mantenha o mesmo valor no arquivo `.env` entre inicializações:

```powershell
if (-not (Test-Path .env)) { New-Item -ItemType File .env | Out-Null }
if (-not (Select-String -Path .env -Pattern '^MFA_ENCRYPTION_KEY=' -Quiet)) {
  $key = [Convert]::ToBase64String([System.Security.Cryptography.RandomNumberGenerator]::GetBytes(32))
  Add-Content .env "MFA_ENCRYPTION_KEY=$key"
}
```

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

A interface fica em [http://localhost:4200](http://localhost:4200) e a verificação da API em [http://localhost:8080/healthz](http://localhost:8080/healthz). O ambiente local não representa uma configuração de produção. O provisionamento de uma empresa é manual; veja os [passos e parâmetros completos](docs/index.md).

## Verificações

Execute a suíte no container `workspace`:

```powershell
docker compose exec -T workspace go test ./...
docker compose exec -T workspace npm exec --prefix web -- buf lint
docker compose exec -T workspace npm --prefix web test -- --watch=false
docker compose exec -T workspace npm --prefix web run test:e2e
```

Para executar os testes de integração com CockroachDB (incluindo a disputa concorrente pela última unidade), aplique primeiro as migrações com `docker compose run --rm migrate` e rode:

```powershell
docker compose run -T --rm -v pure-erp_cockroach-runtime-certs:/cockroach/runtime-certs:ro -e "DATABASE_URL=postgres://runtime@db:26257/pure_erp?sslmode=verify-full&sslrootcert=/cockroach/runtime-certs/ca.crt&sslcert=/cockroach/runtime-certs/client.runtime.crt&sslkey=/cockroach/runtime-certs/client.runtime.key" migrate go test ./... -count=1
```

Esse comando usa a credencial de migração para preparar/limpar dados de teste e a identidade de runtime para a aplicação, mantendo os testes de integração habilitados.

O CI também verifica geração e compatibilidade dos contratos Protocol Buffers, formatação e análise Go, build do frontend e idiomas/documentação. Para atualizar contratos, edite `proto/` e gere os clientes versionados com `npm exec --prefix web -- buf generate`.

## Arquitetura e documentação

O backend usa Go e Connect RPC; a interface é Angular. CockroachDB armazena os dados com transações serializáveis e Row-Level Security por empresa. Contratos Protocol Buffers compartilhados geram os clientes Go e TypeScript. Docker Compose define o ambiente de desenvolvimento e separa as credenciais de execução das credenciais de migração.

- [Visão geral, estado do MVP e plano de entrega](docs/index.md)
- [Requisitos e decisões de produto](requisitos_mvp_estoque_vendas.md)
- [Documentação das capturas e dos idiomas](docs/)

## Comunidade

Use as [issues do GitHub](https://github.com/PuraFome/Pure-ERP/issues) para relatar problemas ou propor melhorias. Antes de abrir uma issue, consulte o [estado do MVP](docs/index.md#estado-da-implementação) e os [requisitos do produto](requisitos_mvp_estoque_vendas.md) para verificar o escopo já decidido.

## Contribuir

Contribuições são bem-vindas. Abra uma issue para discutir mudanças maiores e um pull request com contexto, escopo e verificações executadas. Mudanças nos contratos devem incluir os arquivos gerados; alterações visíveis precisam atualizar traduções e documentação conforme os padrões do projeto.

## Licença

O código original deste projeto está disponível sob a **GNU Affero General Public License v3.0 somente** (AGPL-3.0-only). Em especial, a seção 13 exige que uma versão modificada ofereça seu código-fonte correspondente aos usuários que interagem com ela pela rede. Consulte [LICENSE](LICENSE). Componentes de terceiros mantêm suas próprias licenças e avisos.
