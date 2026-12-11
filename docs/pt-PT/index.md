---
title: Pure ERP — documentação do MVP
layout: default
lang: pt-PT
---

{% include docs-controls.html locale="pt-PT" language_label="Idioma" theme_label="Tema" system_label="Sistema" light_label="Claro" dark_label="Escuro" %}

# Pure ERP

Esta documentação descreve as funcionalidades já disponíveis, as referências ao código e o trabalho ainda necessário para o MVP. As capturas mostram a aplicação com dados de demonstração.

## Estado actual

- **Base e acesso:** Go, Connect, Protocol Buffers, Angular Material e CockroachDB com TLS. Início de sessão, selecção da loja depois da validação da palavra-passe, revalidação da adesão, TOTP obrigatório para administradores e permissões verificadas pela API. As novas palavras-passe têm pelo menos 12 caracteres. Os convites e a recuperação de palavra-passe ainda não estão implementados; o SMTP será configurável.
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

O CI executa testes Go, testes unitários Angular e Playwright. Os testes no browser usam uma API simulada; não comprovam transacções CockroachDB nem autorização real da autoridade tributária. Faltam testes de vendas concorrentes, verificações adversariais do isolamento entre tenants e um ensaio de recuperação de cópia de segurança. Também falta a medição automática do contraste WCAG 2.2 AA.

As vendas ainda não alteram o saldo da caixa. O serviço impede o fecho se o contador de documentos fiscais por resolver for superior a zero, mas o futuro fluxo de vendas e documentos ainda não actualiza esse contador. A NFC-e brasileira e o aviso para os outros países estão planeados, não implementados.

## Plano actual do MVP

1. Ligar vendas e estados fiscais ao saldo e ao fecho da caixa; os pedidos e as aprovações já funcionam.
2. Implementar vendas internas com carrinho, preço recalculado no servidor, pagamentos divididos, idempotência e baixa atómica de stock.
3. As devoluções estão implementadas na API e em `/sales`: registam o motivo e as quantidades para revenda ou abate; só o administrador aprova reembolsos até ao valor recebido.
4. Implementar NFC-e modelo 65 no Brasil: dados fiscais validados pelo contabilista, certificado e CSC protegidos, geração e assinatura XML, homologação em São Paulo, respostas e rejeições SEFAZ, arquivo de XML/protocolo, DANFE com QR, cancelamento e contingência permitida pelo estado.
5. Nos outros países, indicar que a emissão fiscal está em desenvolvimento e manter a função desactivada; avaliar as integrações nacionais depois do MVP.
6. Criar catálogo público responsivo e fila interna de pedidos de reposição.
7. Acrescentar painel, relatórios de vendas/caixa/stock, importação e exportação CSV, convites e recuperação de palavra-passe por SMTP configurável.
8. Antes do lançamento, testar concorrência e isolamento, rever traduções e acessibilidade, demonstrar cópia/restauro e validar privacidade e procedimentos fiscais brasileiros.

[Idiomas oficiais da UE](https://european-union.europa.eu/principles-countries-history/languages_en) · [Código-fonte](https://github.com/PuraFome/Pure-ERP) · [Documentação principal em português do Brasil]({{ '/' | relative_url }})


