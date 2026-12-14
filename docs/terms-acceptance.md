---
title: Publicação e aceite de termos
layout: default
lang: pt-BR
---

{% include docs-controls.html locale="pt-BR" language_label="Idioma" theme_label="Tema" system_label="Sistema" light_label="Claro" dark_label="Escuro" %}

# Publicação e aceite de termos

## Regra de conteúdo

O sistema não redige Termos de Uso nem Política de Privacidade. O proprietário e o responsável jurídico devem fornecer e aprovar os textos e traduções antes de habilitar a coleta de aceites comerciais. Não registrar aceite de placeholder, texto de demonstração ou documento sem aprovação.

## Contrato técnico

- Documento publicado é imutável e identificado por versão, locale, conteúdo integral, canal/URL de publicação e hash SHA-256 calculado pelo servidor.
- O aceite autenticado registra tenant, usuário, versão, locale efetivamente apresentado, timestamp UTC, canal e hash do conteúdo apresentado.
- Nova versão ou alteração do conteúdo exige novo aceite. Replays são idempotentes por tenant, usuário e documento.
- Cada usuário da loja registra o próprio aceite, preservando quem aceitou. O aceite não representa consentimento genérico para tratamento de dados.
- O backend bloqueia as APIs de negócio quando o aceite correspondente falta ou está desatualizado e mantém leitura/aceite acessíveis para completar o fluxo.
- O locale do documento é o `default_locale` vigente do tenant. O idioma selecionado para a interface só traduz os controles; não altera silenciosamente o idioma legal apresentado. RPC de leitura/aceite em locale diferente do tenant é recusada, e mudar `default_locale` exige aceite no novo locale.
- Documentos são carregados de `<TERMS_DOCUMENT_DIR>/<TERMS_VERSION>/<locale>.md`; sem versão configurada, o gate fica desativado. Locale sem documento não pode obter aceite por substituição silenciosa.

O contrato backend e a tela web de leitura/aceite implementam essa regra. A tela busca o documento em `default_locale` mesmo quando a interface está em outro idioma; leitura e aceite com locale incompatível são recusados, e o gate exige a versão/hash/locale exatos. Testes Go de integração, unitários e Playwright verificam essa combinação. A publicação de `TERMS_VERSION` ainda exige documento aprovado no locale configurado do tenant.

## Gate jurídico

Antes do onboarding comercial, o proprietário fornece Termos de Uso/Contrato, Política de Privacidade do fornecedor e idiomas oferecidos; o responsável jurídico aprova os textos, vigência, entidade contratante e canal de publicação. Até isso acontecer, o critério 24 permanece aberto mesmo com o mecanismo técnico pronto.

## Critérios do software

1. Login/seleção de tenant consulta a versão ativa e exige aceite antes das APIs de negócio quando existe documento publicado no `default_locale` configurado.
2. Identidade atual, leitura do documento e gravação do aceite permanecem disponíveis para concluir o fluxo.
3. O backend compara versão e hash e protege as APIs; esconder a tela não é controle de acesso suficiente.
4. Tenant, locale padrão e versão selecionam o documento correspondente; API recusa leitura/aceite em locale que não seja o do tenant e não reaproveita aceite incompatível.
5. Testes cobrem hash, idempotência, locale incompatível, aceite ausente/antigo, isolamento entre tenants, bloqueio de API e traduções.

Backend, migrations, testes de integração e tela web estão prontos. O critério legal permanece aberto até textos/idiomas aprovados e publicados pelo responsável. Em 14/12/2026, a suíte Angular passou com 113 testes; o Playwright confirmou os fluxos de aceite, incluindo documento pt-BR com interface en-GB e renderização nos 25 locales, e `docs/verify-locales.mjs` passou.
