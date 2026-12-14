---
title: Pure ERP — documentação do MVP
layout: default
lang: pt-PT
---

{% include docs-controls.html locale="pt-PT" language_label="Idioma" theme_label="Tema" system_label="Sistema" light_label="Claro" dark_label="Escuro" %}

# Pure ERP

Esta documentação descreve as funcionalidades já disponíveis, as referências ao código e o trabalho ainda necessário para o MVP. As capturas mostram a aplicação com dados de demonstração.

> Página em revisão, pendente de validação por um revisor nativo de português europeu. O estado oficial e actualizado do MVP está na [documentação principal em português do Brasil]({{ '/' | relative_url }}).

## Estado actual

- **Base e acesso:** Go, Connect, Protocol Buffers, Angular Material e CockroachDB com TLS. Início de sessão, selecção da loja depois da validação da palavra-passe, revalidação da adesão, TOTP obrigatório para administradores e permissões verificadas pela API. As novas palavras-passe têm pelo menos 12 caracteres. Os convites e a recuperação da palavra-passe usam tokens de utilização única; a entrega depende da configuração de SMTP em produção.
- **Categorias e produtos:** criação e edição de categorias; pesquisa, edição, activação e desactivação de produtos. O preço de venda é obrigatório, incluindo zero. Imagens JPG, PNG e WebP até 5 MB. As alterações ficam registadas na auditoria.
- **Stock:** saldo inicial, entradas, correcções por contagem física, registo imutável de movimentos, histórico e reconciliação. Uma redução exige um administrador; o stock negativo é recusado. Chaves de idempotência protegem as operações de escrita.
- **Caixas:** o administrador regista terminais físicos nas Definições. Administradores e vendedores consultam terminais activos e podem abrir ou fechar uma sessão; cada terminal só pode ter uma sessão aberta. Só o administrador pode lançar directamente um reforço ou levantamento. O vendedor pode pedir um reforço ou levantamento; o administrador aprova ou rejeita o pedido. Um pedido pendente impede o fecho da caixa.
- **Interface:** rotas `/catalog/categories`, `/catalog/products`, `/inventory`, `/settings/cash-registers` e `/cash`. A aplicação suporta 25 idiomas: os 24 idiomas oficiais da UE e português do Brasil. Por omissão, o tema segue o sistema; também se pode escolher claro ou escuro e guardar a opção.

**Referências ao código:** [app.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/app.ts) · [catalog](https://github.com/PuraFome/Pure-ERP/tree/main/internal/catalog) · [inventory](https://github.com/PuraFome/Pure-ERP/tree/main/internal/inventory) · [cash](https://github.com/PuraFome/Pure-ERP/tree/main/internal/sales)

## Ecrãs

{% include docs-screenshot.html locale="pt-PT" screen="categories" alt="Categorias" light_label="Claro" dark_label="Escuro" %}

{% include docs-screenshot.html locale="pt-PT" screen="products" alt="Produtos" light_label="Claro" dark_label="Escuro" %}

{% include docs-screenshot.html locale="pt-PT" screen="inventory" alt="Stock" light_label="Claro" dark_label="Escuro" %}

{% include docs-screenshot.html locale="pt-PT" screen="cash-registers" alt="Terminais de caixa" light_label="Claro" dark_label="Escuro" %}

{% include docs-screenshot.html locale="pt-PT" screen="cash-session" alt="Sessão de caixa aberta" light_label="Claro" dark_label="Escuro" %}

{% include docs-screenshot.html locale="pt-PT" screen="sales" alt="Ecrã de vendas" light_label="Claro" dark_label="Escuro" %}

A devolução pode ser parcial ou total. Só os artigos aprovados para revenda regressam ao stock; o reembolso não pode exceder os pagamentos recebidos e requer aprovação do administrador.

As vendas são registadas numa sessão de caixa aberta. Os pagamentos podem ser divididos; o recibo não é um documento fiscal.

## Testes e limitações

Na validação local de 14/12/2026, a suíte Go passou no Docker com CockroachDB e sem skips; `go vet` passou. Angular teve 113 testes aprovados; Playwright teve 97 aprovados e um cenário ignorado por depender de credenciais da API real. O teste do link para saltar a navegação verifica Tab/Enter e os rótulos nos 25 locales. O GitHub Actions [run 117](https://github.com/PuraFome/Pure-ERP/actions/runs/49277384654) passou nos jobs de integração e da pipeline principal no commit `cec309b`, incluindo a auditoria da role `runtime` e o teste do link de navegação. Os testes de browser usam maioritariamente uma API simulada e não substituem validação no cluster de produção nem homologação fiscal.

As vendas concluídas actualizam o total recebido em numerário na sessão de caixa. A demonstração `/fiscal-demo` apresenta apenas dados fictícios e um aviso persistente; não transmite documentos. A emissão fiscal real está fora deste MVP. Os testes de isolamento cobrem os handlers de catálogo, stock, caixa, vendas, relatórios e perfil fiscal; a prova de backup/restauro no ambiente de produção continua pendente.

## Plano actual do MVP

1. Vendas internas com carrinho, preço validado no servidor, pagamentos divididos, idempotência e baixa atómica de stock estão implementadas.
2. O resumo diário, os filtros e as exportações de vendas/caixa/stock foram implementados e testados.
3. As devoluções estão implementadas na API e em `/sales`: registam o motivo e as quantidades para revenda ou abate; só o administrador aprova reembolsos até ao valor recebido.
4. O catálogo público e a fila de pedidos estão implementados; os contactos são anonimizados após o prazo de retenção configurado, de 90 dias por omissão.
5. A exportação JSON e o encerramento lógico do tenant estão implementados; a eliminação física aguarda política de retenção aprovada.
6. Antes do lançamento, concluir a revisão adversarial do isolamento entre tenants e validar backup/restauro no ambiente de produção.
7. Configurar infraestrutura, domínio, SMTP, armazenamento persistente, segredos, sondas de saúde e alertas.
8. Obter aprovação jurídica e operacional; concluir a revisão humana de acessibilidade, traduções do idioma piloto e roteiro de aceitação.

[Idiomas oficiais da UE](https://european-union.europa.eu/principles-countries-history/languages_en) · [Código-fonte](https://github.com/PuraFome/Pure-ERP) · [Documentação principal em português do Brasil]({{ '/' | relative_url }})


