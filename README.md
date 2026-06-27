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

## Regras de negócio

### Criação de pedido (`Order.PlaceOrder`)

| # | Regra | Condição | Erro retornado |
|---|---|---|---|
| 1 | Limite de quantidade total | Soma das quantidades de todos os itens > 50 | `INVALID_ARGUMENT` |
| 2 | Produto deve existir no catálogo | `product_code` de qualquer item não encontrado na tabela `products` | `NOT_FOUND` |
| 3 | Status inicial | Pedido é salvo com status `Pending` antes de chamar Payment | — |
| 4 | Falha no pagamento | Se Payment retornar erro, o status é atualizado para `Canceled` e o erro é propagado | erro do Payment |
| 5 | Pedido pago | Se Payment tiver sucesso, o status é atualizado para `Paid` antes de chamar Shipping | — |
| 6 | Shipping só ocorre após pagamento | `Ship` é chamado apenas depois do status `Paid` ser persistido | erro do Shipping |

### Cobrança (`Payment.Charge`)

| # | Regra | Condição | Erro retornado |
|---|---|---|---|
| 1 | Limite de valor | Preço total do pedido > R$ 1000,00 | `INVALID_ARGUMENT` |

### Cálculo de prazo de entrega (`Shipping.CreateShipping`)

| # | Regra | Fórmula |
|---|---|---|
| 1 | Prazo mínimo | 1 dia, independente da quantidade |
| 2 | Acréscimo por volume | +1 dia a cada 5 unidades totais: `prazo = 1 + (total_itens / 5)` |

> Exemplos: 4 unidades → 1 dia · 10 unidades → 3 dias · 25 unidades → 6 dias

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

A estrutura de pastas esperada é:

```
pasta-pai/
├── microservices/       ← este repositório
└── microservices-proto/ ← repositório de contratos proto
```

---

## Como rodar

Há duas formas de rodar o projeto: com **Docker Compose** (recomendado) ou **manualmente** com `go run`.

---

### Opção 1 — Docker Compose

Sobe o banco de dados e os três serviços com um único comando. Execute a partir da pasta `microservices/`:

```bash
docker compose up --build
```

O `--build` reconstrói as imagens a cada execução. Para subidas subsequentes sem mudanças no código, pode omiti-lo:

```bash
docker compose up
```

Para derrubar tudo:

```bash
docker compose down
```

> **Atenção:** o build context do compose aponta para `..` (a pasta pai), que precisa conter tanto `microservices/` quanto `microservices-proto/`. Certifique-se de que ambos os repositórios estão clonados lado a lado conforme a estrutura acima.

---

### Opção 2 — Manual (go run)

#### 1. Subir o banco de dados (MySQL via Docker)

O arquivo `init.sql` cria automaticamente os bancos `order`, `payment` e `shipping`:

```bash
docker run -p 3306:3306 -e MYSQL_ROOT_PASSWORD=minhasenha -v "${PWD}/init.sql:/docker-entrypoint-initdb.d/init.sql" mysql
```

> Execute este comando dentro da pasta `microservices/`, onde o `init.sql` está localizado.

#### 2. Rodar o serviço Payment

```bash
cd payment
DB_DRIVER=mysql DATA_SOURCE_URL='root:minhasenha@tcp(127.0.0.1:3306)/payment' APPLICATION_PORT=3001 ENV=development go run cmd/main.go
```

#### 3. Rodar o serviço Shipping

```bash
cd shipping
DATA_SOURCE_URL='root:minhasenha@tcp(127.0.0.1:3306)/shipping' APPLICATION_PORT=3002 ENV=development go run cmd/main.go
```

#### 4. Rodar o serviço Order

```bash
cd order
DATA_SOURCE_URL="root:minhasenha@tcp(127.0.0.1:3306)/order" APPLICATION_PORT=3000 PAYMENT_SERVICE_URL=localhost:3001 SHIPPING_SERVICE_URL=localhost:3002 ENV=development go run cmd/main.go
```

---

### Requisição de teste

Com os três serviços rodando (por qualquer uma das opções), crie um pedido via `grpcurl`:

```bash
grpcurl -d '{"costumer_id": 123, "order_items": [{"product_code": "PROD-001", "quantity": 4, "unit_price": 12}]}' -plaintext localhost:3000 Order/Create
```

O serviço Order chamará Payment em `:3001` e, em caso de sucesso, Shipping em `:3002`. Com 4 unidades, o prazo calculado será de **1 dia** (mínimo).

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