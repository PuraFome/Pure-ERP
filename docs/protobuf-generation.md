---
title: Geração dos contratos Protocol Buffers
layout: default
lang: pt-BR
---

# Geração dos contratos Protocol Buffers

Os arquivos gerados ficam versionados em `gen/go/` e `web/src/app/gen/`. Depois de alterar um contrato em `proto/`, execute a geração no container `workspace` e inclua todos os arquivos gerados correspondentes no mesmo commit da alteração do contrato:

```powershell
docker compose exec workspace npm exec --prefix web -- buf lint
docker compose exec workspace npm exec --prefix web -- buf generate
git diff --exit-code -- buf.lock gen/go web/src/app/gen
```

O último comando precisa terminar sem diferenças. Isso verifica que os arquivos versionados refletem exatamente a versão dos plugins e a configuração de geração do projeto. Se houver diferenças, revise-as e versione a saída de `buf generate`; não descarte alterações de contratos ou arquivos gerados que pertençam a outra tarefa em andamento.

O workflow de CI executa essas mesmas verificações antes dos testes de Go, Angular e Playwright.
