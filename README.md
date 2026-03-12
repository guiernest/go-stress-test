## Go Stress Test CLI

CLI em Go para realizar testes de carga simples em serviços HTTP.

### Requisitos

- Go 1.22 ou superior
- Docker (para execução via container)

### Estrutura do Projeto

- `cmd/stress-test`: ponto de entrada da aplicação (CLI).
- `internal/stress`: lógica de domínio para execução do teste de carga.

### Como Buildar Localmente

Dentro do diretório do projeto:

```bash
go build -o bin/stress-test ./cmd/stress-test
```

Execução local:

```bash
./bin/stress-test --url=http://google.com --requests=1000 --concurrency=10
```

Parâmetros:

- `--url`: URL do serviço a ser testado (obrigatório).
- `--requests`: número total de requisições a serem realizadas (obrigatório).
- `--concurrency`: número de chamadas simultâneas (obrigatório).
- `--timeout`: timeout em segundos para cada requisição (opcional, padrão 30).

### Como Buildar a Imagem Docker

No diretório raiz do projeto:

```bash
docker build -t go-stress-test .
```

### Como Executar via Docker

Seguindo o formato solicitado:

```bash
docker run --rm go-stress-test --url=http://google.com --requests=1000 --concurrency=10
```

Você pode ajustar os parâmetros conforme necessário:

```bash
docker run --rm go-stress-test \
  --url=http://localhost:8080/health \
  --requests=5000 \
  --concurrency=50 \
  --timeout=10
```

### Saída / Relatório

Ao final da execução, o CLI imprime no console:

- **Tempo total** gasto na execução.
- **Quantidade total** de requests realizados.
- **Quantidade de requests com status HTTP 200**.
- **Distribuição de outros códigos de status HTTP** (ex.: 404, 500, etc.).

