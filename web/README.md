# Interface web

O frontend usa Angular 22 e Angular Material. Os testes unitários rodam com Vitest; os testes de navegador usam Playwright e uma API simulada.

## Desenvolvimento

Na raiz do repositório, inicie os serviços com Docker Compose e rode o servidor Angular no container `workspace`:

```powershell
docker compose up -d db workspace
docker compose exec workspace npm ci --prefix web
docker compose exec workspace npm --prefix web start -- --host 0.0.0.0
```

A interface fica em `http://localhost:4200`. O fluxo completo de preparação do banco e inicialização da API está no [README principal](../README.md).

## Verificações

Execute da raiz do projeto:

```powershell
docker compose exec workspace npm --prefix web test -- --watch=false
docker compose exec workspace npm --prefix web run test:e2e
docker compose exec workspace npm --prefix web run build
```

O Playwright inicia uma instância de teste na porta 4300. Os testes simulam a API para validar telas, permissões, temas e idiomas sem depender de dados de uma loja.
