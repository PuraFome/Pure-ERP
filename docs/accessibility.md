# Acessibilidade

Este documento define a verificação automatizada da interface antes de implementar o gate WCAG 2.2 AA do MVP.

## Estado

Em 11 de dezembro de 2026, axe-core passou em 16 avaliações Playwright: categorias, produtos, estoque, caixa, vendas, acesso, relatórios e catálogo público, nos pares tema claro/pt-BR e escuro/en-GB. Relatórios passaram em 390×844 e 1280×800; no celular, também não houve overflow horizontal. A preferência escura do sistema ainda precisa de um scan próprio, pois não aplica a classe `theme-dark`. A suíte E2E completa passou com 65 testes e um teste de API real ignorado porque requer credenciais locais; os 71 testes unitários Angular passaram. Isso cobre os principais fluxos, mas não todas as permutações de rota, tema, viewport e idioma.

A primeira execução de axe-core pelas rotas autenticadas e pelo catálogo público encontrou uma violação séria compartilhada: o link `.brand` definia `aria-label="Pure ERP"`, mas o nome não incluía o texto visível. O rótulo redundante foi removido.

A primeira execução encontrou três problemas que foram corrigidos: contraste insuficiente do rosa primário no tema escuro, contraste de 4,17:1 no estado verde do estoque e divergência entre o texto visível “Editar” e o nome acessível localizado do botão. A execução final passou em todos os casos descritos acima. O link da marca também teve seu rótulo redundante removido após o primeiro scan.

O teste automatizado deve cobrir as rotas principais de catálogo, estoque, caixa, vendas, relatórios, acesso e catálogo público; temas claro e escuro; e os locales pt-BR e en-GB. Deve aguardar o carregamento dos dados da tela antes de avaliar o DOM. Violações WCAG 2.2 A/AA encontradas devem falhar o teste, com exceções documentadas e justificadas junto ao seletor afetado.

## Limites

Uma auditoria axe-core encontra problemas detectáveis na árvore acessível e em combinações de cor, mas não prova conformidade integral. O lançamento ainda exige navegação manual por teclado, teste com leitor de tela, revisão de conteúdo e confirmação de que rótulos, mensagens e foco fazem sentido nos idiomas suportados.

O tema automático do sistema deve ser testado como claro e escuro, além das escolhas explícitas persistidas. Viewports móveis e desktop precisam ser cobertos nos fluxos Playwright existentes. As capturas de tela são úteis para revisão visual, mas não substituem testes de acessibilidade.

## Critério de conclusão

1. [x] Integrar axe-core à suíte Playwright executada em Docker.
2. [x] Auditar as rotas, temas e locales definidos acima; aguardar a hidratação e os dados de cada tela.
3. [x] Corrigir as violações A/AA encontradas e executar novamente os scans.
4. [ ] Testar o tema escuro do sistema, expandir outras combinações de idioma/viewport e concluir a revisão manual com teclado, leitor de tela e conteúdo traduzido.

## Capturas de tela

A suíte Playwright completa atualizou as capturas em claro/escuro dos fluxos de sessão de caixa, vendas e catálogo público para pt-BR e os 24 idiomas da UE, além das capturas principais em `docs/screenshots/`. As imagens mostram o estado atual da paleta e dos rótulos acessíveis corrigidos.
