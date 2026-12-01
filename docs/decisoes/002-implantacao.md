# ADR 002 — Implantação da API e do banco

## Contexto

O produto final precisa demonstrar uma implantação da API com banco gerenciado, migrações automatizadas, health check e segredos fora do repositório. Plataformas gratuitas normalmente não oferecem comunicação gRPC privada entre dois serviços.

## Decisão

O repositório inclui um Blueprint `render.yaml` para a API no Render e prevê PostgreSQL gerenciado no Neon. `DB_URL`, `DB_USER` e `DB_PASSWORD` são configurados como segredos da plataforma. Antes do deploy, `/app/bin/api migrate` executa o Flyway. O health check usa `/health`.

O serviço Go não é implantado no plano gratuito. A variável `PRIORITY_GRPC_ADDRESS` aponta para um endereço indisponível e comprova que a API continua funcionando com a degradação `PENDING`. Localmente, API, Go e PostgreSQL rodam juntos no Docker Compose.

As imagens podem ser publicadas no GHCR pelo workflow do repositório, usando o token temporário do GitHub Actions.

## Alternativas consideradas

- Hospedar os dois serviços no Render gratuito: descartado pela ausência de rede privada/gRPC no plano gratuito.
- Colocar credenciais no Blueprint: descartado porque segredos não devem entrar no Git.
- Aplicar migrações manualmente: descartado por não ser reproduzível.

## Consequências

- A configuração de deploy é reproduzível e não contém segredos.
- A API pode ser demonstrada sem depender do serviço Go remoto.
- A criação do projeto no Render e do banco Neon exige as contas da equipe e deve ser registrada por logs ou imagens.
- O cálculo real de prioridade é avaliado localmente pelo Compose.
