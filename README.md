# Microservice Architecture Documentation

## 🏗️ Arsitektur Sistem

Proyek ini menggunakan **arsitektur microservice** dengan komponen-komponen berikut:

```
┌─────────────────┐    ┌──────────────────┐    ┌──────────────────┐
│   GraphQL       │    │   Account        │    │   Catalog        │
│   Gateway       │◄──►│   Service        │    │   Service        │
│   (Port: 8082)  │    │   (Port: 8080)   │    │   (Port: 8081)   │
└─────────────────┘    └──────────────────┘    └──────────────────┘
         │                       │                       │
         │              ┌────────▼────────┐     ┌────────▼────────┐
         │              │  PostgreSQL     │     │  PostgreSQL     │
         │              │  Account DB     │     │  Catalog DB     │
         │              │  (Port: 5432)   │     │  (Port: 5433)   │
         │              └─────────────────┘     └─────────────────┘
         │
         ▼
┌─────────────────┐
│   Frontend      │
│   (GraphQL      │
│   Playground)   │
└─────────────────┘
```

## 🔧 Komponen Utama

### 1. Account Service (gRPC)

**Lokasi**: `/account`
**Port**: 8080
**Database**: PostgreSQL (Port 5432)

**Fungsi**:

- Mengelola data akun pengguna
- CRUD operations untuk Account entity
- Menggunakan gRPC untuk komunikasi

**Files Utama**:

- `account.proto` - Definisi service dan message gRPC
- `service.go` - Business logic layer
- `repository.go` - Data access layer (PostgreSQL)
- `server.go` - gRPC server implementation
- `client.go` - gRPC client untuk komunikasi
- `cmd/account/main.go` - Entry point aplikasi

**API Methods**:

```protobuf
service AccountService {
    rpc PostAccount (PostAccountRequest) returns (PostAccountResponse)
    rpc GetAccount (GetAccountRequest) returns (GetAccountResponse)
    rpc GetAccounts (GetAccountsRequest) returns (GetAccountsResponse)
}
```

### 2. Catalog Service (gRPC)

**Lokasi**: `/catalog`
**Port**: 8081
**Database**: PostgreSQL (Port 5433)

**Fungsi**:

- Mengelola data produk/katalog
- CRUD operations untuk Product entity
- Support pencarian produk berdasarkan nama/deskripsi

**Files Utama**:

- `catalog.proto` - Definisi service dan message gRPC
- `service.go` - Business logic layer
- `repository.go` - Data access layer (PostgreSQL)
- `server.go` - gRPC server implementation
- `client.go` - gRPC client untuk komunikasi
- `cmd/catalog/main.go` - Entry point aplikasi

**API Methods**:

```protobuf
service CatalogService {
    rpc PostProduct (PostProductRequest) returns (PostProductResponse)
    rpc GetProduct (GetProductRequest) returns (GetProductResponse)
    rpc GetProducts (GetProductsRequest) returns (GetProductsResponse)
}
```

### 3. GraphQL Gateway

**Lokasi**: `/graphql`
**Port**: 8082
**Framework**: gqlgen

**Fungsi**:

- API Gateway yang menggunakan GraphQL
- Menggabungkan data dari multiple microservices
- Single entry point untuk frontend applications
- Auto-generated resolvers dan schema

**Files Utama**:

- `schema.graphql` - GraphQL schema definition
- `generated.go` - Auto-generated code by gqlgen
- `graph.go` - Server setup dan configuration
- `query_resolver.go` - Query resolvers
- `mutation_resolver.go` - Mutation resolvers
- `account_resolver.go` - Account-specific resolvers
- `models_gen.go` - Auto-generated models

**GraphQL Schema**:

```graphql
type Query {
  accounts(pagination: PaginationInput, id: String): [Account!]!
  products(pagination: PaginationInput, query: String, id: String): [Product!]!
}

type Mutation {
  createAccount(account: AccountInput!): Account
  createProduct(product: ProductInput!): Product
  createOrder(order: OrderInput!): Order
}
```

## 🔄 Alur Data Flow

### 1. Startup Flow

```
1. PostgreSQL containers start → Database initialization with SQL scripts
2. Account Service starts → Connects to account database
3. Catalog Service starts → Connects to catalog database
4. GraphQL Gateway starts → Establishes gRPC connections to services
5. All services ready → System operational
```

### 2. Request Flow (Create Account)

```
Client → GraphQL Gateway → Account Service → PostgreSQL
   ↑            ↓                ↓             ↓
Response  ←   Response    ←   gRPC Call   ←  SQL INSERT
```

**Detail Steps**:

1. **Client** mengirim GraphQL mutation `createAccount`
2. **GraphQL Gateway** menerima request di `mutation_resolver.go`
3. **Gateway** memanggil `accountClient.PostAccount()` via gRPC
4. **Account Service** menerima gRPC call di `server.go`
5. **Service Layer** (`service.go`) memproses business logic
6. **Repository Layer** (`repository.go`) menyimpan ke database
7. **Response** dikembalikan melalui chain yang sama

### 3. Request Flow (Query Products)

```
Client → GraphQL Gateway → Catalog Service → PostgreSQL
   ↑            ↓               ↓             ↓
Response  ←   Response   ←   gRPC Call   ←  SQL SELECT
```

## 🛠️ Technology Stack

### Backend

- **Language**: Go 1.21
- **gRPC**: Google's RPC framework
- **GraphQL**: gqlgen framework
- **Database**: PostgreSQL 13
- **ORM**: Native SQL with database/sql

### Infrastructure

- **Containerization**: Docker & Docker Compose
- **Service Discovery**: Docker networking
- **Environment Config**: envconfig library

### Key Libraries

```go
github.com/99designs/gqlgen          // GraphQL framework
google.golang.org/grpc              // gRPC implementation
github.com/lib/pq                   // PostgreSQL driver
github.com/segmentio/ksuid          // Unique ID generation
github.com/kelseyhightower/envconfig // Environment configuration
github.com/tinrab/retry             // Retry logic
```

## 🗄️ Database Schema

### Account Database

```sql
CREATE TABLE IF NOT EXISTS accounts (
    id VARCHAR PRIMARY KEY,
    name VARCHAR NOT NULL
);
```

### Catalog Database

```sql
CREATE TABLE IF NOT EXISTS products (
    id VARCHAR PRIMARY KEY,
    name VARCHAR NOT NULL,
    description TEXT,
    price DECIMAL(10,2) NOT NULL
);
```

## 🚀 Running the Application

### Prerequisites

- Docker & Docker Compose
- Go 1.21+ (for development)
- Protocol Buffers compiler (protoc)

### Startup Commands

```bash
# Build and start all services
docker-compose up --build

# Start specific service
docker-compose up account_service
```

### Service URLs

- **GraphQL Playground**: http://localhost:8082/playground
- **GraphQL API**: http://localhost:8082/graphql
- **Account Service**: localhost:8080 (gRPC)
- **Catalog Service**: localhost:8081 (gRPC)

### Environment Variables

```bash
# Account Service
DATABASE_URL=postgres://postgres:postgres@account_db:5432/account?sslmode=disable

# Catalog Service
DATABASE_URL=postgres://postgres:postgres@catalog_db:5432/catalog?sslmode=disable

# GraphQL Gateway
ACCOUNT_SERVICE_URL=account_service:8080
CATALOG_SERVICE_URL=catalog_service:8081
ORDER_SERVICE_URL=  # Not implemented yet
```

## 🔍 Testing GraphQL API

### Create Account

```graphql
mutation {
  createAccount(account: { name: "John Doe" }) {
    id
    name
  }
}
```

### Get Accounts

```graphql
query {
  accounts {
    id
    name
  }
}
```

### Create Product

```graphql
mutation {
  createProduct(
    product: { name: "Laptop", description: "Gaming laptop", price: 1500.00 }
  ) {
    id
    name
    description
    price
  }
}
```

### Get Products with Search

```graphql
query {
  products(query: "laptop") {
    id
    name
    description
    price
  }
}
```

## 🔧 Development Workflow

### Adding New Service

1. Create new folder structure (`/new-service`)
2. Define `.proto` file
3. Generate gRPC code: `protoc --go_out=. --go-grpc_out=. service.proto`
4. Implement service interface, repository, and server
5. Add to docker-compose.yml
6. Update GraphQL schema and resolvers

### Regenerating GraphQL Code

```bash
cd graphql
go run github.com/99designs/gqlgen generate
```

### Protocol Buffer Generation

```bash
# For account service
cd account
protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative account.proto

# For catalog service
cd catalog
protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative catalog.proto
```

## 🐛 Common Issues & Solutions

### 1. gRPC Connection Issues

```bash
# Check if services are running
docker-compose ps

# Check logs
docker-compose logs account_service
```

### 2. Database Connection Issues

```bash
# Check database status
docker-compose logs account_db

# Manual database connection test
docker-compose exec account_db psql -U postgres -d account
```

### 3. GraphQL Schema Issues

```bash
# Regenerate GraphQL code
cd graphql && go run github.com/99designs/gqlgen generate
```

## 🔮 Future Enhancements

### Order Service

- Implement Order microservice untuk mengelola pesanan
- Integration dengan Account dan Catalog services
- Complete GraphQL resolver untuk orders

### Authentication & Authorization

- JWT token implementation
- Service-to-service authentication
- Role-based access control

### Monitoring & Observability

- Prometheus metrics
- Jaeger tracing
- Centralized logging

### Performance Optimization

- Database indexing
- Connection pooling
- gRPC connection multiplexing
- Redis caching layer

---

_Dokumentasi ini menjelaskan arsitektur lengkap dari microservice system menggunakan Go, gRPC, GraphQL, dan PostgreSQL._


* Dia menggunakan proto untuk GRPC