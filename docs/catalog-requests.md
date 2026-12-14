---
title: Solicitações do catálogo público
layout: default
lang: pt-BR
---

{% include docs-controls.html locale="pt-BR" language_label="Idioma" theme_label="Tema" system_label="Sistema" light_label="Claro" dark_label="Escuro" %}

# Contrato do fluxo de solicitações

Este documento registra a implementação da Fase 5 do MVP. O catálogo público pode ser consultado sem conta; o formulário de solicitação só é habilitado quando o tenant tiver aviso de privacidade e prazo de retenção configurados. Sem essas configurações, permanece somente para consulta.

## Estado da implementação

O fluxo de privacidade, envio e fila foi implementado nas rotas `/settings/privacy`, `/store/{slug}` e `/catalog/requests`. `PrivacyService` é exclusivo de Admin; a fila permite Admin e Estoque. O pacote `internal/ratelimit` fornece contadores atômicos no CockroachDB compartilhados entre pools e namespaces; o envio público aplica cinco pedidos por tenant e origem de rede a cada 15 minutos. Replays idempotentes não consomem cota. O limite falha fechado se o banco estiver indisponível.

O formulário só é exposto quando o aviso de privacidade está configurado. O prazo padrão aprovado é 90 dias; Admin pode ajustar esse prazo ou limpar a configuração para desligar os pedidos. O prazo de pedidos ainda abertos conta do envio; quando um pedido é fechado ou cancelado antes do prazo, a contagem passa a partir do fechamento. A migration 000031 aplica o padrão nos tenants existentes e preenche os prazos pendentes. Testes unitários e de integração no Docker passaram; o backup/restauração passou após essa migration. Na execução Playwright completa de 12/12/2026, houve 80 aprovações e 1 skip por depender da API real e credenciais. Uma falha transitória de locator em edição de terminal não se repetiu em 20 execuções focadas nem na suíte completa seguinte.

## Fluxo do cliente

- A solicitação é permitida apenas para produto ativo, publicado e sem disponibilidade, pertencente ao tenant ativo resolvido pelo slug público.
- O formulário não exige conta e coleta somente nome, meio/valor de contato e quantidade inteira positiva, além do produto selecionado.
- Antes do envio, a página apresenta o controlador e o aviso configurado pelo tenant. A solicitação registra a versão do aviso exibido; trocar a versão não altera registros anteriores.
- A confirmação informa que a equipe recebeu o pedido para análise. Ela não reserva estoque, cria venda, promete reposição ou envia notificações ao cliente.
- Se o tenant não tiver controlador, URL/versão do aviso e prazo de retenção válidos, a API não aceita pedidos e a tela não oferece o formulário.
- A configuração do aviso pertence ao tenant e precisa estar completa. O prazo padrão de retenção é 90 dias e pode ser ajustado pelo Admin.

## Integração

O envio público será `POST /public/catalog/{slug}/requests`, ao lado da consulta REST atual. Ele usará CSRF de mesma origem e o limitador compartilhado em `internal/ratelimit`. A fila e as transições serão métodos do serviço Connect autenticado de catálogo, com autorização Admin/Estoque e isolamento pelo tenant da sessão. As configurações de aviso e retenção serão administradas em rota interna própria.

## Fila interna

Admin e estoque podem consultar e atualizar solicitações do próprio tenant; vendas não recebe acesso por esse fluxo. A fila permite filtrar por estado, produto e intervalo de datas de recebimento (início inclusivo, fim exclusivo), além de paginação. No seletor de datas, os dois dias informados são inclusivos; o dia final é convertido para o início do dia seguinte, e um único dia pode ser consultado informando a mesma data inicial e final. Cada pedido começa como `new`, pode passar para `in_progress` e termina como `closed`, `no_forecast` (“sem previsão”) ou `canceled`. A equipe pode guardar uma nota interna de atendimento; ela só é visível na fila autorizada e nunca aparece no catálogo público nem na exportação de dados do titular. As mudanças registram ator, horário e estado anterior/novo em auditoria tenant-scoped. Nenhuma transição altera saldo, catálogo, caixa ou venda.

## Abuso, isolamento e retenção

- O limite de envio deve ser compartilhado entre instâncias e persistido no CockroachDB; limites em memória de processo não atendem ao requisito.
- O rate limit deve agrupar por tenant e origem de rede sem armazenar endereço IP em claro. Respostas públicas não devem revelar cadastro, estado interno ou existência de outro tenant.
- O worker remove, no startup e a cada hora, contadores sem uso há 24 horas. Esse prazo excede as janelas atuais de 15 minutos; a migration 000030 indexa `updated_at` para a limpeza.
- A implementação usa `RemoteAddr` por padrão. `TRUSTED_PROXY_CIDRS` permite confiar explicitamente em proxies configurados; nesse caso, a aplicação resolve `X-Forwarded-For` da direita para a esquerda e seleciona o primeiro endereço fora das redes confiáveis. A borda precisa sobrescrever/acrescentar o endereço real do cliente. Cabeçalhos encaminhados enviados por origens não confiáveis são ignorados.
- A fila usa RLS forçada e o tenant da sessão autenticada em todas as operações internas. O slug do catálogo é a única origem do tenant no envio público.
- A nota interna da equipe aparece apenas na fila autenticada; a busca e a exportação de dados do titular não incluem esse campo.
- Cada solicitação conserva a referência à versão do aviso exibido, o prazo configurado e a data final de retenção. Solicitações abertas expiram após o prazo contado do envio; se fechadas, canceladas ou marcadas sem previsão antes, o prazo passa a contar do fechamento e substitui o prazo contado do envio. Ao expirar, o processo remove nome, contato e qualquer hash derivado desses dados; métricas agregadas sem esses dados podem permanecer.
- O padrão aprovado é 90 dias. Admin pode definir outro prazo para o tenant ou limpar a configuração para desabilitar novas solicitações.

## Critérios de aceite

1. Produto inativo, não publicado, disponível ou pertencente a tenant inativo não aceita solicitação.
2. Ausência de aviso configurado bloqueia o envio e não grava dados pessoais.
3. Requisição válida é persistida uma vez no tenant correto; reenvio idempotente não duplica o pedido.
4. Um tenant não consegue listar, consultar, atualizar ou inferir solicitações de outro tenant.
5. O limite continua aplicado através de reinício e entre duas instâncias da API.
6. Apenas Admin/Estoque altera estado ou nota interna; a trilha de auditoria registra cada transição.
7. A conclusão não reserva saldo, altera estoque, cria venda nem envia mensagem externa.
8. Expiração remove os dados pessoais conforme o prazo aprovado e deixa a fila operacional coerente.
9. O fluxo público e a fila são acessíveis e têm mensagens nos 25 locales suportados.
10. A fila filtra por estado, produto e datas de recebimento, e distingue “sem previsão” de concluído.

O teste local demonstra comportamento e isolamento no CockroachDB de desenvolvimento; habilitar o formulário para clientes exige configurar e aprovar o aviso e a retenção, além de revisar a operação antiabuso para o proxy e o ambiente do piloto.
