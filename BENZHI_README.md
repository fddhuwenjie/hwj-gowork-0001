# 本质评测环境说明

## 项目

- 项目编号：`hwj-gowork-0001`
- 项目名称：档案借阅登记服务
- 项目说明：支持档案登记、借阅记录、归还和未归还查询的中等偏下 Go 项目

## 固定环境

- Go toolchain：`go1.26.5`
- go.mod language version：`go 1.21`
- GOTOOLCHAIN：`local`
- 支持平台：`linux/amd64`、`linux/arm64`
- Docker 基础镜像：`golang:1.26.5-bookworm`
- Docker manifest：`golang@sha256:53eeac89074db483fdf0ab3be1df32bf6e47562263d2d0d6baa7f26acb4957dd`

## 构建

```bash
./build_benzhi_docker.sh hwj-gowork-0001:benzhi-amd64 linux/amd64
./build_benzhi_docker.sh hwj-gowork-0001:benzhi-arm64 linux/arm64
```

## 运行

```bash
docker run --rm -it --network none hwj-gowork-0001:benzhi-amd64 bash
```

## 容器内验证

```bash
go version
go env GOTOOLCHAIN GOPROXY GOMODCACHE GOCACHE
go test ./...
go vet ./...
go build ./...
```

---

# 项目 README 同步内容

# 档案借阅登记服务

这是一个使用 Go 标准库实现的档案借阅登记服务，提供档案登记、借阅、归还和查询功能。

## 功能特性

- 档案登记：登记新的档案信息。
- 创建借阅记录：为档案创建借阅记录，同一档案存在未归还记录时不允许再次借出。
- 归还借阅记录：根据 loan_id 或 archive_id 归还当前未归还的借阅记录。
- 按借阅人查询未归还记录：返回指定借阅人的所有未归还借阅记录列表。

## 技术栈

- Go 1.21+
- 标准库 `net/http`
- 内存存储（无需外部依赖）

## 项目结构

```
.
├── cmd/
│   └── archiveservice/
│       └── main.go           # 服务入口
├── internal/
│   ├── httpapi/
│   │   └── handler.go        # HTTP 处理器
│   ├── model/
│   │   └── model.go          # 领域模型定义
│   ├── service/
│   │   ├── service.go        # 业务逻辑层
│   │   └── service_test.go   # 业务逻辑单元测试
│   └── store/
│       └── memory.go         # 内存存储实现
├── go.mod
└── README.md
```

## 快速开始

### 运行服务

```bash
go run ./cmd/archiveservice
```

服务默认监听 `:8080`。

### API 接口

#### 1. 登记档案

**请求**

```http
POST /archives
Content-Type: application/json

{
  "id": "A001",
  "name": "项目档案"
}
```

**响应**

```json
{
  "id": "A001",
  "name": "项目档案",
  "created_at": "2025-01-01T00:00:00Z"
}
```

#### 2. 创建借阅记录

**请求**

```http
POST /loans
Content-Type: application/json

{
  "archive_id": "A001",
  "borrower": "张三"
}
```

**响应**

```json
{
  "loan_id": "L001",
  "archive_id": "A001",
  "borrower": "张三",
  "borrowed_at": "2025-01-01T00:00:00Z",
  "status": "active"
}
```

#### 3. 归还借阅记录

**请求（按 loan_id）**

```http
POST /loans/return
Content-Type: application/json

{
  "loan_id": "L001"
}
```

**请求（按 archive_id）**

```http
POST /loans/return
Content-Type: application/json

{
  "archive_id": "A001"
}
```

**响应**

```json
{
  "loan_id": "L001",
  "archive_id": "A001",
  "borrower": "张三",
  "borrowed_at": "2025-01-01T00:00:00Z",
  "returned_at": "2025-01-02T00:00:00Z",
  "status": "returned"
}
```

#### 4. 按借阅人查询未归还记录

**请求**

```http
GET /loans?borrower=张三
```

**响应**

```json
[
  {
    "loan_id": "L002",
    "archive_id": "A002",
    "borrower": "张三",
    "borrowed_at": "2025-01-03T00:00:00Z",
    "status": "active"
  }
]
```

## 运行测试

```bash
go test ./...
```

## 静态检查与构建

```bash
go vet ./...
go build ./...
```
