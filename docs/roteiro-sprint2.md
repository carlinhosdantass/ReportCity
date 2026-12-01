# Roteiro da Sprint 2 — 5 minutos

## 0:00–0:30

Apresentar o ReportCity e explicar que o serviço Go calcula a prioridade das ocorrências em paralelo.

## 0:30–2:00

Mostrar a implantação ou suas evidências. Fazer uma chamada à API e, em seguida, parar o serviço Go para mostrar uma ocorrência criada com prioridade `PENDING`.

## 2:00–3:00

Abrir `priority.proto`, executar `buf lint` e chamar o serviço com `grpcurl`, destacando o deadline.

## 3:00–4:00

Executar `docker compose up --build` e mostrar API, serviço de prioridade e PostgreSQL saudáveis.

## 4:00–5:00

Mostrar testes Go, unitários Kotlin, Testcontainers, arquitetura e CI verde. Encerrar com possíveis evoluções do cálculo e da implantação.
