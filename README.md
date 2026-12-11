# Pure ERP

Monorepo do MVP de estoque e vendas. A versão 1.5 dos requisitos registra a proposta inicial; as decisões posteriores do proprietário, refletidas em [docs](docs/index.md), definem o plano vigente. No Brasil, esse plano inclui NFC-e, começando pela homologação em SP. Nos demais países, o MVP mostrará um aviso de que a emissão fiscal está em desenvolvimento; as integrações ficam para depois.

## Ambiente local

O único pré-requisito no host é Docker Desktop. A imagem de desenvolvimento fixa Go 1.26.11 e Node.js 24.23.0. O CockroachDB 26.2 inicia como nó único com TLS; o Compose cria identidades/certificados separados para `runtime` e `migrator`. CA, certificados privados e dados ficam em volumes Docker, fora do repositório.

Antes de iniciar a API, gere uma chave local de 32 bytes para criptografar segredos TOTP. O arquivo `.env` é ignorado pelo Git; mantenha a chave estável para conseguir descriptografar as credenciais MFA já salvas.

```powershell
if (-not (Test-Path .env)) { New-Item -ItemType File .env | Out-Null }
if (-not (Select-String -Path .env -Pattern '^MFA_ENCRYPTION_KEY=' -Quiet)) {
  $key = [Convert]::ToBase64String([System.Security.Cryptography.RandomNumberGenerator]::GetBytes(32))
  Add-Content .env "MFA_ENCRYPTION_KEY=$key"
}
```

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

## Migrações e persistência

As migrações versionadas ficam embutidas no comando `cmd/migrate` e são executadas pela role `migrator`, separada da role de runtime. O serviço Compose de migração é pontual e monta os certificados privilegiados apenas durante sua execução. Rode-o depois de iniciar o banco e antes da API. As migrações criam identidade, memberships, sessões, TOTP, convites, configuração da empresa, categorias, produtos, depósito principal, projeção de saldo, livro-razão, terminais e sessões de caixa, movimentos de numerário e auditoria; as tabelas tenant-scoped usam `ENABLE` e `FORCE ROW LEVEL SECURITY`. As memberships permitem vários perfis por usuário/loja. Os índices de SKU, código de barras e categoria impedem duplicatas desconsiderando maiúsculas/minúsculas.

O pacote `internal/tenant` abre transações `SERIALIZABLE`, valida o UUID e associa `SET LOCAL application_name` à transação para que as políticas RLS filtrem as linhas. O chamador deve obter o tenant de uma membership autenticada; o pacote não transforma IDs de payload em autorização. A tabela global `auth_user_tenant_index` contém somente IDs e existe para descobrir as lojas após a senha ser validada; qualquer tenant escolhido continua sujeito à revalidação da membership por RLS antes de emitir uma sessão. Não há tenant nem empresa de demonstração provisionados. País, região, locale, moeda e fuso precisam ser fornecidos no provisionamento e validados conforme a matriz de mercados.

Operações mutáveis do Connect exigem o token no cookie `__Host-pure-erp-csrf` e no cabeçalho `X-CSRF-Token`. O cliente obtém o cookie em `GET /api/csrf`. `PUBLIC_ORIGIN` é obrigatório e deve ser a origem exata do frontend; o Compose local define `http://localhost:4200`. O proxy de desenvolvimento preserva o host original para manter essa validação.

O login confere a senha antes de listar as lojas do índice mínimo de descoberta e, na seleção, revalida a membership dentro da transação RLS. Senhas novas exigem 12 caracteres, sem regra de composição, e são armazenadas com Argon2id (`m=65536,t=3,p=4`) em formato versionado. A sessão usa token aleatório opaco em cookie `HttpOnly`, `Secure`, `SameSite=Lax`, com 12h de inatividade e 7 dias absolutos por padrão; `SESSION_IDLE_TIMEOUT` e `SESSION_ABSOLUTE_TIMEOUT` permitem ajustar esses prazos. Administradores precisam registrar e confirmar TOTP antes de receber a sessão. O segredo TOTP usa AES-GCM versionado com a chave `MFA_ENCRYPTION_KEY`.

O `CatalogService` oferece cadastro, consulta e atualização de categorias e produtos, busca paginada por prefixo de nome/SKU/código de barras e filtro de categoria. O código de barras é opcional, normalizado em maiúsculas e único por tenant. Admin e estoque podem alterar dados do catálogo; alteração de preço é exclusiva do admin e a API usa `google.type.Money`, moeda ISO da empresa e escala decimal dessa moeda. O limite de estoque baixo pode ficar vazio para desativar o alerta; zero explícito alerta quando o saldo também for zero. Operações de escrita geram `audit_events` dentro da mesma transação tenant-scoped. Produtos não têm exclusão física.

O `InventoryService` grava saldo inicial, entradas manuais e ajustes por contagem física como movimentos imutáveis. Movimentos e projeção de saldo são confirmados na mesma transação serializável, com chave de idempotência por tenant. Ajustes que reduzem saldo exigem perfil de administrador; contagem negativa e saldo negativo são recusados. O histórico é paginado e a conferência compara o ledger com a projeção sem alterar dados. Cada tenant recebe um único depósito principal.

O `CashRegisterService` permite que só o administrador cadastre, renomeie e desative terminais; vendedor e administrador consultam os terminais ativos. Uma sessão aberta impede que o terminal seja desativado, e um índice único limita cada terminal a uma sessão aberta.

O `CashSessionService` permite que vendedor ou administrador abra e feche a sessão. O backend registra os operadores, fundo inicial, contagem e diferença. O vendedor pode solicitar suprimento ou retirada com valor positivo e justificativa; um administrador aprova ou rejeita. A aprovação registra o movimento e a decisão na mesma transação. Pedidos pendentes impedem o fechamento, e o admin também pode lançar movimentos diretamente. Vendas com exigência fiscal incrementam o contador que bloqueia o fechamento; a autorização e a resolução desse estado ainda não foram implementadas.

As regras puras de venda agregam itens repetidos, conferem saldo e pagamentos e calculam totais sem ponto flutuante. A reconfirmação de preço exige a lista completa dos produtos consultados.

O serviço inicial de conclusão de venda e a migração `000014_sales.sql` gravam venda, itens, pagamentos, movimento de estoque e atualização da sessão de caixa na mesma transação. A configuração fiscal da loja define se a venda incrementa o contador de documentos pendentes. O contrato `SalesService` está em `proto/stock/v1/sales.proto`, com clientes Go/TypeScript gerados. O teste de integração `TestSaleCompleteDB` cobre conclusão, retry idempotente, conflito de chave, baixa única de estoque, atualização de dinheiro e bloqueio fiscal no CockroachDB local.

As devoluções parciais e totais também têm persistência transacional, limite de reembolso ao valor recebido, quantidade revendável/descartada, reposição de estoque aprovada, idempotência e aprovação administrativa do reembolso. O teste `TestSaleCompleteDB` cobre o fluxo no CockroachDB; o Playwright cobre a devolução parcial e a aprovação administrativa em `/sales`.

Os testes `TestCashMovementRequestDB` e `TestSaleCompleteDB` exercitam caixa e vendas no CockroachDB local com as roles `runtime` e `migrator`. Eles criam e removem os dados de teste. Após `docker compose up -d db`, aplique as migrações e rode os testes:

```powershell
docker compose run --rm migrate
docker compose run -T --rm -v pure-erp_cockroach-runtime-certs:/cockroach/runtime-certs:ro -e "DATABASE_URL=postgres://runtime@db:26257/pure_erp?sslmode=verify-full&sslrootcert=/cockroach/runtime-certs/ca.crt&sslcert=/cockroach/runtime-certs/client.runtime.crt&sslkey=/cockroach/runtime-certs/client.runtime.key" migrate go test ./internal/sales -run 'Test(CashMovementRequestDB|SaleCompleteDB)$' -count=1 -v
```

O provisionamento é manual e não cria valores de empresa padrão. O comando cria tenant em estado `provisioning`, o primeiro administrador, a membership e as configurações informadas. Não altera para `active`; a ativação depende da validação fiscal/operacional do mercado. Exemplo no PowerShell, com valores reais fornecidos pelo operador:

```powershell
$securePassword = Read-Host 'Senha inicial do administrador' -AsSecureString
$passwordPointer = [Runtime.InteropServices.Marshal]::SecureStringToBSTR($securePassword)
try {
  $env:INITIAL_ADMIN_PASSWORD = [Runtime.InteropServices.Marshal]::PtrToStringBSTR($passwordPointer)
  docker compose run --rm provision go run ./cmd/provision-tenant --slug <slug> --admin-name <nome> --admin-email <email> --company-name <empresa> --country-code <pais> --region-code <regiao> --locale <locale> --currency-code <moeda> --timezone <fuso> --fiscal-document-required=<true-ou-false> --external-fiscal-system <emissor-ou-procedimento-validado>
} finally {
  [Runtime.InteropServices.Marshal]::ZeroFreeBSTR($passwordPointer)
  Remove-Item Env:INITIAL_ADMIN_PASSWORD -ErrorAction SilentlyContinue
}
```

## Reproduzir o spike de isolamento

O spike executa contra a role `runtime` com certificado próprio. A role `migrator` prepara as tabelas de demonstração; em seguida, o comando Go testa isolamento A/B, ausência e reset do contexto, `WITH CHECK`, contexto inválido e retry após conflito `SERIALIZABLE`:

```powershell
docker compose exec -T db /cockroach/cockroach sql --certs-dir=/cockroach/certs --user=migrator --database=pure_erp --host=localhost:26257 --file=/docker/spikes/tenant_rls.sql
docker compose exec workspace go run ./cmd/tenant-rls-spike
```

Essas tabelas são específicas do spike local; o resultado não substitui a validação de plano/região, backup, restore e isolamento no CockroachDB Cloud escolhido para o piloto.

O MVP segue em andamento. Identidade, TOTP, provisionamento manual, categorias, produtos, estoque, terminais, sessões de caixa, pedidos de movimento com aprovação, conclusão de venda, devoluções e a tela `/sales` estão conectados e cobertos por testes unitários/integração. A tela de vendas registra pagamentos divididos, confirma preços atualizados, imprime recibo não fiscal e acompanha devoluções com aprovação de reembolso. O catálogo público está sendo implementado em etapas: a primeira expõe somente produtos ativos e disponibilidade sem quantidade; solicitações de reposição aguardam rate limit distribuído, aviso/retensão de privacidade e fila interna. O fluxo não poderá reservar estoque nem prometer prazo. Autorização fiscal, relatórios, importação CSV e exportação também estão pendentes. Convites e recuperação de senha com SMTP configurável continuam pendentes. As strings das telas entregues estão disponíveis nos 25 locales; revisão humana das traduções é um gate de produção. Acesso/plano/região CockroachDB Cloud, backups, restauração, matrizes jurídica/fiscal por mercado e prontidão comercial continuam como gates dos requisitos 1.5.

Por decisão de produto, a emissão de NFC-e modelo 65 para o Brasil agora faz parte do MVP. A confirmação da venda baixa o estoque e registra os pagamentos na mesma transação. Se o documento fiscal for exigido, a venda fica pendente de autorização e bloqueia o fechamento do caixa até a situação fiscal ser resolvida. A integração com SEFAZ e a tela que informa que os outros países ainda estão em desenvolvimento estão planejadas, mas ainda não implementadas. A página de [documentação do projeto](docs/index.md) reúne o estado por área, capturas Playwright, referências ao código e o plano fiscal.

`docker compose down --volumes` remove o banco local, os certificados e os dados de desenvolvimento.
