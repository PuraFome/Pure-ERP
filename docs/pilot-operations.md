---
title: Operação do piloto — lista de prontidão
layout: default
lang: pt-BR
---

# Operação do piloto — lista de prontidão

Este guia reúne o que precisa ser configurado e comprovado antes de atender uma loja piloto. A infraestrutura de produção ainda não foi escolhida; por isso, este documento não presume provedor de nuvem, domínio, região, política de retenção ou credenciais. Não use o Compose local como configuração de produção.

## Serviços e configuração conhecidos

O Compose de desenvolvimento usa CockroachDB v26.2.0 e expõe API e interface somente em `127.0.0.1`. O serviço `migrate` aplica as migrações com a role de migração; a API usa credenciais de runtime separadas. Produção deve preservar a separação de privilégios e usar TLS com certificados de cliente, mas receber certificados e URLs por configuração protegida do ambiente escolhido.

`GET /healthz` é liveness do processo. `GET /readyz` e `HealthService.Check` fazem ping do banco com timeout de dois segundos, retornando indisponibilidade genérica sem expor detalhes da conexão. `cmd/api/health_test.go` cobre as respostas de sucesso e falha sem vazamento do erro do banco; a plataforma ainda precisa configurar as probes correspondentes.

Variáveis lidas pela API (a Compose de desenvolvimento fornece várias delas; `.env.example` documenta a chave MFA e as credenciais SMTP):

| Variável | Uso | Prontidão de produção |
| --- | --- | --- |
| `DATABASE_URL` | Conexão TLS da API com o banco usando role de runtime | Configurar com certificado/CA do ambiente e validar rotação |
| `PUBLIC_ORIGIN` | Origem HTTPS usada para CSRF e links de conta | Deve apontar para o domínio final, sem curingas |
| `TRUSTED_PROXY_CIDRS` | CIDRs das redes de proxy que podem fornecer `X-Forwarded-For` | Configurar somente os proxies de borda que sobrescrevem/acrescentam o endereço do cliente; vazio por padrão |
| `MFA_ENCRYPTION_KEY` | Chave base64 de 32 bytes para proteger segredos MFA | Gerar fora do repositório, guardar em secret manager e planejar rotação/recuperação |
| `SESSION_IDLE_TIMEOUT` | Limite de inatividade; padrão atual `12h` | Confirmar para o piloto e testar expiração |
| `SESSION_ABSOLUTE_TIMEOUT` | Limite absoluto; padrão atual `168h` | Confirmar para o piloto e testar expiração |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_FROM`, `SMTP_USERNAME`, `SMTP_PASSWORD` | SMTP STARTTLS para convites e recuperação | Configurar remetente autenticado e testar entrega, rejeição e indisponibilidade |
| `PRODUCT_IMAGE_DIR` | Diretório de imagens; padrão `data/product-images` | Definir caminho explícito, montar volume durável, limitar espaço e incluir no plano de backup |

`MIGRATOR_DATABASE_URL` e `INITIAL_ADMIN_PASSWORD` são usados pelas tarefas administrativas de migração e provisionamento; não devem ser disponibilizados à API nem mantidos em arquivos rastreados. Senhas, certificados, chaves privadas, tokens SMTP e URLs com credenciais nunca devem aparecer em logs, tickets ou capturas.

### Configuração de mercado do tenant

O provisionamento só aceita a combinação de país, locale padrão e moeda listada abaixo. Os valores formam uma matriz indivisível; códigos válidos individualmente não bastam. Esta versão usa um locale padrão por país. A interface pode ser usada nos 25 locales suportados, mas isso não muda o locale padrão da empresa nem a moeda dos dados financeiros.

| País | Locale padrão | Moeda |
| --- | --- | --- |
| Áustria (AT) | `de-DE` | `EUR` |
| Bélgica (BE) | `nl-NL` | `EUR` |
| Bulgária (BG) | `bg-BG` | `EUR` |
| Brasil (BR) | `pt-BR` | `BRL` |
| Chipre (CY) | `el-GR` | `EUR` |
| Chéquia (CZ) | `cs-CZ` | `CZK` |
| Alemanha (DE) | `de-DE` | `EUR` |
| Dinamarca (DK) | `da-DK` | `DKK` |
| Estônia (EE) | `et-EE` | `EUR` |
| Espanha (ES) | `es-ES` | `EUR` |
| Finlândia (FI) | `fi-FI` | `EUR` |
| França (FR) | `fr-FR` | `EUR` |
| Grécia (GR) | `el-GR` | `EUR` |
| Croácia (HR) | `hr-HR` | `EUR` |
| Hungria (HU) | `hu-HU` | `HUF` |
| Irlanda (IE) | `en-GB` | `EUR` |
| Itália (IT) | `it-IT` | `EUR` |
| Lituânia (LT) | `lt-LT` | `EUR` |
| Luxemburgo (LU) | `fr-FR` | `EUR` |
| Letônia (LV) | `lv-LV` | `EUR` |
| Malta (MT) | `mt-MT` | `EUR` |
| Países Baixos (NL) | `nl-NL` | `EUR` |
| Polônia (PL) | `pl-PL` | `PLN` |
| Portugal (PT) | `pt-PT` | `EUR` |
| Romênia (RO) | `ro-RO` | `RON` |
| Suécia (SE) | `sv-SE` | `SEK` |
| Eslovênia (SI) | `sl-SI` | `EUR` |
| Eslováquia (SK) | `sk-SK` | `EUR` |

Os códigos seguem a matriz de mercados aprovada para o MVP. A Bulgária usa EUR desde 1º de janeiro de 2026 ([Comissão Europeia](https://economy-finance.ec.europa.eu/euro/eu-countries-and-euro/bulgaria-and-euro_en)). Antes de habilitar outro mercado ou alterar estes pares, o responsável deve revisar a matriz fiscal, moeda, idioma operacional e suporte; não contorne a validação editando `company_settings` diretamente.

## Implantação e migrações

1. Fixar uma versão/tag imutável da imagem e registrar o commit correspondente.
2. Provisionar banco TLS, armazenamento persistente de imagens, domínio HTTPS, SMTP e secrets no ambiente escolhido.
3. Fazer backup e confirmar restauração antes de qualquer migração de produção.
4. Executar `cmd/migrate` com a role de migração em uma tarefa separada, conferir o resultado e só então iniciar a API com a role de runtime.
5. Conferir `GET /healthz` como liveness do processo e `GET /readyz` como prontidão da API, incluindo conectividade TLS com o banco. A resposta de readiness deve ser genérica e não expor detalhes de conexão. Conferir também origem pública, login, sessão, CSRF, TOTP do admin, envio de convite e recuperação de senha.
6. Criar tenant piloto com credenciais temporárias, trocar a senha inicial e confirmar que apenas admins possuem TOTP obrigatório.
7. Liberar tráfego apenas depois de executar o roteiro funcional abaixo e verificar logs/alertas sem segredos.

O rollback da imagem não reverte automaticamente schema nem dados. Cada migração precisa ter plano de compatibilidade e recuperação revisado antes de aplicar; nunca execute rollback destrutivo sem backup restaurável e aprovação operacional.

## Roteiro de aceite da loja

- Admin entra com TOTP e confere tenant, país, moeda, fuso, dados de contato e política de acesso.
- Admin cadastra/renomeia/inativa um terminal e confirma os dados salvos; estoque registra saldo inicial e confere ledger e saldo projetado.
- Admin abre sessão; vendedor conclui venda com pagamento simples e dividido; estoque, caixa, histórico e recibo não fiscal conferem.
- Tentar vender acima do saldo deve falhar sem venda parcial nem movimento de estoque.
- Repetir uma requisição com a mesma chave de idempotência não pode duplicar a venda.
- Abrir sessões em terminais diferentes deve funcionar; uma segunda sessão no mesmo terminal deve ser recusada.
- Solicitação de suprimento/retirada pendente bloqueia fechamento até decisão do admin.
- Reembolso pendente bloqueia fechamento; a reversão integral aprovada só é permitida após cancelamento fiscal confirmado, quando emissão estiver habilitada.
- A demonstração `/fiscal-demo` contém apenas dados fictícios e não transmite documentos. Como NFC-e real está fora do MVP atual, não usar este sistema para vendas produtivas no Brasil nem tratar recibos como documentos fiscais; operação fiscal exige uma fase separada de homologação descrita em [NFC-e de São Paulo](nfce-sp-mvp.md). Com o worker fiscal sem emissor, vendas podem continuar pendentes e bloquear o fechamento do caixa.
- Exportações CSV são verificadas por perfil e período; dados de outra empresa nunca aparecem.
- Reiniciar o processo da API (que inicia o worker fiscal em uma goroutine) não pode perder vendas, movimentos ou pendências; backup é restaurado em ambiente isolado.

## Recuperação de incidentes

**API indisponível:** interromper novas operações; `GET /healthz` confirma apenas que o processo responde, enquanto `GET /readyz` confirma também a conectividade com o banco. Preservar logs com correlation ID, corrigir a causa e repetir uma venda de teste idempotente antes de liberar operadores.

**Banco indisponível ou restauração necessária:** suspender operações, preservar evidência e comunicar o responsável do piloto; restaurar o backup no ambiente isolado conforme [backup e restauração](backup-restore.md), validar contagens e integridade, aprovar o alvo de recuperação e só então redirecionar a aplicação. Registrar horário, ponto recuperado, perdas e duração observadas.

**Segredo exposto ou comprometido:** revogar/rotacionar a credencial no sistema de origem, atualizar o secret manager, reiniciar os serviços que a usam e verificar acessos anômalos. Para perda da `MFA_ENCRYPTION_KEY`, o procedimento de recuperação ainda precisa ser definido; não substituir a chave silenciosamente, pois segredos já cifrados podem ficar irrecuperáveis.

**Emissão NFC-e ambígua:** não reenviar a emissão. Consultar o emissor pela chave estável da venda; `Processing`, `Unknown` ou `NotFound` sem garantia contratual exigem manter a pendência e escalar para reconciliação. O marcador durável está explicado no [escopo NFC-e](nfce-sp-mvp.md).

## Bloqueios antes do piloto

- Escolher e provisionar infraestrutura, domínio, SMTP e armazenamento externo de backup/imagens.
- Aprovar RPO/RTO, retenção, alertas, responsabilidade de plantão e teste de restauração no ambiente real.
- Definir recuperação/rotação da chave MFA e gestão de segredos/certificados fiscais.
- Configurar probes da plataforma para usar `GET /healthz` como liveness e `GET /readyz` como readiness, verificando timeout e comportamento durante indisponibilidade real do banco.
- Para uma operação brasileira que exija documento fiscal, obter aprovação do contador para perfil e classificação fiscal; escolher emissor e provar NFC-e em homologação sem duplicidade. Esse item é externo ao escopo do MVP de software aprovado.
- Revisar e aprovar a proposta de fluxo manual para pedidos fora do catálogo em [atendimento a direitos de titulares](privacy-rights.md); definir verificação proporcional, prazos internos, retenção de outras classes e tratamento de incidentes. A interface `/settings/privacy/rights` registra protocolos e automatiza ações apenas sobre solicitações do catálogo.
- Fornecer/aprovar Termos de Uso e Política de Privacidade e seus idiomas; publicar os arquivos imutáveis por versão/locale, configurar `TERMS_VERSION` e `TERMS_DOCUMENT_DIR` em staging, e confirmar o gate usando documentos aprovados.
- Registrar evidências dos testes do roteiro, revisão manual de teclado/leitor de tela e aceite do proprietário.

Até que os itens operacionais tenham evidência, não liberar a aplicação para um piloto produtivo. Isso distingue a conclusão da implementação de software da prontidão para operar lojas. Homologação fiscal permanece um bloqueio específico para vendas que exijam emissão e está fora do MVP atual.
