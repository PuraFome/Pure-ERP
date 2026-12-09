---
title: Pure ERP — documentação do MVP
layout: default
---

# Pure ERP

O Pure ERP está sendo desenvolvido para organizar produtos, registrar o estoque e apoiar o ciclo de vendas de uma loja. Esta página acompanha o que já funciona, o que ainda falta e onde cada parte está implementada no repositório.

## O que já funciona

O ambiente local usa Docker Compose, CockroachDB com TLS e uma role separada para migrações. O backend é Go com Connect e Protocol Buffers; o frontend usa Angular Material. As rotas protegidas exigem sessão e as operações tenant-scoped usam transações serializáveis com Row-Level Security.

| Área | Estado atual | Código principal |
| --- | --- | --- |
| Login, sessão, seleção de loja e TOTP de administradores | Implementados; criação de usuários por convite e envio de e-mails ainda pendentes | [IdentityService](https://github.com/PuraFome/Pure-ERP/blob/main/internal/auth/identity.go), [rotas da API](https://github.com/PuraFome/Pure-ERP/blob/main/cmd/api/main.go) |
| Categorias | Listagem, criação e alteração de estado | [tela](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/catalog/categories.page.ts), [serviço de catálogo](https://github.com/PuraFome/Pure-ERP/blob/main/internal/catalog/service.go) |
| Produtos | Cadastro, busca, edição, inativação, preço e imagem local até 5 MB | [tela](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/catalog/products.page.ts), [serviço de catálogo](https://github.com/PuraFome/Pure-ERP/blob/main/internal/catalog/service.go) |
| Estoque | Saldo inicial, entrada, ajuste por contagem, histórico e reconciliação | [tela](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/inventory/inventory.page.ts), [serviço](https://github.com/PuraFome/Pure-ERP/blob/main/internal/inventory/service.go), [migração do ledger](https://github.com/PuraFome/Pure-ERP/blob/main/internal/migrate/migrations/000008_inventory_ledger.sql) |
| Terminais de caixa | Administrador cadastra, renomeia e desativa terminais; vendedor consulta os ativos; uma sessão simultânea por terminal | [tela](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/cash/cash-registers.page.ts), [API e persistência](https://github.com/PuraFome/Pure-ERP/blob/main/internal/sales/cash_register_service.go), [migração](https://github.com/PuraFome/Pure-ERP/blob/main/internal/migrate/migrations/000011_cash_registers.sql) |
| Sessões de caixa | Abertura e fechamento pelo operador em cada terminal; somente admin lança suprimentos e retiradas. Solicitação e aprovação em duas etapas e ligação com eventos fiscais ainda estão pendentes | [tela](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/cash/cash-session.page.ts), [serviço e transações](https://github.com/PuraFome/Pure-ERP/blob/main/internal/sales/cash_session_service.go), [migração](https://github.com/PuraFome/Pure-ERP/blob/main/internal/migrate/migrations/000012_cash_movements.sql) |
| Temas e idiomas | Alternância claro/escuro/sistema e interface preparada para 25 locales | [shell da aplicação](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/app.ts), [locales](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/locale-translations.ts) |

As rotas atuais são `/catalog/categories`, `/catalog/products`, `/inventory`, `/settings/cash-registers` e `/cash`. A API revalida a função do usuário, mesmo quando o frontend oculta ações sem permissão. O estoque não aceita saldo negativo; os movimentos confirmados são imutáveis e as chaves de idempotência impedem duplicação em repetição da mesma operação. O admin configura cada caixa físico em Configurações; o operador abre e fecha sua sessão no terminal selecionado. O banco impede mais de uma sessão aberta por terminal, enquanto terminais diferentes podem operar em paralelo.

## Telas atuais

As imagens abaixo foram capturadas pelo Playwright com dados simulados. Elas mostram a interface em tema claro; os testes também percorrem temas e idiomas.

### Categorias

![Tela de categorias do Pure ERP](screenshots/categories.png)

### Produtos

![Tela de produtos do Pure ERP](screenshots/products.png)

### Estoque

![Tela de estoque do Pure ERP](screenshots/inventory.png)

### Terminais de caixa

![Configuração dos terminais de caixa](screenshots/cash-registers.png)

O admin mantém os códigos e nomes dos terminais em `/settings/cash-registers`. Um terminal com sessão aberta não pode ser desativado. A regra de sessão única é reforçada por índice único no banco, além da validação da API.

### Sessão de caixa

![Abertura e resumo de sessão de caixa](screenshots/cash-session.png)

Na rota `/cash`, admin e vendedor abrem ou fecham a sessão do terminal físico escolhido. Somente admin pode lançar suprimentos e retiradas manuais; cada movimento exige valor e justificativa e fica associado ao operador. Ainda não existe uma solicitação pendente que o admin aprove separadamente. O fechamento compara o valor contado com o esperado e registra a diferença. A API verifica o contador de documentos fiscais pendentes, mas vendas e eventos fiscais ainda não atualizam esse contador.

A rota e suas permissões são cobertas em [cash-session.spec.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/e2e/cash-session.spec.ts), além dos testes unitários do componente. Os E2E usam API simulada; eles não validam transações contra o CockroachDB.

O teste que gera as imagens está em [docs-screenshots.spec.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/e2e/docs-screenshots.spec.ts). Os fluxos de navegador estão em [catalog.spec.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/e2e/catalog.spec.ts), [products.spec.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/e2e/products.spec.ts), [inventory.spec.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/e2e/inventory.spec.ts), [cash-registers.spec.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/e2e/cash-registers.spec.ts) e [cash-session.spec.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/e2e/cash-session.spec.ts).

## Testes e limites da validação atual

O projeto tem testes unitários Go e Angular, além de testes E2E Playwright. Os fluxos de navegador usam uma API simulada para que cadastro, permissões, temas e idiomas possam rodar sem dados de clientes ou certificados fiscais.

O cenário de integração real do produto é opcional e precisa das variáveis `PURE_ERP_TEST_EMAIL` e `PURE_ERP_TEST_PASSWORD`. Ainda faltam testes de integração de vendas e estoque concorrente contra CockroachDB, testes adversariais de isolamento entre tenants nas tabelas de domínio e um teste de restauração de backup. Esses itens são gates antes de piloto ou lançamento.

Os testes visuais atuais verificam legibilidade básica e alternância de tema. A medição automatizada de contraste segundo WCAG 2.2 AA e a revisão humana das traduções continuam pendentes. O build também registra o fallback dos dados de locale `pt-BR` para `pt` e um bundle inicial acima do orçamento configurado; esses avisos não impedem o build.

Na revisão do repositório, encontrei dois desvios de validação e corrigi ambos nesta etapa: a CI compilava o Go e o Angular, mas não executava os testes; e a tela de produtos não tinha cobertura Playwright dos 25 idiomas. O workflow agora roda testes Go, testes unitários Angular e E2E, e a rota de produtos passou a ser verificada em todos os locales. Permanecem pendentes a medição WCAG e os testes de domínio contra um CockroachDB com concorrência real.

## Próxima etapa: vendas e NFC-e no Brasil

O cadastro de terminais e a abertura/fechamento de sessões estão implementados. A próxima etapa é implementar vendas com TDD: composição do carrinho, cálculo de total no servidor, validação agregada de quantidades repetidas, pagamentos divididos, idempotência, baixa de estoque atômica, devolução, reaproveitamento ou descarte de itens e reembolso.

Também foi decidido incluir no MVP a emissão de **NFC-e modelo 65 no Brasil**, para operações que possam usar esse documento conforme a situação do contribuinte e a regra da UF. **São Paulo será a primeira UF de homologação.** O admin cadastrará dados e códigos fiscais dos produtos fornecidos e validados pelo contador; o ERP não escolherá enquadramentos tributários por conta própria. A integração será feita com base nos manuais e serviços oficiais da NF-e/SEFAZ. Uma operação que exija outro documento, como a NF-e modelo 55, não poderá ser tratada como NFC-e. Para os outros países, a interface deverá avisar que a emissão fiscal ainda está em desenvolvimento e impedir sua ativação.

A emissão não é uma chamada genérica com uma única chave. A SEFAZ exige credenciamento e certificado digital do contribuinte; a NFC-e também usa o CSC e identificador próprios da empresa na UF, inclusive para montar o QR Code. O provisionamento atual não coleta esses dados e o cadastro de produtos ainda não tem os atributos fiscais necessários. Isso precisa ser tratado em uma configuração fiscal por empresa, com segredos protegidos no servidor e regras revisadas para a UF habilitada. Consulte o [Portal da NF-e](https://www.nfe.fazenda.gov.br/portal/principal.aspx), a [lista oficial de manuais da NF-e e NFC-e](https://www.nfe.fazenda.gov.br/portal/listaConteudo.aspx?AspxAutoDetectCookieSupport=1&tipoConteudo=ndIjl+iEFdE%3D) e o [manual do DANFE NFC-e e QR Code](https://www.nfe.fazenda.gov.br/portal/exibirArquivo.aspx?AspxAutoDetectCookieSupport=1&conteudo=Dw3K4SSf2zg%3D).

O caminho de emissão deve cobrir geração e assinatura do XML, envio em homologação/produção, consulta do resultado, tratamento de rejeição, armazenamento do XML autorizado e protocolo, impressão ou download do DANFE NFC-e com QR Code, cancelamento e contingência autorizada para a UF. A contingência off-line precisa gerar fila de transmissão e obedecer ao prazo definido pelo Fisco; a documentação nacional diz que cada UF decide se permite essa modalidade. A venda, o pagamento, o documento fiscal e a movimentação de estoque precisam manter estados auditáveis e idempotentes mesmo quando a SEFAZ estiver indisponível. A integração direta exige homologação e dados fiscais válidos; os testes Playwright simulados não comprovam autorização fiscal real. Consulte o [manual oficial de contingência NFC-e](https://www.nfe.fazenda.gov.br/portal/exibirArquivo.aspx?AspxAutoDetectCookieSupport=1&conteudo=fMhAfsQfE+M%3D).

### Plano fiscal após o primeiro fluxo

1. Validar o fluxo NFC-e em SP com dados de empresa e credenciais de teste válidos.
2. Completar a emissão NFC-e, seus eventos, contingência permitida em SP, DANFE e controles de credenciais no MVP.
3. Definir e implementar os documentos brasileiros restantes que o produto passar a suportar, como NF-e modelo 55; NFS-e fica fora do fluxo atual de venda de mercadorias.
4. Depois do MVP, avaliar as integrações e obrigações fiscais de cada país habilitado. A interface mantém os demais países como “em desenvolvimento” até haver aprovação jurídica, fiscal e operacional para cada mercado.

## Ainda fora do MVP implementado

Vendas, fluxo explícito de aprovação de suprimento/retirada, emissão NFC-e, catálogo público, solicitações de reposição, painel e relatórios, exportação CSV, importação CSV e convites/recuperação por e-mail ainda não estão concluídos. O cadastro do tenant continua manual. A infraestrutura local não substitui a escolha de região/plano CockroachDB Cloud, backups, restauração, monitoramento ou revisão fiscal e jurídica.

A implementação parte dos requisitos v1.5 fornecidos para o desenvolvimento. As decisões posteriores sobre NFC-e no Brasil e aviso para os demais países atualizam o plano fiscal inicial.
