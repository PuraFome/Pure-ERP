---
title: Relatórios do MVP
layout: default
lang: pt-BR
---

{% include docs-controls.html locale="pt-BR" language_label="Idioma" theme_label="Tema" system_label="Sistema" light_label="Claro" dark_label="Escuro" %}

# Contrato do resumo diário

O resumo diário interno é acessível somente a administradores e agrega dados do tenant autenticado. Ele apresenta vendas concluídas, bruto/reembolsos/líquido, pagamentos por meio, sessões de caixa abertas, produtos com estoque baixo e quantidade de solicitações do catálogo ainda no estado `new`. A contagem de solicitações não retorna contatos nem notas internas. Os totais comerciais usam o dia civil e o fuso horário configurado para a empresa.

Exportações e filtros de vendas permanecem descritos em [documentação do MVP](index.md#relatórios-e-exportação--contrato). O resumo não representa lucro, saldo bancário ou conciliação financeira.
