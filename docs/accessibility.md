# Acessibilidade

Este documento define a verificação automatizada da interface antes de implementar o gate WCAG 2.2 AA do MVP.

## Estado

Em 11 de dezembro de 2026, o Playwright verifica manualmente algumas combinações de contraste nas páginas da documentação, catálogo público e produtos. Ainda não há uma auditoria axe-core da interface completa, nem revisão manual concluída com teclado e leitor de tela.

A primeira execução de axe-core pelas rotas autenticadas e pelo catálogo público encontrou uma violação séria compartilhada: o link `.brand` definia `aria-label="Pure ERP"`, mas o nome não incluía o texto visível. O rótulo redundante foi removido.

A segunda execução confirmou o modo claro da tela de categorias e encontrou falhas no modo escuro: o rosa primário `#c2185b` tem contraste de 2,9:1 a 3,29:1 contra superfícies escuras (o mínimo para texto normal é 4,5:1), incluindo textos de destaque, link de retorno e botões. Também encontrou um botão cujo texto visível é “Editar”, mas o nome acessível traduzido é “Edit Bebidas”. A paleta Material foi liberada para escolher cores conforme o tema, o texto visível do botão passou a usar o mesmo rótulo localizado; a rota pública passou nos dois idiomas/temas. A varredura seguinte passou categorias e produtos nos dois temas, mas encontrou o texto de estado “Active” em estoque com contraste 4,17:1 no modo escuro. O scan continua falhando até corrigir essa cor e reexecutar todos os casos.

O teste automatizado deve cobrir as rotas principais de catálogo, estoque, caixa, vendas, relatórios, acesso e catálogo público; temas claro e escuro; e os locales pt-BR e en-GB. Deve aguardar o carregamento dos dados da tela antes de avaliar o DOM. Violações WCAG 2.2 A/AA encontradas devem falhar o teste, com exceções documentadas e justificadas junto ao seletor afetado.

## Limites

Uma auditoria axe-core encontra problemas detectáveis na árvore acessível e em combinações de cor, mas não prova conformidade integral. O lançamento ainda exige navegação manual por teclado, teste com leitor de tela, revisão de conteúdo e confirmação de que rótulos, mensagens e foco fazem sentido nos idiomas suportados.

O tema automático do sistema deve ser testado como claro e escuro, além das escolhas explícitas persistidas. Viewports móveis e desktop precisam ser cobertos nos fluxos Playwright existentes. As capturas de tela são úteis para revisão visual, mas não substituem testes de acessibilidade.

## Critério de conclusão

1. Integrar axe-core à suíte Playwright já executada em Docker.
2. Auditar as rotas, temas, locales e viewports definidos acima; aguardar a hidratação e os dados de cada tela.
3. Corrigir violações A/AA encontradas e executar novamente os testes unitários e Playwright.
4. Registrar os resultados, exceções restantes e lacunas de revisão manual neste documento e em `docs/index.md`.
