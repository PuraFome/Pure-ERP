# Contexto de tenant e RLS

`internal/tenant.DB.WithTenant` associa o UUID validado do tenant à mesma transação `SERIALIZABLE` usada pelas consultas, com `SET LOCAL application_name`. O tenant deve vir de uma membership autenticada no backend; cabeçalho e parâmetro de rota não autorizam acesso. Como a transação pode ser repetida após conflito, o callback deve conter apenas operações de banco.

O comando `cmd/tenant-rls-spike` exercita isolamento de leitura entre dois tenants, rejeição de escrita em tenant alheio, ausência e formato inválido de contexto, reset do contexto ao reutilizar conexão e retry serializável, usando a role `runtime`.

O CockroachDB do Compose usa certificados TLS e roda como nó único para desenvolvimento. Essa configuração não valida o plano/região de produção, backups, restauração ou controles operacionais do cluster escolhido para o piloto.
