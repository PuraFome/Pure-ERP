# Acessibilidade

Este documento registra a verificação automatizada e os gates manuais de acessibilidade do MVP.

## Estado

Em 12 de dezembro de 2026, axe-core passou em 19 avaliações Playwright: categorias, produtos, estoque, caixa, vendas, demonstração fiscal, acesso, relatórios e catálogo público. A varredura da demo encontrou contraste insuficiente no selo “DEMO” em tema escuro; a cor foi ajustada para o token de superfície e a suíte de acessibilidade passou novamente. As rotas foram verificadas em claro/pt-BR e escuro/en-GB; o estoque também foi verificado com preferência escura do sistema. Relatórios passaram em 390×844 e 1280×800; no celular, também não houve overflow horizontal. A matriz de estoque, vendas e catálogo público passou em 390×844, 768×1024, 1440×900 e 640×450 (largura equivalente a 200% de zoom em 1280 px), sem overflow e com os controles essenciais visíveis. O cabeçalho global agora permite quebra de linha para evitar rolagem horizontal. A suíte E2E teve 80 aprovações e um teste da API real ignorado por depender de credenciais locais; os 100 testes unitários Angular passaram. Isso cobre os principais fluxos, mas não todas as permutações de rota, tema, viewport e idioma.

A primeira execução de axe-core pelas rotas autenticadas e pelo catálogo público encontrou uma violação séria compartilhada: o link `.brand` definia `aria-label="Pure ERP"`, mas o nome não incluía o texto visível. O rótulo redundante foi removido.

A primeira execução encontrou três problemas que foram corrigidos: contraste insuficiente do rosa primário no tema escuro, contraste de 4,17:1 no estado verde do estoque e divergência entre o texto visível “Editar” e o nome acessível localizado do botão. A execução final passou em todos os casos descritos acima. O link da marca também teve seu rótulo redundante removido após o primeiro scan.

O teste automatizado cobre as rotas principais de catálogo, estoque, caixa, vendas, demonstração fiscal, relatórios, acesso e catálogo público; temas claro e escuro; e os locales pt-BR e en-GB. Aguarda o carregamento dos dados da tela antes de avaliar o DOM. Violações WCAG 2.2 A/AA encontradas fazem o teste falhar, sem exceções silenciosas.

### Teclado e foco nos fluxos críticos

Os componentes da família usam links, botões, inputs e controles Angular Material em ordem natural do DOM; `web/src/styles.scss` aplica os indicadores fortes de foco do Material. Não há ordem positiva de `tabindex` nos fluxos verificados. A leitura de código em 12 de dezembro encontrou uma lacuna nas transições: ao concluir uma venda, o botão focado é substituído pelo recibo; ao abrir ou fechar uma sessão, o formulário que continha o foco é substituído. O destino do foco precisa ser mantido em um título estável da página; recibo e fechamento são anunciados como status, e, ao abrir uma sessão, somente o rótulo “Sessão aberta” deve ser uma região de status, sem transformar o formulário inteiro em live region.

A suíte Playwright agora autentica e executa por Tab/Enter os fluxos críticos de concluir venda e abrir/fechar sessão. Verifica que o foco retorna ao título estável da página, a ordem Tab alcança o próximo link e as ações do recibo, que o status da sessão é anunciado e que o indicador `:focus-visible` de 3 px tem contraste de 3:1 ou mais no Chromium. Assim, o indicador aparece no fluxo de teclado sem deixar capturas ou interações feitas com mouse no estado de foco visual. Esse teste verifica comportamento executável, mas não substitui navegação manual com teclado nem comprova o anúncio em leitor de tela.

### Troca de idioma com formulário alterado

O seletor de idioma deve avisar antes de recarregar a aplicação quando houver texto não salvo em um formulário. Cancelar a confirmação mantém o idioma e os dados digitados; confirmar permite a troca e o recarregamento. Esse comportamento deve ser validado por teste unitário e Playwright.

## Limites

Uma auditoria axe-core encontra problemas detectáveis na árvore acessível e em combinações de cor, mas não prova conformidade integral. O lançamento ainda exige navegação manual por teclado, teste com leitor de tela, revisão de conteúdo e confirmação de que rótulos, mensagens e foco fazem sentido nos idiomas suportados.

O tema automático do sistema deve ser testado como claro e escuro, além das escolhas explícitas persistidas. Viewports móveis e desktop precisam ser cobertos nos fluxos Playwright existentes. As capturas de tela são úteis para revisão visual, mas não substituem testes de acessibilidade.

## Critério de conclusão

1. [x] Integrar axe-core à suíte Playwright executada em Docker.
2. [x] Auditar as rotas, temas e locales definidos acima; aguardar a hidratação e os dados de cada tela.
3. [x] Corrigir as violações A/AA encontradas e executar novamente os scans.
4. [x] Verificar por Playwright os fluxos críticos de venda e caixa com Tab/Enter, foco após mudança de estado, ordem dos próximos controles e contraste do indicador; corrigir as perdas encontradas.
5. [x] Executar Playwright nas rotas de estoque, vendas e catálogo em 390×844, 768×1024, 1440×900 e largura de reflow equivalente a 200%; verificar overflow e acesso aos controles essenciais.
6. [ ] Concluir a revisão manual com teclado, leitor de tela e conteúdo traduzido; expandir outras combinações de idioma/tema/viewport conforme necessidade do piloto.

## Capturas de tela

A suíte Playwright completa atualizou as capturas em claro/escuro dos fluxos de sessão de caixa, vendas e catálogo público para pt-BR e os 24 idiomas da UE, além das capturas principais em `docs/screenshots/`. As imagens mostram o estado atual da paleta e dos rótulos acessíveis corrigidos.
