---
title: NFC-e de São Paulo — evolução fiscal posterior ao MVP
layout: default
lang: pt-BR
---

# NFC-e de São Paulo — evolução fiscal posterior ao MVP

**Decisão de escopo de 12/12/2026:** o MVP atual terá somente a tela `/fiscal-demo`, com registros e estados fictícios e aviso claro de que nenhuma emissão real ocorre. Este roteiro descreve uma possível fase fiscal futura, fora do MVP; não habilitar chamadas à SEFAZ nem tratar os exemplos como documentos válidos. Não substitui orientação do contador nem homologação com credenciais reais.

## Escopo candidato para uma fase fiscal futura (fora do MVP atual)

- Uma empresa/tenant configurada para São Paulo e ambiente de homologação.
- Venda padrão de NFC-e: emitir, receber autorização ou rejeição, consultar situação e cancelar nota autorizada.
- Caixa permanece bloqueado enquanto houver documento fiscal sem resolução. Rejeição não libera o caixa; cancelamento fiscal exige reversão comercial integral antes do fechamento.
- XML assinado e protocolo persistidos com acesso tenant-scoped; DANFE/QR Code conforme os manuais nacionais vigentes.
- Reenvio e consulta idempotentes, com recuperação de timeout sem duplicar venda, documento ou movimento de estoque.
- Compatibilidade com CNPJ alfanumérico na composição e validação da chave de acesso.

## Não inventar dados tributários

O cadastro fiscal da empresa e de cada produto deve ser fornecido/validado pelo contador. A aplicação não pode assumir NCM, CFOP, CST/CSOSN, origem, alíquotas, série, regime tributário nem CSC. Se algum campo obrigatório estiver ausente ou inválido, bloquear a emissão com erro acionável e manter o documento pendente.

### Classificação fiscal do produto

O cadastro de produto oferece campos opcionais, sem defaults, para NCM, CFOP, origem, CST/CSOSN e CST de PIS e COFINS. NCM e CFOP são armazenados como texto para preservar zeros à esquerda; o formato esperado é NCM com 8 dígitos, CFOP com 4 e CST de PIS/COFINS com 2. CST/CSOSN permanece texto, pois o código aplicável depende do CRT e das regras vigentes. A validação local verifica apenas formato e faixa, não a classificação tributária; os valores devem ser fornecidos/conferidos pelo contador e não liberam emissão. O CFOP pode variar por operação, portanto o valor no produto serve como sugestão para o cenário do piloto e deve ser conferido na emissão. Atualizações de clientes anteriores que não conhecem esses campos preservam a classificação existente.

A página administrativa `/settings/fiscal-profile` registra CNPJ (como texto alfanumérico), inscrição estadual, CRT, endereço fiscal, série e ambiente NFC-e por tenant. A tela e a API validam os dois dígitos verificadores do CNPJ sem pontuação; o preflight fiscal bloqueia também perfis inválidos já persistidos. Os campos permanecem opcionais, sem valores presumidos, e não contêm certificado, chave privada ou CSC. Salvar o perfil não habilita emissão; a validação final e a homologação seguem obrigatórias.

Cada venda fiscal precisa guardar, junto aos itens e na mesma transação, uma cópia da classificação fiscal do produto vigente na confirmação da venda: NCM, CFOP, CST/CSOSN, origem, CST de PIS e CST de COFINS. A fila de emissão e o futuro payload usam esse snapshot, nunca os campos atuais do cadastro do produto. Se algum campo não tiver sido informado, o snapshot permanece incompleto e a emissão fica bloqueada; editar o produto depois não altera a venda já registrada.

A migração não preenche snapshots de vendas existentes usando o cadastro atual, pois isso inventaria dados históricos. Vendas pendentes anteriores à migração continuam bloqueadas até que seus dados fiscais sejam revisados e regularizados por um fluxo administrativo explícito.

O mínimo de configuração da empresa inclui identificação/inscrição estadual, endereço fiscal, regime, série/ambiente e certificado digital aceito pelo fluxo. O mínimo por item inclui NCM, CFOP e tributação aplicável, além de origem quando exigida pelo leiaute. Não exigir CSC para QR Code v3 em emissão normal; só armazená-lo se o modo efetivamente homologado exigir. Confirmar os campos e regras finais com o contador e o XSD vigente antes de habilitar emissão.

Certificado, chave privada e eventual CSC são segredos: cifrar em repouso com chave operacional própria, mascarar na interface, não registrar em logs, restringir acesso a admins autorizados e permitir rotação. A chave de criptografia não pode depender de credencial de teste.

## Fluxo técnico

1. A venda é gravada junto com estoque/caixa e estado `pending`, sem chamada externa dentro da transação serializável. Esse estado persistido é a fila durável de trabalho; a emissão não pode depender de uma chamada em memória após a resposta da venda.
2. Um processador reclama uma venda pendente com lease e controle de tentativas, valida configuração e dados fiscais, reserva série/número de forma atômica e chama o emissor usando o ID único da venda como chave externa de idempotência. Claims concorrentes precisam ser exclusivos e um lease expirado deve permitir recuperação após reinício; respostas de emissão só são aceitas enquanto o token de lease correspondente estiver ativo.
3. O adaptador monta e assina XML segundo o XSD vigente, envia à SEFAZ-SP e normaliza autorização/rejeição. Timeouts ficam consultáveis/reprocessáveis, sem mudar o estado para autorização presumida.
4. A resposta e o XML/protocolo são persistidos; somente autorização com total conciliado resolve o contador fiscal do caixa.
5. Cancelamento fiscal exige nota previamente autorizada. Depois da confirmação SEFAZ, a reversão integral da venda, estoque, recebimentos e auditoria é transacional e idempotente. Falha na reversão deixa o caixa bloqueado para reconciliação.

O adaptador deve ser uma fronteira substituível (`emitir`, `consultar`, `cancelar`); regras fiscais e SOAP/XML não devem ser embutidos nos handlers de vendas. Não implementar XMLDSig nem composição visual de QR Code manualmente. Antes de selecionar dependência, verificar suporte ao leiaute atual, assinatura, XSD, licença compatível e atividade de manutenção. A biblioteca GoNFE avaliada declara NFC-e/QR Code versão 2; não adotá-la sem suporte validado ao QR Code v3 exigido no piloto.

Antes de acoplar um emissor, persistir um marcador antes de qualquer envio externo. Depois de crash, timeout ou erro que possa ter ocorrido após o envio, a recuperação é somente por consulta (`Lookup`); `Processing`, `Unknown` ou ausência sem garantia contratual não autorizam um segundo `Issue`. Quando o marcador já existe, a consulta pela chave estável deve ocorrer mesmo que o perfil fiscal ou a classificação dos itens tenha mudado: a readiness evita novos envios, mas não pode impedir a reconciliação de uma emissão possivelmente concluída. Repetir a emissão exige idempotência forte do fornecedor ou prova de ausência definitiva para a chave estável da venda. Um provider falso em testes pode exercitar essas transições, mas não libera chamadas reais nem substitui homologação.

### Avaliação de provedor

Openi/TWDocs foi avaliada como candidata, mas o contrato público documentado atualmente não atende à proteção contra duplicidade exigida pelo MVP. A visão geral diz que cada POST cria uma nova nota, que um timeout do cliente pode resultar em duas notas autorizadas e que `GET` exige o ID retornado pelo próprio POST. Portanto, após perder a resposta do primeiro POST, o adaptador não tem como consultar por uma chave estável da venda; não repetir protege contra duplicidade, mas pode deixar o resultado sem reconciliação. Não ativar este contrato sem uma capacidade documentada e garantida de idempotência ou consulta pela chave estável. Também obter confirmação escrita de que a API gera e transmite chave compatível com CNPJ alfanumérico; `cnpj_emitente` ser tipo string não comprova esse comportamento. Uma homologação sem duplicidade é necessária, mas não substitui a garantia para timeouts ambíguos.

- [Configurar NFC-e e QR Code v3](https://developer.openi.com.br/docs/docs/endpoints/nfce/settings-nfce)
- [Visão geral — comportamento de reenvio e risco de duplicidade](https://developer.openi.com.br/docs/docs/endpoints/nfce/intro)
- [Emitir NFC-e](https://developer.openi.com.br/docs/docs/endpoints/nfce/create-nfce)
- [Consultar NFC-e](https://developer.openi.com.br/docs/docs/endpoints/nfce/get-nfce)
- [Cancelar NFC-e](https://developer.openi.com.br/docs/docs/endpoints/nfce/cancel-nfce)

No fluxo online do QR Code v3, a NT 2025.001 documenta a URL da UF com parâmetro `p` formado por chave de acesso, versão `3` e ambiente (`tpAmb`), sem parâmetro de assinatura. URL e host devem vir da configuração oficial de SP, nunca de entrada pública. A emissão offline e sua assinatura de QR Code ficam fora do piloto inicial.

Validar a chave como 44 caracteres conforme as regras da NT Conjunta DFe 2025.001 incorporadas ao leiaute da NT 2026.004: o CNPJ embutido pode conter letras maiúsculas, e os demais segmentos seguem as regras próprias de cada campo. A chave de acesso calcula seu dígito verificador com módulo 11, convertendo letras pelo valor ASCII menos 48; o CNPJ também tem dois dígitos verificadores numéricos calculados sobre seus doze primeiros caracteres alfanuméricos. A validação usada pelo QR Code e pelo armazenamento de resultados fiscais deve ser a mesma. Essa checagem local detecta erros de digitação e inconsistências aritméticas, mas não substitui validação do cadastro oficial, das regras completas de cada campo, do XSD nem a autorização da SEFAZ.

Antes de homologar e publicar, verificar as versões efetivas das Notas Técnicas e schemas no Portal NF-e e no ambiente SEFAZ-SP. Em 12/12/2026, o portal oficial lista a NT 2026.004 v1.01 e informa que alterações em produção estão previstas para 14/12/2026; conferir novamente após essa data e usar os schemas vigentes no piloto. Não declarar conformidade até conferir os campos e regras da tributação real da empresa com o contador.

## Estado implementado

O cadastro atual já mantém `sales.fiscal_status=pending` na mesma transação que conclui a venda, atualiza estoque e caixa. A venda captura NCM, CFOP, CST/CSOSN, origem e CST de PIS/COFINS em `sale_items`; readiness consulta somente esse snapshot, sem depender de alterações posteriores no cadastro do produto. O worker percorre tenants ativos, reclama as vendas com lease, verifica perfil, checksum do CNPJ e snapshot fiscal, e agenda retries com códigos de erro seguros. Antes do primeiro `Issue`, grava `fiscal_issue_started_at` sob tenant e lease vigentes. Um timeout, crash ou resposta ambígua deixa o marcador intacto; reclaims subsequentes chamam somente `Lookup`, inclusive quando a consulta retorna `NotFound`, `Unknown` ou `Processing`. Isso impede emissão duplicada sem garantia do fornecedor; uma interrupção entre o marcador e o envio pode exigir reconciliação. O worker de produção segue sem provider configurado e não faz chamada externa. Testes no Docker cobrem timeout, consulta sem resultado, autorização posterior, persistência no reclaim e bloqueio de tenant/lease; a suíte Go completa passou com CockroachDB local. O token de lease impede que uma resposta atrasada sobrescreva o resultado atual. Respostas fiscais idempotentes atualizam o estado e o contador do caixa; após cancelamento, a devolução integral dos itens e o reembolso total aprovado registram a reversão comercial uma única vez e só então liberam o fechamento. Certificado, integração com emissor e homologação continuam pendentes.

## Gates de aceite

- XML de emissão e cancelamento valida contra XSD vigente e passa a homologação de SP.
- Fixtures sem segredos cobrem autorização, rejeição, timeout/retry, consulta, mismatch de total e replay de cancelamento.
- Testes CockroachDB provam isolamento RLS, reserva não duplicada de número, venda/estoque/caixa atômicos e bloqueio até reversão.
- DANFE/QR Code é conferido com o manual nacional atual.
- Contador valida a configuração e casos fiscais; proprietário fornece certificado e credenciais de homologação.

## Referências oficiais

- [SEFAZ-SP — NFC-e](https://portal.fazenda.sp.gov.br/servicos/nfce/)
- [SEFAZ-SP — Sistema de Autorização Eletrônica](https://portal.fazenda.sp.gov.br/servicos/nfce/Paginas/sae-nfce.aspx)
- [Portal NF-e — MOC e notas técnicas](https://www.nfe.fazenda.gov.br/portal/listaConteudo.aspx?AspxAutoDetectCookieSupport=1&tipoConteudo=ndIjl%2BiEFdE%3D)
- [NT 2025.001 v1.03 — leiaute QR Code v3](https://www.nfe.fazenda.gov.br/Portal/exibirArquivo.aspx?AspxAutoDetectCookieSupport=1&conteudo=NvuzQGYd6E8%3D)
- [NT Conjunta DFe 2025.001 — CNPJ e chave alfanuméricos](https://www.nfe.fazenda.gov.br/portal/exibirArquivo.aspx?AspxAutoDetectCookieSupport=1&conteudo=5ZkvIZt10mQ%3D)
- [Portal NF-e — lista oficial de Notas Técnicas vigentes, incluindo NT 2026.004 v1.01](https://www.nfe.fazenda.gov.br/portal/listaConteudo.aspx?AspxAutoDetectCookieSupport=1&tipoConteudo=04BIflQt1aY%3D)
- [Receita Federal — manual de cálculo do DV do CNPJ alfanumérico](https://www.gov.br/receitafederal/pt-br/centrais-de-conteudo/publicacoes/documentos-tecnicos/cnpj)
- [SEFAZ-SP — atualização de cronograma e regras](https://portal.fazenda.sp.gov.br/servicos/nfce/Paginas/Sobre.aspx)
- [Manual DANFE NFC-e e QR Code 6.1](https://www.nfe.fazenda.gov.br/portal/exibirArquivo.aspx?AspxAutoDetectCookieSupport=1&conteudo=Dw3K4SSf2zg%3D)
- [MOC 7.0 — leiaute NF-e/NFC-e, grupo de produtos](https://www.nfe.fazenda.gov.br/PORTAl/exibirArquivo.aspx?AspxAutoDetectCookieSupport=1&conteudo=J+I+v4eN00E%3D#page=17)
- [Portal NF-e — perguntas sobre CST e CSOSN](https://www.nfe.fazenda.gov.br/portal/consultaRecaptcha.aspx/perguntasFrequentes.aspx?AspxAutoDetectCookieSupport=1&tipoConteudo=3Ow1nfTBzIo%3D)
