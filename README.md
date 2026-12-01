# ReportCity

O ReportCity é uma API para registrar problemas urbanos, como buracos, alagamentos e falhas de iluminação. Categorias organizam as ocorrências e a API oferece CRUD completo, filtro e paginação.

Ao criar ou atualizar uma ocorrência, a API consulta um serviço Go que calcula sua prioridade. O cálculo analisa sinais de urgência, impacto e localização em paralelo. Se esse serviço estiver indisponível, a ocorrência ainda é salva com prioridade `PENDING`.

Projeto da disciplina DIM0547 — Desenvolvimento de Sistemas Web II da UFRN.

## Arquitetura

```mermaid
flowchart LR
    Client[Cliente REST] -->|HTTP/JSON| API[API Kotlin/Ktor]
    API -->|SQL| DB[(PostgreSQL)]
    API -->|gRPC com deadline| Priority[Serviço Go de prioridade]
    Priority -. sem acesso .-> DB
```

```text
api/src/main/kotlin/br/ufrn/reportcity/
├── domain/       entidades e portas
├── application/  casos de uso e validações
└── adapters/     HTTP, PostgreSQL, memória e gRPC
```

O domínio não importa Ktor, Exposed, banco, Protobuf ou gRPC. O contrato compartilhado está em `protos/reportcity/priority/v1`.

## No ar

O repositório contém o Blueprint `render.yaml` para implantação da API no Render com PostgreSQL gerenciado no Neon. As credenciais entram como segredos da plataforma, as migrações são executadas pelo comando `api migrate` e o health check usa `/health`.

A URL pública e as evidências da execução devem ser acrescentadas aqui depois que a equipe criar os recursos nas próprias contas. O serviço Go fica fora do deploy gratuito e é avaliado no Docker Compose, conforme explicado em `docs/decisoes/002-implantacao.md`.

## Pré-requisitos

Para rodar o sistema completo, instale somente:

- Docker Desktop 29 ou compatível;
- Docker Compose v2.

Para desenvolvimento sem containers, o projeto usa mise, Java 21, Go 1.25 e Buf 1.71.

## Como rodar

Na raiz do repositório:

```shell
docker compose up --build
```

O primeiro build baixa as imagens e dependências. Ao final, `docker compose ps` deve mostrar `api`, `priority` e `postgres` saudáveis.

- API: `http://localhost:8080`
- Health: `http://localhost:8080/health`
- Swagger UI: `http://localhost:8080/docs`
- OpenAPI: `http://localhost:8080/docs/documentation.yaml`
- gRPC: `localhost:50051`

Para parar:

```shell
docker compose down
```

Para apagar também os dados locais:

```shell
docker compose down -v
```

Variáveis opcionais:

```text
POSTGRES_DB=reportcity
POSTGRES_USER=reportcity
POSTGRES_PASSWORD=reportcity
POSTGRES_PORT=5432
API_PORT=8080
```

## Como testar

Com mise instalado:

```shell
mise install
mise run test
mise run lint:proto
mise run build
```

A suíte Kotlin contém testes unitários dos casos de uso, integração com PostgreSQL real por Testcontainers, integração do cliente gRPC e teste de arquitetura com ArchUnit. A suíte Go testa domínio, concorrência, deadline e o servidor pela pilha gRPC em memória. O CI executa as mesmas verificações.

## Exemplos

Crie uma categoria:

```shell
curl -i -X POST http://localhost:8080/categories \
  -H "Content-Type: application/json" \
  -d '{"name":"Iluminação"}'
```

Crie uma ocorrência usando o ID da categoria:

```shell
curl -i -X POST http://localhost:8080/issues \
  -H "Content-Type: application/json" \
  -d '{"title":"Poste com risco","description":"Risco urgente de acidente perto da escola","neighborhood":"Centro","categoryId":1}'
```

Resposta esperada, com o serviço Go disponível:

```json
{
  "id": 1,
  "title": "Poste com risco",
  "description": "Risco urgente de acidente perto da escola",
  "neighborhood": "Centro",
  "categoryId": 1,
  "priority": "CRITICAL"
}
```

Liste com filtro e paginação:

```shell
curl "http://localhost:8080/issues?categoryId=1&page=0&size=10"
```

## Contrato gRPC

O contrato usa pacote versionado e stubs gerados:

```shell
mise run lint:proto
mise run proto:generate
```

Com o Compose no ar:

```shell
grpcurl -plaintext localhost:50051 list
grpcurl -plaintext localhost:50051 grpc.health.v1.Health/Check
grpcurl -plaintext -max-time 1 -d '{"title":"Alagamento urgente","description":"Avenida bloqueada","neighborhood":"Centro","category_id":1}' localhost:50051 reportcity.priority.v1.PriorityService/CalculatePriority
```

## Migrações

O Flyway aplica as migrações automaticamente na inicialização. Plataformas também podem executar somente as migrações:

```shell
./gradlew :api:installDist
./api/build/install/api/bin/api migrate
```

## Vídeo

Link do vídeo da Sprint 2: **a adicionar pela equipe**.

## Equipe

- Carlos Eduardo Fonseca Dantas — 20240026911;
- Luis Carlos Tavares Xavier — 20240029664;
- Coorte A;
- sem integração com outra disciplina.

## Licença

Distribuído sob a licença MIT. Consulte `LICENSE`.
