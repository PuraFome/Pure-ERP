---
title: Pure ERP — documentação do MVP
layout: default
lang: pt-BR
---

{% include docs-controls.html locale="pt-BR" language_label="Idioma" theme_label="Tema" system_label="Sistema" light_label="Claro" dark_label="Escuro" %}

# Pure ERP

Esta página registra o que já funciona no ERP, como cada parte foi implementada e o que ainda falta para o MVP. As imagens mostram telas reais da aplicação com dados de demonstração; os links apontam para os arquivos do repositório.

O seletor acima abre a documentação nos 24 idiomas oficiais da União Europeia e em português do Brasil. O tema segue a preferência do sistema por padrão; também é possível escolher claro ou escuro. A escolha fica salva neste navegador.

## Estado da implementação

| Área | O que está implementado | O que ainda falta |
| --- | --- | --- |
| Fundação e segurança | Go, Connect, Protocol Buffers, Angular Material e CockroachDB com TLS. Tenant obtido de membership autenticada; RLS forçada nas tabelas tenant-scoped; transações `SERIALIZABLE`; proteção CSRF, senha Argon2id e sessão opaca em cookie. A prova local do [backup e restauração](backup-restore.md) passou nas 33 tabelas públicas no CockroachDB v26.2.0. | Comprovar armazenamento, retenção, RPO/RTO e restauração no cluster de produção escolhido; análise de ameaças e medição de contraste WCAG 2.2 AA. |
| Acesso | Login, seleção da loja após validar senha, revalidação de membership, TOTP obrigatório para admins, controle de sessão e permissões aplicadas no servidor. Convites e recuperação incluem API, telas, tokens de uso único, limites de tentativas e revogação de sessões. | Configurar e validar credenciais e domínio SMTP de produção. |
| Categorias e produtos | CRUD de categorias; cadastro, busca por nome/SKU/código de barras, edição, ativação e inativação de produtos; barcode opcional e único por tenant; preço obrigatório (inclusive R$ 0,00); imagem opcional JPG/PNG/WebP de até 5 MB; importação CSV de produtos e saldos iniciais com prévia sem gravação e confirmação atômica; trilha de auditoria. | Revisão operacional dos textos legais. |
| Catálogo público | Disponível em `/store/{slug}` sem conta. Administrador/estoque publica cada produto explicitamente; padrão desligado. Apenas produto ativo/publicado, nome, descrição, categoria ativa, imagem, preço e disponibilidade booleana são expostos. | Formulário de solicitação e fila interna virão depois de concluir rate limit distribuído, aviso/retensão de contato e isolamento público; não reservar estoque nem prometer reposição. |
| Estoque | Saldo inicial, entrada, ajuste por contagem, ledger imutável, projeção, histórico paginado e reconciliação. Ajustes que reduzem saldo exigem admin; saldo negativo é recusado. Chaves de idempotência protegem gravações. | Teste de concorrência real contra CockroachDB e fluxo completo de solicitação/aprovação para exceções autorizadas. |
| Terminais e sessões de caixa | Admin cadastra terminais em Configurações. Admin e vendedor consultam terminais ativos e abrem/fecham uma sessão por terminal. O banco permite caixas diferentes em paralelo e impede duas sessões abertas no mesmo terminal. Vendedor solicita suprimento ou retirada; admin aprova ou rejeita. Pedidos pendentes bloqueiam o fechamento. O serviço de venda atualiza o total recebido em dinheiro e incrementa o contador fiscal na mesma transação. | A integração SEFAZ ainda não atualiza estados fiscais. |
| Vendas | `SalesService.CompleteSale` valida preços confirmados, unidades, saldo e pagamentos; idempotência cobre retries. Venda, itens, pagamentos, ledger de estoque, saldo projetado, caixa e auditoria são gravados em uma transação serializável tenant-scoped. A rota `/sales` oferece busca por nome/SKU/código de barras, carrinho, pagamentos divididos, histórico filtrável e recibo não fiscal imprimível. Devoluções parciais/totais registram quantidades revendáveis ou descartadas, repõem somente o que pode voltar ao estoque e limitam o reembolso aos pagamentos recebidos; reembolsos pendentes exigem aprovação do admin. | Autorização/cancelamento/contingência fiscal; transições que resolvem o contador fiscal. |
| Relatórios e exportação | API Connect e tela `/reports`: resumo diário administrativo, exportações CSV de produtos, saldos, movimentos e vendas/devoluções, filtros de vendas por data/estado/meio, permissões por perfil, resumo e downloads verificados no CockroachDB e no Playwright, mensagens cobertas nos 25 locales. | Revisão nativa das traduções e validação WCAG antes do lançamento. |
| Interface | Rotas internas para categorias, produtos, estoque, terminais, sessão de caixa e vendas. Preferência de tema sistema/claro/escuro persistida. Formatação e leitura monetária são compartilhadas entre as telas e usam unidades menores exatas, sem conversão por ponto flutuante. A aplicação tem 25 locales: as 24 línguas oficiais da UE e português do Brasil. | Revisão linguística nativa e validação WCAG em cada idioma. |

## Rotas e código

| Rota | Acesso e comportamento | Referências |
| --- | --- | --- |
| `/` | Login, escolha de tenant, TOTP e painel de boas-vindas | [App Angular](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/app.ts), [IdentityService](https://github.com/PuraFome/Pure-ERP/blob/main/internal/auth/identity.go) |
| `/catalog/categories` | Estoque e admin consultam categorias; perfis autorizados criam e alteram | [Tela](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/catalog/categories.page.ts), [serviço](https://github.com/PuraFome/Pure-ERP/blob/main/internal/catalog/service.go) |
| `/catalog/products` | Cadastro, busca, edição, preço, imagem, estado e importação CSV inicial (admin) | [Tela](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/catalog/products.page.ts), [serviço](https://github.com/PuraFome/Pure-ERP/blob/main/internal/catalog/service.go), [importação CSV](https://github.com/PuraFome/Pure-ERP/blob/main/internal/catalog/csv_import_service.go) |
| `/inventory` | Saldo, movimentos, histórico e reconciliação | [Tela](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/inventory/inventory.page.ts), [serviço](https://github.com/PuraFome/Pure-ERP/blob/main/internal/inventory/service.go) |
| `/settings/cash-registers` | Admin cadastra, renomeia e inativa terminais; vendedor consulta os ativos | [Tela](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/cash/cash-registers.page.ts), [API](https://github.com/PuraFome/Pure-ERP/blob/main/internal/sales/cash_register_service.go) |
| `/cash` | Admin e vendedor abrem/fecham sessão; ajustes manuais são exclusivos do admin | [Tela](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/cash/cash-session.page.ts), [API](https://github.com/PuraFome/Pure-ERP/blob/main/internal/sales/cash_session_service.go) |
| `/sales` | Admin e vendedor registram venda em sessão aberta, consultam preço/estoque e imprimem recibo não fiscal. Fora do Brasil, exibe aviso localizado de que emissão fiscal integrada está em desenvolvimento; não oferece emissão. | [Tela](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/sales/sales.page.ts), [API](https://github.com/PuraFome/Pure-ERP/blob/main/internal/sales/sale_service.go) |
| `/reports` | Admin vê resumo diário; admin, estoque e vendas veem os exports CSV autorizados; vendas pode filtrar período, estado e meio | [Tela](../web/src/app/reports/reports.page.ts), [testes Playwright](../web/e2e/reports.spec.ts), [contrato](https://github.com/PuraFome/Pure-ERP/blob/main/proto/stock/v1/reports.proto), [API](https://github.com/PuraFome/Pure-ERP/blob/main/internal/reports/service.go) |
| `/settings/access` | Admin envia convites de função individual por e-mail | [Tela](../web/src/app/auth/access.page.ts), [teste Playwright](../web/e2e/account-access.spec.ts) |
| `/invite/{tenantId}` | Aceita convite, cria conta ou adiciona perfil à conta existente | [Tela](../web/src/app/auth/invite.page.ts), [API](https://github.com/PuraFome/Pure-ERP/blob/main/internal/auth/account.go) |
| `/reset-password` | Solicita link sem revelar se o e-mail tem conta; o token abre a troca de senha | [Tela](../web/src/app/auth/recovery.page.ts), [API](https://github.com/PuraFome/Pure-ERP/blob/main/internal/auth/account.go) |
| `/store/{slug}` | Catálogo público somente leitura, sem login, com publicação explícita e estoque exibido como disponível/indisponível | [Tela pública](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/public-catalog/public-catalog.page.ts), [API](https://github.com/PuraFome/Pure-ERP/blob/main/internal/catalog/public.go) |

As telas de acesso são carregadas sob demanda nas rotas correspondentes. A autorização para convidar e exportar é sempre conferida novamente pela API.

A aplicação revalida cada perfil na API. Ocultar um botão na interface não concede nem substitui autorização. Operações de domínio usam o tenant da membership autenticada e Row-Level Security; IDs de rota ou payload não escolhem o tenant.

### Acesso — contrato de convites e recuperação

Somente admin pode convidar um usuário para o tenant ativo e escolher um único perfil (`admin`, `stock` ou `sales`). O convite é enviado ao e-mail normalizado com token opaco de uso único, armazenado somente como hash e válido por 24 horas. O aceite cria a conta com nome e senha quando o e-mail ainda não existe ou adiciona a membership e o perfil à conta existente; o token só pode ser consumido uma vez. Um convite expirado ou já usado não altera conta nem permissões.

A solicitação de recuperação sempre apresenta a mesma resposta, tenha o e-mail uma conta elegível ou não. O link de redefinição usa token de uso único armazenado como hash, expira em uma hora e, ao confirmar a nova senha (mínimo de 12 caracteres), consome todos os links pendentes e revoga as sessões existentes. Limites por endereço de rede e e-mail reduzem abuso; respostas e logs não revelam a existência de uma conta.

O envio usa SMTP configurável por `SMTP_HOST`, `SMTP_PORT`, `SMTP_FROM`, `SMTP_USERNAME` e `SMTP_PASSWORD`, exigindo STARTTLS. Sem SMTP configurado, convites falham sem gravar token e a recuperação continua retornando a resposta neutra, sem criar um link inutilizável. O SMTP de produção continua dependendo das credenciais e do domínio fornecidos pelo operador.

### Importação inicial por CSV

A importação está disponível em `/catalog/products` somente para administradores, pois o lote define preços e saldo de abertura. O arquivo UTF-8 usa cabeçalho obrigatório e estável `sku,name,description,category,price,initial_quantity,low_stock_threshold,barcode,content_locale`: `sku`, `name`, `price` e `initial_quantity` são obrigatórios; categoria é o nome de uma categoria já existente; limite, código de barras, descrição e locale podem ficar vazios; locale vazio usa o locale padrão da empresa. O preço usa ponto decimal, respeita a moeda e escala configuradas para o tenant, e o saldo é inteiro não negativo. Produtos importados ficam ativos e não são publicados no catálogo público automaticamente.

A prévia não grava dados e apresenta erro por linha/campo, incluindo cabeçalho ausente, SKU/código de barras duplicado no arquivo ou já existente, categoria desconhecida, preço inválido e quantidade inválida. O limite do lote é 2 MB e 1.000 linhas de dados. A confirmação revalida o conteúdo no servidor e só grava se todas as linhas forem válidas. Produtos, saldos, movimentos de abertura, auditoria e chave de idempotência pertencem à mesma transação; qualquer erro desfaz o lote inteiro. Repetir a confirmação com a mesma chave e conteúdo retorna o resultado original; usar a mesma chave com conteúdo diferente é recusado. O parser e a transação têm testes unitários e de integração; o fluxo de navegador testa prévia, confirmação e acesso administrativo.

## Telas atuais

As imagens são capturadas pelo Playwright nos temas claro e escuro, em cada idioma disponível, após os dados de cada tela carregarem. Use os botões junto de cada imagem para comparar os temas.

### Categorias

{% include docs-screenshot.html locale="pt-BR" screen="categories" alt="Tela de categorias" light_label="Claro" dark_label="Escuro" %}

### Produtos

{% include docs-screenshot.html locale="pt-BR" screen="products" alt="Tela de produtos" light_label="Claro" dark_label="Escuro" %}

### Estoque

{% include docs-screenshot.html locale="pt-BR" screen="inventory" alt="Tela de estoque com produto e formulário de movimento carregados" light_label="Claro" dark_label="Escuro" %}

### Terminais de caixa

{% include docs-screenshot.html locale="pt-BR" screen="cash-registers" alt="Configuração dos terminais de caixa" light_label="Claro" dark_label="Escuro" %}

O admin mantém os códigos e nomes dos terminais em `/settings/cash-registers`. Um terminal com sessão aberta não pode ser inativado. Um índice único no banco reforça a regra de sessão única.

### Sessão de caixa

{% include docs-screenshot.html locale="pt-BR" screen="cash-session" alt="Sessão de caixa aberta com fundo e dinheiro esperado" light_label="Claro" dark_label="Escuro" %}

Na rota `/cash`, admin e vendedor iniciam e fecham a sessão do terminal escolhido. O valor contado é comparado ao esperado e a diferença fica registrada. O vendedor solicita suprimento ou retirada com justificativa. O admin aprova ou rejeita; na aprovação, a decisão e o lançamento são gravados juntos. Enquanto houver pedido pendente, a sessão não pode ser fechada. O admin também pode lançar um movimento diretamente. O serviço bloqueia o fechamento quando `unresolved_fiscal_documents` é maior que zero; a venda incrementa esse contador quando a configuração fiscal da empresa exige documento. A autorização do documento e a resolução do contador ainda não foram implementadas. Código: [serviço de caixa](https://github.com/PuraFome/Pure-ERP/blob/main/internal/sales/cash_session_service.go), [transação de aprovação](https://github.com/PuraFome/Pure-ERP/blob/main/internal/sales/cash_movement_request_store.go) e [migração](https://github.com/PuraFome/Pure-ERP/blob/main/internal/migrate/migrations/000013_cash_movement_requests.sql).

O teste que gera as imagens está em [docs-screenshots.spec.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/e2e/docs-screenshots.spec.ts). Os fluxos Playwright estão em [catalog.spec.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/e2e/catalog.spec.ts), [products.spec.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/e2e/products.spec.ts), [inventory.spec.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/e2e/inventory.spec.ts), [cash-registers.spec.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/e2e/cash-registers.spec.ts) e [cash-session.spec.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/e2e/cash-session.spec.ts).

### Vendas

{% include docs-screenshot.html locale="pt-BR" screen="sales" alt="Tela de vendas com produtos, carrinho e pagamentos" light_label="Claro" dark_label="Escuro" %}

Em `/sales`, admin e vendedor precisam de uma sessão de caixa aberta. A tela mostra preço e saldo atuais, exige unidades inteiras e aceita pagamentos divididos que somem o total. Se o preço mudar antes da confirmação, a tela busca o preço atual e pede confirmação explícita novamente. O recibo de impressão identifica a venda e avisa que não é documento fiscal. A busca por prefixo cobre nome, SKU e código de barras opcional.

O histórico permite filtrar vendas por texto e período. A devolução aceita quantidades parciais, separa itens revendáveis e descartados, registra o motivo e limita o reembolso ao valor recebido. O reembolso fica pendente até aprovação administrativa; estoque, pagamentos, caixa e auditoria são atualizados de forma transacional.

O fluxo Playwright de venda e devolução está em [sales.spec.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/e2e/sales.spec.ts); os testes da página cobrem quantidades inválidas, pagamentos divididos, preço alterado, reconfirmação, devolução parcial e aprovação do reembolso. As mensagens das telas estão disponíveis nos 25 locales. A identidade autenticada retorna o país configurado para o tenant em `country_code`; `/sales` mostra o aviso localizado para países diferentes de `BR`. O fluxo de identidade no CockroachDB verifica o país retornado e o Playwright cobre o aviso nos 25 locales. A integração fiscal com SEFAZ e qualquer ação de emissão continuam indisponíveis.

### Catálogo público

{% include docs-screenshot.html locale="pt-BR" screen="public-catalog" alt="Catálogo público com produtos publicados e disponibilidade sem quantidade exata" light_label="Claro" dark_label="Escuro" %}

O endereço `/store/{slug}` resolve somente tenants ativos. A tela não exige sessão. Por privacidade, produtos começam ocultos; admin ou estoque precisa marcar “Mostrar no catálogo público”. A resposta pública inclui somente produtos ativos e publicados, nome, descrição, categoria ativa, imagem, preço e um booleano de disponibilidade. SKU, código de barras, limite de estoque e saldo exato permanecem internos. A consulta é tenant-scoped/RLS e não mantém cache HTTP. O catálogo está disponível nos 25 locales. Solicitações de reposição ainda não são aceitas; antes disso faltam rate limit distribuído, aviso e prazo de retenção aprovados, além da fila interna com histórico.

O fluxo Playwright verifica acesso sem conta, ausência de quantidade exata, preço monetário exato e labels nos 25 locales em [public-catalog.spec.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/e2e/public-catalog.spec.ts). O teste de integração [public_integration_test.go](https://github.com/PuraFome/Pure-ERP/blob/main/internal/catalog/public_integration_test.go) confirma no CockroachDB que produtos não publicados não aparecem.

### Relatórios e exportação — contrato

O painel `/reports` será interno. A API fornece a administradores vendas concluídas no dia, valores brutos, reembolsos registrados e líquido, pagamentos por meio, situação das sessões de caixa e produtos abaixo do limite. Estoque vê apenas dados de catálogo e estoque; vendas vê dados de vendas e recebimentos. A consulta nunca mistura moedas/tenants e deriva o tenant da membership autenticada. Solicitações públicas não entram no painel enquanto o fluxo de privacidade e retenção não estiver aprovado.

Vendas podem ser filtradas por intervalo de datas, estado e meio de pagamento. A tela usa datas civis UTC: o início é inclusivo e o dia final escolhido é enviado como limite exclusivo do dia seguinte. Exportações CSV cobrem produtos, saldos atuais, movimentos e vendas/devoluções; cada endpoint aplica no servidor o mesmo escopo de leitura do respectivo domínio. Na exportação de vendas, `items_json` registra os itens originais e `returns_json` lista separadamente cada devolução, incluindo estado, motivo, valor e meio do reembolso e, por item, as quantidades devolvida, revendável e descartada. CSV é UTF-8 com BOM para planilhas comuns e campos com quoting RFC 4180. Campos de texto que começam com `=`, `+`, `-` ou `@`, inclusive após espaços, recebem prefixo seguro contra fórmulas; campos numéricos permanecem numéricos. Datas exportadas usam UTC ISO-8601 e valores monetários preservam moeda e escala configuradas. CSV e relatórios não calculam lucro, saldo bancário, conciliação, contabilidade nem apuração fiscal. Testes de integração no CockroachDB verificam o resumo, as exportações e os filtros. A suíte Playwright confirma downloads, filtros, permissões de admin/vendas e títulos nos 25 locales.

## Testes e limites

O [runbook de backup e restauração](backup-restore.md) registra o teste local: backup do banco e restauração em um banco temporário, com contagens iguais nas 33 tabelas públicas. O destino `nodelocal` serve apenas ao cluster de desenvolvimento; ele não demonstra armazenamento externo, retenção, criptografia, RPO/RTO nem restauração no ambiente de produção.

O CI confere a formatação dos arquivos Go rastreados pelo Git antes de compilar os serviços e executar os testes Go, os testes unitários Angular e os fluxos Playwright. Para reproduzir localmente dentro do container `workspace`, rode `docker compose exec -T workspace sh -c 'test -z "$(gofmt -l $(git ls-files "*.go"))"'`; para corrigir um arquivo, use `docker compose exec -T workspace gofmt -w caminho/do/arquivo.go`. Os fluxos de navegador simulam a API para validar telas, permissões, temas e locales sem usar dados de uma loja. As capturas de caixa e vendas iniciam com uma sessão aberta, catálogo e estoque simulados pela fixture para manter o mesmo estado em todas as navegações por locale; a tela ainda busca os dados de forma assíncrona, então as verificações aguardam o conteúdo antes de salvar as imagens. As capturas de locale são gravadas em arquivo temporário e substituídas ao final para evitar imagens incompletas durante o teste. O Dockerfile instala as bibliotecas Linux do Chromium; na primeira execução local, instale o navegador no volume `pure-erp_playwright-cache` com `docker compose run --rm --no-deps -v pure-erp_playwright-cache:/root/.cache/ms-playwright workspace npm exec --prefix web -- playwright install chromium`, e rode a suíte no mesmo volume. Os fluxos não substituem teste de integração das transações com CockroachDB nem autorização real na SEFAZ.

O Playwright também percorre as páginas de documentação nos 25 locales e alterna entre os temas do sistema, claro e escuro; as verificações incluem contraste de texto e a troca das capturas de tela. A medição automatizada da interface do ERP com axe-core está descrita no [plano de acessibilidade](accessibility.md); ela não substitui revisão manual com teclado e leitor de tela.

Os fluxos de pedidos de caixa, conclusão de venda, devolução e aprovação de reembolso têm testes de integração executáveis no CockroachDB local. Eles cobrem aprovação e lançamento atômicos, rejeição sem numerário, bloqueio por pedido pendente, venda e pagamentos idempotentes, baixa única de estoque, atualização do caixa, bloqueio fiscal, devolução idempotente, aprovação/reembolso transacionais e duas vendas paralelas pela última unidade. O cenário concorrente confirma uma única venda, uma recusa por saldo insuficiente e ledger/saldo consistentes. `TestCoreTenantIsolationDB` cria dois tenants com registros representativos nas 21 tabelas de domínio e verifica, em cada contexto, a leitura das linhas próprias e a invisibilidade das linhas e IDs do outro tenant. Também testa alterações e exclusões cruzadas, escrita com tenant alheio, ausência de contexto e join tenant-aware entre produto e saldo. `TestTenantTableRLSPoliciesDB` compara dinamicamente todas as colunas públicas `tenant_id` ao inventário, registra explicitamente as exceções de autenticação/spike e verifica nas 21 tabelas RLS habilitada e forçada, mais políticas `USING`/`WITH CHECK` ligadas ao contexto `application_name`. `TestReportsDB` chama os handlers HTTP de exportação nos dois tenants e confirma que cada CSV de produtos, saldos, movimentos e vendas/devoluções contém apenas seus próprios dados. `TestAccountInvitationsAndPasswordRecoveryDB` também verifica no CockroachDB local que `Authenticate` rejeita e revoga sessões quando o tenant está `suspended`, `closing` ou `provisioning`, e que reativar o tenant não restaura essas sessões. `TestPublicCatalogDB` chama o handler HTTP para dois tenants ativos e confirma que slug, moeda e produtos pertencem somente à empresa solicitada; o endpoint retorna `404` depois que o tenant é suspenso. **Lacuna restante:** o caso cruzado em `TestCashMovementRequestDB` usa um ID sintético sem tenant nem pedido existente; substituir por dois tenants reais para verificar a invisibilidade dos pedidos dos dois lados. A prova atual deste cenário é vacuosa. Ainda faltam outras verificações adversariais em handlers e a validação no cluster de produção.

As [regras de venda](https://github.com/PuraFome/Pure-ERP/blob/main/internal/sales/rules.go) verificam itens repetidos, preço confirmado e soma dos pagamentos. O [serviço de vendas](https://github.com/PuraFome/Pure-ERP/blob/main/internal/sales/sale_service.go) usa essas regras e grava venda, pagamentos, baixa de estoque e atualização do caixa juntos; a [migração 000014](https://github.com/PuraFome/Pure-ERP/blob/main/internal/migrate/migrations/000014_sales.sql) cria as tabelas com isolamento RLS. O contrato Connect está em [sales.proto](https://github.com/PuraFome/Pure-ERP/blob/main/proto/stock/v1/sales.proto). A [biblioteca monetária da interface](../web/src/app/money.ts) centraliza parsing e formatação exata por locale, com cobertura para protobuf `Money` e moedas sem casas decimais. A migração foi aplicada no CockroachDB local; os testes de venda e caixa passaram.

O backup/restauração local passou nas 33 tabelas públicas; falta repetir a prova no cluster de produção com destino externo, retenção e objetivos RPO/RTO aprovados. A auditoria axe-core passou em 17 avaliações das categorias, produtos, estoque, caixa, vendas, acesso, relatórios e catálogo público; incluiu tema escuro do sistema e viewports desktop/móvel. A suíte Playwright completa passou com 66 testes e um cenário de API real ignorado por depender de credenciais locais; percorreu acessibilidade, fluxos funcionais e traduções nos 25 locales. A revisão manual de teclado, leitor de tela e tradução segue pendente no [plano de acessibilidade](accessibility.md). O build Angular avisa que os dados de locale `pt-BR` usam o fallback `pt`, o bundle inicial supera o orçamento de aviso de 500 kB e a folha da tela de produtos supera o orçamento de aviso de 4 kB. O build falha acima de 1,1 MB no bundle inicial. As traduções da interface e desta documentação precisam de revisão nativa antes do lançamento.

### Venda concorrente pela última unidade: validada localmente

`TestSaleCompleteDB` usa o CockroachDB local e o serviço real de conclusão de venda: duas requisições paralelas, com chaves de idempotência diferentes, tentam vender a única unidade de um produto. O teste exige uma venda confirmada, uma resposta de estoque insuficiente, saldo final zero e exatamente um movimento de saída. A suíte completa passou com as integrações habilitadas, e esse cenário passou em dez execuções consecutivas. O teste só executa quando `DATABASE_URL` e `MIGRATOR_DATABASE_URL` estão configuradas; não substitui a futura matriz adversarial de isolamento entre tenants nem a validação do cluster Cloud de produção.

## Plano atual do MVP

1. **Ligar vendas ao caixa:** a gravação atualiza dinheiro recebido e contador fiscal pendente na transação da venda. Falta ligar autorização, rejeição e cancelamento fiscal à resolução do contador e ao fechamento.
2. **Vendas internas:** concluídas no backend e na interface. O serviço Connect valida unidades inteiras e preços reconfirmados, aceita pagamentos divididos com idempotência e grava venda, pagamentos, baixa de estoque e caixa de forma atômica. `/sales` oferece carrinho, histórico, recibo não fiscal e devolução parcial/total com reembolso aprovado por admin. Quando houver obrigação fiscal, a venda fica pendente e bloqueia o fechamento até a pendência ser resolvida.
3. **Devolução e reembolso:** concluído no backend e na tela `/sales`. A devolução pode ser parcial ou total, registra motivo, quantidade revendável ou descartada, repõe apenas itens revendáveis e exige aprovação administrativa para o reembolso, limitado aos pagamentos recebidos.
4. **NFC-e no Brasil:** configurar empresa, UF, certificado e CSC com segredos protegidos; usar os dados fiscais de produto fornecidos e validados pelo contador; implementar geração e assinatura do XML, homologação SP, autorização/consulta/rejeição, armazenamento de XML/protocolo, DANFE com QR Code, cancelamento e contingência permitida pela UF. O lançamento e o caixa devem refletir o estado fiscal.
5. **Outros países:** `/sales` mostra um aviso localizado, derivado do país configurado para o tenant, de que a emissão fiscal integrada está em desenvolvimento. Não oferece ação de emissão. Avaliar cada integração nacional depois do MVP.
6. **Catálogo e reposição:** catálogo público responsivo por slug e publicação opt-in concluído. Faltam formulário sem conta e fila interna com estado/histórico, somente após rate limit distribuído e aviso/retensão de privacidade. Não expor dados internos ou de clientes, não reservar estoque e não prometer prazo.
7. **Operação e relatórios:** painel e exportações CSV implementados conforme o contrato acima; importação inicial de catálogo por CSV concluída. Convites e recuperação de conta estão implementados; a operação de envio depende de configurar credenciais e domínio SMTP.
8. **Gate de lançamento:** ampliar os testes adversariais de isolamento e exportação, executar Playwright em telas e viewports suportados, revisar temas e traduções, medir acessibilidade WCAG 2.2 AA, validar backup/restore no cluster escolhido, privacidade, suporte e operação fiscal do Brasil.
