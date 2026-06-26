# microservices

Projeto de estudo de **gRPC** e da linguagem **Go**, implementando microserviços com arquitetura hexagonal (Ports & Adapters).

> Este repositório contém a implementação dos serviços. O repositório de contratos Proto ([microservices-proto](https://github.com/Androka2004/microservices-proto)) também é necessário para rodar o projeto.

---

## Sobre o projeto

O objetivo é explorar na prática:

- Comunicação entre serviços via **gRPC / Protocol Buffers**
- A linguagem **Go** e seu ecossistema (módulos, GORM, etc.)
- **Arquitetura Hexagonal**: separação entre lógica de negócio e adaptadores (banco de dados, gRPC, REST)
- Banco de dados **MySQL** via Docker
- Comunicação entre microserviços: o serviço **Order** chama o serviço **Payment** e, em caso de pagamento bem-sucedido, chama o serviço **Shipping** via gRPC

---

## Serviços

### Order (`microservices/order/`)

Responsável por criar pedidos. Ao receber uma requisição gRPC, registra o pedido no banco, chama o serviço Payment para processar o pagamento e, em caso de sucesso, chama o serviço Shipping para registrar a entrega.

```
gRPC request
    ↓
adapters/grpc/server.go      ← traduz proto ↔ domínio, escuta na porta TCP
    ↓ (APIPort)
application/core/api/api.go  ← lógica de negócio (PlaceOrder)
    ↓ (DBPort)              ↘ (PaymentPort)     ↘ (ShippingPort)
adapters/db/db.go            adapters/payment/   adapters/shipping/
GORM / MySQL                 cliente gRPC        cliente gRPC
```

### Payment (`microservices/payment/`)

Responsável por processar pagamentos. Expõe um servidor gRPC que recebe requisições do serviço Order e persiste o registro de cobrança no banco.

```
gRPC request (vindo do Order)
    ↓
adapters/grpc/server.go      ← traduz proto ↔ domínio
    ↓ (APIPort)
application/core/api/api.go  ← lógica de negócio (Charge)
    ↓ (DBPort)
adapters/db/db.go            ← GORM / MySQL
```

### Shipping (`microservices/shipping/`)

Responsável por registrar entregas e calcular o prazo. Recebe o ID do pedido e seus itens; calcula o prazo mínimo de 1 dia, acrescido de 1 dia a cada 5 unidades totais.

```
gRPC request (vindo do Order)
    ↓
adapters/grpc/server.go      ← traduz proto ↔ domínio
    ↓ (APIPort)
application/core/api/api.go  ← lógica de negócio (CreateShipping)
    ↓ (DBPort)
adapters/db/db.go            ← GORM / MySQL
```

---

## Estrutura

```
microservices/
├── init.sql               # Cria os bancos de dados `order`, `payment` e `shipping`
├── order/
│   ├── cmd/main.go
│   ├── config/config.go
│   └── internal/
│       ├── ports/
│       ├── application/core/
│       └── adapters/ (grpc, db, payment, shipping)
├── payment/
│   ├── cmd/main.go
│   ├── config/config.go
│   └── internal/
│       ├── ports/
│       ├── application/core/
│       └── adapters/ (grpc, db)
└── shipping/
    ├── cmd/main.go
    ├── config/config.go
    └── internal/
        ├── ports/
        ├── application/core/
        └── adapters/ (grpc, db)
```

---

## Pré-requisitos

- [Go 1.21+](https://go.dev/dl/)
- [Docker](https://www.docker.com/)
- [grpcurl](https://github.com/fullstorydev/grpcurl) (para testar o servidor)
- Clonar também o repositório [microservices-proto](https://github.com/Androka2004/microservices-proto) na mesma pasta pai

---

## Como rodar

### 1. Subir o banco de dados (MySQL via Docker)

O arquivo `init.sql` cria automaticamente os bancos `order`, `payment` e `shipping`:

```bash
docker run -p 3306:3306 -e MYSQL_ROOT_PASSWORD=minhasenha -v "${PWD}/init.sql:/docker-entrypoint-initdb.d/init.sql" mysql
```

> Execute este comando na raiz do repositório (`microservices/`), onde o `init.sql` está localizado.

### 2. Rodar o serviço Payment

**Atenção:** execute com o terminal dentro da pasta `microservices/payment`.

```bash
DB_DRIVER=mysql DATA_SOURCE_URL='root:minhasenha@tcp(127.0.0.1:3306)/payment' APPLICATION_PORT=3001 ENV=development go run cmd/main.go
```

### 3. Rodar o serviço Shipping

**Atenção:** execute com o terminal dentro da pasta `microservices/shipping`.

```bash
DATA_SOURCE_URL='root:minhasenha@tcp(127.0.0.1:3306)/shipping' APPLICATION_PORT=3002 ENV=development go run cmd/main.go
```

### 4. Rodar o serviço Order

**Atenção:** execute com o terminal dentro da pasta `microservices/order`.

```bash
DATA_SOURCE_URL="root:minhasenha@tcp(127.0.0.1:3306)/order" APPLICATION_PORT=3000 PAYMENT_SERVICE_URL=localhost:3001 SHIPPING_SERVICE_URL=localhost:3002 ENV=development go run cmd/main.go
```

### 5. Fazer uma requisição de teste

Com os três serviços rodando, crie um pedido via `grpcurl`:

```bash
grpcurl -d '{"costumer_id": 123, "order_items": [{"product_code": "PROD-001", "quantity": 4, "unit_price": 12}]}' -plaintext localhost:3000 Order/Create
```

Internamente, o serviço Order chamará o serviço Payment em `localhost:3001` para processar o pagamento e, em seguida, o serviço Shipping em `localhost:3002` para registrar a entrega. Com 4 unidades, o prazo calculado será de **1 dia** (mínimo).

---

## Variáveis de ambiente

### Order

| Variável | Exemplo | Descrição |
|---|---|---|
| `DATA_SOURCE_URL` | `root:senha@tcp(127.0.0.1:3306)/order` | DSN MySQL |
| `APPLICATION_PORT` | `3000` | Porta gRPC do serviço Order |
| `PAYMENT_SERVICE_URL` | `localhost:3001` | Endereço gRPC do serviço Payment |
| `SHIPPING_SERVICE_URL` | `localhost:3002` | Endereço gRPC do serviço Shipping |
| `ENV` | `development` | Habilita gRPC reflection |

### Payment

| Variável | Exemplo | Descrição |
|---|---|---|
| `DB_DRIVER` | `mysql` | Driver do banco de dados |
| `DATA_SOURCE_URL` | `root:senha@tcp(127.0.0.1:3306)/payment` | DSN MySQL |
| `APPLICATION_PORT` | `3001` | Porta gRPC do serviço Payment |
| `ENV` | `development` | Habilita gRPC reflection |

### Shipping

| Variável | Exemplo | Descrição |
|---|---|---|
| `DATA_SOURCE_URL` | `root:senha@tcp(127.0.0.1:3306)/shipping` | DSN MySQL |
| `APPLICATION_PORT` | `3002` | Porta gRPC do serviço Shipping |
| `ENV` | `development` | Habilita gRPC reflection |