# Client-Server API — Cotação USD/BRL

Sistema em Go com dois programas: um servidor HTTP que consulta a cotação do dólar e persiste no SQLite, e um cliente que consome o servidor e grava o valor em arquivo.

## Requisitos

- [Go](https://go.dev/dl/) 1.22 ou superior

## Como executar

Abra **dois terminais** na raiz do projeto.

### 1. Servidor

```bash
go run server.go
```

O servidor sobe na porta **8080** e expõe `GET /cotacao`.

### 2. Cliente

Com o servidor em execução, no outro terminal:

```bash
go run client.go
```

O cliente chama `http://localhost:8080/cotacao`, lê o campo `bid` da resposta JSON e grava em `cotacao.txt` no formato:

```
Dólar: 5.0882
```

## Timeouts (context)

| Componente              | Operação              | Timeout |
|-------------------------|-----------------------|---------|
| `server.go`             | API externa de câmbio | 200 ms  |
| `server.go`             | INSERT no SQLite      | 10 ms   |
| `client.go`             | Requisição ao servidor| 300 ms  |

Se algum timeout for excedido, o erro é registrado no console do processo correspondente.

## Arquivos gerados

- `cotacoes.db` — banco SQLite com o histórico de cotações
- `cotacao.txt` — última cotação obtida pelo cliente

## API externa

O servidor consome: `https://economia.awesomeapi.com.br/json/last/USD-BRL`
