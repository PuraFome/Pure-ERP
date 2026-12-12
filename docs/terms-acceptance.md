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
- Documentos são carregados de `<TERMS_DOCUMENT_DIR>/<TERMS_VERSION>/<locale>.md`; sem versão configurada, o gate fica desativado. Locale sem documento não pode obter aceite por substituição silenciosa.

O contrato backend está implementado. A tela web para leitura e aceite ainda precisa ser conectada antes de configurar `TERMS_VERSION` em ambiente usado por pessoas: o gate ativo sem interface impediria o acesso normal às APIs.

## Gate jurídico

Antes do onboarding comercial, o proprietário fornece Termos de Uso/Contrato, Política de Privacidade do fornecedor e idiomas oferecidos; o responsável jurídico aprova os textos, vigência, entidade contratante e canal de publicação. Até isso acontecer, o critério 24 permanece aberto mesmo com o mecanismo técnico pronto.

## Critérios do software

1. Login/seleção de tenant consulta a versão ativa e exige aceite antes das APIs de negócio quando existe documento publicado.
2. Identidade atual, leitura do documento e gravação do aceite permanecem disponíveis para concluir o fluxo.
3. O backend compara versão e hash e protege as APIs; esconder a tela não é controle de acesso suficiente.
4. Tenant, locale e versão selecionam o documento correspondente e não reaproveitam aceite incompatível.
5. Testes cobrem hash, idempotência, aceite ausente/antigo, isolamento entre tenants, bloqueio de API e traduções.

Backend, migrations e testes de integração do gate estão prontos. O critério de software permanece parcialmente aberto até a interface web e os testes de ponta a ponta serem concluídos.
