# ADR 001 — Serviço de cálculo de prioridade

## Contexto

Ocorrências urbanas precisam ser ordenadas para que as mais urgentes sejam atendidas primeiro. O cálculo considera sinais independentes de urgência, impacto e localização. Esse processamento pode crescer com novas regras ou integrações externas e não deve atrasar nem impedir o cadastro de uma ocorrência.

## Decisão

O cálculo fica em um serviço Go separado. Ele recebe os dados da ocorrência por gRPC, executa os analisadores em paralelo e devolve nível, pontuação e sinais. O serviço usa `context.Context`, respeita o prazo do cliente e não acessa o PostgreSQL. A API continua dona do CRUD e persiste apenas o resultado recebido.

A comunicação é acessória: se o serviço estiver indisponível ou exceder 800 ms, a API salva a ocorrência com prioridade `PENDING` e continua respondendo.

## Alternativas consideradas

- Calcular dentro da API: misturaria o CRUD com um processamento que pode crescer e esperar fontes externas.
- Dividir as tabelas entre os serviços: criaria acoplamento pelo banco e impediria evolução independente.
- Comunicação HTTP: funcionaria, mas gRPC foi escolhido pelo contrato tipado compartilhado e pela exigência da disciplina.

## Consequências

- O serviço pode evoluir e escalar separadamente.
- A API permanece disponível sem o Go.
- Há mais um processo, um contrato versionado e tratamento de falhas para manter.
- O modo `PENDING` torna explícita a degradação do cálculo.
