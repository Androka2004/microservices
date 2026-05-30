# microservices

Projeto de estudo de **gRPC** e da linguagem **Go**, implementando um microserviço de pedidos (Order) com arquitetura hexagonal (Ports & Adapters).

> Este repositório contém a implementação do serviço. O repositório de contratos Proto ([microservices-proto](https://github.com/Androka2004/microservices-proto)) também é necessário para rodar o projeto.

---

## Sobre o projeto

O objetivo é explorar na prática:

- Comunicação entre serviços via **gRPC / Protocol Buffers**
- A linguagem **Go** e seu ecossistema (módulos, GORM, etc.)
- **Arquitetura Hexagonal**: separação entre lógica de negócio e adaptadores (banco de dados, gRPC, REST)
- Banco de dados **MySQL** via Docker

---

## Estrutura

```
microservices/order/
├── cmd/main.go                        # Entrypoint
├── config/config.go                   # Leitura de variáveis de ambiente
└── internal/
    ├── ports/                         # Interfaces (APIPort, DBPort)
    ├── application/core/
    │   ├── api/api.go                 # Lógica de negócio (PlaceOrder)
    │   └── domain/order.go            # Entidades de domínio
    └── adapters/
        ├── grpc/server.go             # Servidor gRPC
        ├── db/db.go                   # Adaptador MySQL (GORM)
        └── rest/server.go             # Stub REST (não conectado)
```

---

## Pré-requisitos

- [Go 1.21+](https://go.dev/dl/)
- [Docker](https://www.docker.com/)
- [grpcurl](https://github.com/fullstorydev/grpcurl) (para testar o servidor)
- Clonar também o repositório [microservices-proto](https://github.com/Androka2004/microservices-proto) na mesma pasta pai, pois o `go.mod` referencia o módulo proto via diretiva `replace`

---

## Como rodar

### 1. Subir o banco de dados (MySQL via Docker)

```bash
docker run -p 3306:3306 -e MYSQL_ROOT_PASSWORD=minhasenha -e MYSQL_DATABASE=order mysql
```

O schema é criado automaticamente via auto-migrate do GORM na inicialização do serviço.

### 2. Rodar o servidor gRPC

**Atenção:** este comando deve ser executado com o terminal dentro da pasta `microservices/order`.

```bash
DATA_SOURCE_URL="root:minhasenha@tcp(127.0.0.1:3306)/order" APPLICATION_PORT=3000 ENV=development go run cmd/main.go
```

| Variável | Descrição |
|---|---|
| `DATA_SOURCE_URL` | DSN de conexão MySQL |
| `APPLICATION_PORT` | Porta TCP do servidor gRPC |
| `ENV` | `development` habilita gRPC reflection |

### 3. Fazer uma requisição de teste

Com o servidor rodando, use o `grpcurl` para criar um pedido:

```bash
grpcurl -d '{"costumer_id": 123, "order_items": [{"product_code": "prod", "quantity": 4, "unit_price": 12}]}' -plaintext localhost:3000 Order/Create
```

Resposta esperada:

```json
{
  "order_id": 1
}
```

---

## Variáveis de ambiente

| Variável | Exemplo | Descrição |
|---|---|---|
| `DATA_SOURCE_URL` | `root:senha@tcp(127.0.0.1:3306)/order` | DSN MySQL |
| `APPLICATION_PORT` | `3000` | Porta gRPC |
| `ENV` | `development` | Habilita reflection gRPC |