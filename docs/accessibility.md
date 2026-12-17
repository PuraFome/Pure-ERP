# Acessibilidade

Este documento registra a verificação automatizada e os gates manuais de acessibilidade do MVP.

## Estado

Em 12 de dezembro de 2026, axe-core passou em 19 avaliações Playwright: categorias, produtos, estoque, caixa, vendas, demonstração fiscal, acesso, relatórios e catálogo público. A varredura da demo encontrou contraste insuficiente no selo “DEMO” em tema escuro; a cor foi ajustada para o token de superfície e a suíte de acessibilidade passou novamente. As rotas foram verificadas em claro/pt-BR e escuro/en-GB; o estoque também foi verificado com preferência escura do sistema. Relatórios passaram em 390×844 e 1280×800; no celular, também não houve overflow horizontal. A matriz de estoque, vendas e catálogo público passou em 390×844, 768×1024, 1440×900 e 640×450 (largura equivalente a 200% de zoom em 1280 px), sem overflow e com os controles essenciais visíveis. O cabeçalho global agora permite quebra de linha para evitar rolagem horizontal. Em 14/12/2026, Playwright passou 97 testes e ignorou 1 cenário que exige credenciais da API real; Angular passou 113/113. Firefox e WebKit também passaram os seis cenários de fumaça. Isso cobre os principais fluxos, mas não todas as permutações de rota, tema, viewport e idioma.

A primeira execução de axe-core pelas rotas autenticadas e pelo catálogo público encontrou uma violação séria compartilhada: o link `.brand` definia `aria-label="Pure ERP"`, mas o nome não incluía o texto visível. O rótulo redundante foi removido.

A primeira execução encontrou três problemas que foram corrigidos: contraste insuficiente do rosa primário no tema escuro, contraste de 4,17:1 no estado verde do estoque e divergência entre o texto visível “Editar” e o nome acessível localizado do botão. A execução final passou em todos os casos descritos acima. O link da marca também teve seu rótulo redundante removido após o primeiro scan.

O teste automatizado cobre as rotas principais de catálogo, estoque, caixa, vendas, demonstração fiscal, relatórios, acesso e catálogo público; temas claro e escuro; e os locales pt-BR e en-GB. Aguarda o carregamento dos dados da tela antes de avaliar o DOM. Violações WCAG 2.2 A/AA encontradas fazem o teste falhar, sem exceções silenciosas.

### Teclado e foco nos fluxos críticos

Os componentes da família usam links, botões, inputs e controles Angular Material em ordem natural do DOM; `web/src/styles.scss` aplica os indicadores fortes de foco do Material. Não há ordem positiva de `tabindex` nos fluxos verificados. A leitura de código em 12 de dezembro encontrou uma lacuna nas transições: ao concluir uma venda, o botão focado é substituído pelo recibo; ao abrir ou fechar uma sessão, o formulário que continha o foco é substituído. O destino do foco precisa ser mantido em um título estável da página; recibo e fechamento são anunciados como status, e, ao abrir uma sessão, somente o rótulo “Sessão aberta” deve ser uma região de status, sem transformar o formulário inteiro em live region.

A suíte Playwright agora autentica e executa por Tab/Enter os fluxos críticos de concluir venda e abrir/fechar sessão. Verifica que o foco retorna ao título estável da página, a ordem Tab alcança o próximo link e as ações do recibo, que o status da sessão é anunciado e que o indicador `:focus-visible` de 3 px tem contraste de 3:1 ou mais no Chromium. Assim, o indicador aparece no fluxo de teclado sem deixar capturas ou interações feitas com mouse no estado de foco visual. Esse teste verifica comportamento executável, mas não substitui navegação manual com teclado nem comprova o anúncio em leitor de tela.

O teste Playwright `keyboard reaches and names visible controls on authenticated routes` percorre por Tab os controles visíveis e operáveis das 13 rotas internas nos 25 locales, confirmando que podem ser alcançados e têm nome acessível. A primeira execução focada no Docker percorreu as 325 combinações de rota e locale em 3,1 minutos. No CI [run 129](https://github.com/PuraFome/Pure-ERP/actions/runs/50118757593), a suíte completa teve 98 testes aprovados e 1 ignorado por exigir credenciais da API real. Essa verificação automatizada complementa a revisão manual, mas não a substitui nem comprova anúncios em leitor de tela.

### Troca de idioma com formulário alterado

O seletor de idioma avisa antes de recarregar a aplicação quando há texto não salvo em um formulário. O teste unitário verifica que cancelar mantém o locale e os dados; o Playwright cobre cancelamento e confirmação da troca.

## Limites

Uma auditoria axe-core encontra problemas detectáveis na árvore acessível e em combinações de cor, mas não prova conformidade integral. O lançamento ainda exige navegação manual por teclado, teste com leitor de tela, revisão de conteúdo e confirmação de que rótulos, mensagens e foco fazem sentido nos idiomas suportados.

O tema automático do sistema deve ser testado como claro e escuro, além das escolhas explícitas persistidas. Viewports móveis e desktop precisam ser cobertos nos fluxos Playwright existentes. As capturas de tela são úteis para revisão visual, mas não substituem testes de acessibilidade.

### Nova revisão manual — 14 de dezembro de 2026

Na rota de login, a navegação manual por Tab alcançou primeiro a marca, depois os seletores globais de idioma e tema, os campos de e-mail e senha, o botão de entrada e o link de recuperação. O foco visível permaneceu perceptível. A revisão encontrou falta de link para saltar a navegação global; o axe-core não detectou essa ausência. O teste Playwright `keyboard users can skip the global navigation to the main content` reproduziu a falha antes da correção. Agora o link é o primeiro controle focável, fica visível durante o foco, aponta para `<main tabindex="-1">` e tem rótulo nos 25 locales. O teste verifica Tab/Enter e os 25 rótulos. A suíte completa passou com 97 testes aprovados e 1 cenário de API real ignorado por exigir credenciais. A revisão manual com teclado deverá continuar nas rotas autenticadas; o teste com leitor de tela permanece pendente e não será marcado como concluído por inferência da árvore de acessibilidade.

## Critério de conclusão

1. [x] Integrar axe-core à suíte Playwright executada em Docker.
2. [x] Auditar as rotas, temas e locales definidos acima; aguardar a hidratação e os dados de cada tela.
3. [x] Corrigir as violações A/AA encontradas e executar novamente os scans.
4. [x] Verificar por Playwright os fluxos críticos de venda e caixa com Tab/Enter, foco após mudança de estado, ordem dos próximos controles e contraste do indicador; corrigir as perdas encontradas.
5. [x] Executar Playwright nas rotas de estoque, vendas e catálogo em 390×844, 768×1024, 1440×900 e largura de reflow equivalente a 200%; verificar overflow e acesso aos controles essenciais.
6. [x] Percorrer por teclado os controles visíveis das 13 rotas autenticadas nos 25 locales com Playwright; o teste confirma foco por Tab, ativação do link de salto por Enter e nome acessível em cada controle.
7. [ ] Concluir a revisão manual nas rotas autenticadas com teclado e leitor de tela e revisar o conteúdo traduzido com avaliadores humanos do locale do piloto. O teste automatizado não substitui essa etapa.

## Capturas de tela

A suíte Playwright completa atualizou as capturas em claro/escuro dos fluxos de sessão de caixa, vendas e catálogo público para pt-BR e os 24 idiomas da UE, além das capturas principais em `docs/screenshots/`. As imagens mostram o estado atual da paleta e dos rótulos acessíveis corrigidos.
