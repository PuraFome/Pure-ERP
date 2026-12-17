---
title: Atendimento a direitos de titulares
layout: default
lang: pt-BR
---

{% include docs-controls.html locale="pt-BR" language_label="Idioma" theme_label="Tema" system_label="Sistema" light_label="Claro" dark_label="Escuro" %}

# Atendimento a direitos de titulares

## Escopo

Este fluxo dá suporte operacional ao controlador para pedidos relacionados aos dados de contato das solicitações do catálogo público. Não determina base legal, não verifica identidade por conta própria, não calcula prazos previstos em lei e não substitui processo, avisos ou contratos aprovados pelo controlador.

A interface administrativa fica em `/settings/privacy/rights`; somente Admin pode usá-la. A API e o banco aplicam o mesmo limite por tenant. A validação Playwright cobre o percurso administrativo, as traduções e a recusa para perfil de vendas.

## Protocolo e verificação

- Admin registra protocolo interno, tipo de pedido, data de recebimento e estado. O protocolo não copia nome, contato, documento nem texto livre do solicitante.
- O responsável do controlador verifica a identidade por método proporcional, sem armazenar documentos no ERP. O Admin registra somente o fato, a data e o ator da verificação.
- O caso registra encaminhamento ao controlador e conclusão ou rejeição. O sistema não envia mensagens externas nem presume prazo legal; o responsável informa eventual prazo interno.
- Admin pesquisa solicitações do catálogo por contato exato dentro do tenant autenticado. A busca aplica a expiração pendente e não mostra pedidos de outro tenant ou já anonimizados.
- A busca envia o contato exatamente como informado, sem normalização silenciosa. Resultados e estado vazio são anunciados a tecnologias assistivas; locale inválido usa o fallback seguro `pt-BR` para datas e mensagens.

## Ações sobre os dados

- Após verificação registrada, o responsável pode exportar os pedidos selecionados em JSON, corrigir nome/contato ou anonimizar imediatamente os dados pessoais.
- Correção substitui apenas os campos indicados e limpa fingerprints derivados da PII. Anonimização remove nome, contato e fingerprint, mantendo estado comercial e contagens; a retenção normal segue o prazo de 90 dias aprovado, salvo exclusão antecipada solicitada e verificada.
- Cada operação exige protocolo e cria auditoria sem contato, nome ou documento. Todas as consultas e mutações são tenant-scoped, Admin-only e protegidas por RLS.
- As ações automatizadas cobrem solicitações do catálogo. Outros dados, fundamentos de retenção legal e backups continuam sob avaliação do controlador em seu procedimento externo.

## Atendimento fora do catálogo

O fluxo abaixo é uma proposta operacional para aprovação do controlador. A implementação mais simples mantém esses pedidos fora da automação do ERP e não copia dados pessoais adicionais para o sistema.

1. Admin abre um protocolo genérico e registra somente o tipo do pedido. A verificação é feita pelo responsável do controlador fora do ERP, sem anexar documentos ou inserir nome, contato ou conteúdo do pedido no protocolo.
2. Admin encaminha o protocolo ao controlador e registra o prazo interno que o controlador informar.
3. O controlador localiza e avalia os dados nos sistemas sob sua responsabilidade, usando os meios e registros externos já aprovados pela organização.
4. O controlador executa e comunica a resposta fora do ERP. Contas de equipe, vínculos entre tenants, registros de negócio e auditoria só são alterados conforme a política aprovada para cada classe.
5. Admin atualiza o estado do protocolo após receber a orientação do controlador. O ERP mantém apenas estado, tipo, timestamps, atores e prazo interno. Evidências e eventual conteúdo pessoal permanecem no repositório externo aprovado pelo controlador, conforme a retenção que ele definir.

Esta proposta não define base legal, prazo legal, política de retenção ou autorização para excluir registros comerciais, de segurança ou auditoria. O controlador precisa revisar o fluxo e indicar onde as evidências externas serão mantidas antes do piloto.

## Retenção

O caso armazena protocolo, categoria do direito, estado, IDs de ator, timestamps e referências de solicitações; não duplica o contato. Registros de contato seguem a política configurada de 90 dias. Uma referência técnica ao registro não amplia a retenção de nome/contato. Exclusão antecipada por pedido verificado é possível.

## Critérios de verificação

1. Somente Admin pode abrir protocolo e acessar busca/ações de titular.
2. Protocolo e auditoria não duplicam dados pessoais ou documentos.
3. A busca exige contato exato, expira registros vencidos e não cruza tenant.
4. Exportação, correção e anonimização exigem caso com identidade verificada e só afetam IDs daquele tenant.
5. Pedidos sem protocolo/verificação, IDs estrangeiros e registros anonimizados não revelam nem alteram dados.
6. Testes CockroachDB cobrem RLS, isolamento, transações, retenção e auditoria; Playwright cobre permissões, operação, traduções, reflow e acessibilidade.

## Limites de lançamento

O controlador ainda precisa aprovar a proposta de atendimento externo, verificação proporcional, encaminhamento, prazos internos, retenção de outras classes e tratamento de incidentes. Este software não fornece aconselhamento jurídico. A automação de dados cobre somente solicitações do catálogo; contas de equipe e registros de negócio/auditoria não têm busca, exportação, correção ou anonimização automatizadas por este fluxo. O critério 21 permanece parcial até o controlador definir e aceitar o tratamento dessas classes.
