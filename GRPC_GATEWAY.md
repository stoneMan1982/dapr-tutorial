# gRPC-Gateway Service

这个项目已经完全支持 gRPC 和 REST API（通过 gRPC-Gateway）。

## 概览

- **gRPC Server**: 监听在 `:50051`
- **HTTP Gateway**: 监听在 `:8080`，自动转换 REST 请求到 gRPC

## 启动服务

### 前置条件

1. MongoDB 运行在 `localhost:27017`（或在 `config.yaml` 中配置）
2. 所有依赖已安装：`go mod tidy`

### 运行方式

```bash
go run ./cmd/grpc-gateway/main.go
```

或编译后运行：

```bash
go build -o grpc-gateway ./cmd/grpc-gateway
./grpc-gateway
```

启动后会显示：

```
Connected to MongoDB!
gRPC server listening on :50051
HTTP Gateway listening on http://localhost:8080

Available endpoints:
  POST   /v1/users          - Create user
  GET    /v1/users/{id}    - Get user
  PATCH  /v1/users/{id}    - Update user
  DELETE /v1/users/{id}    - Delete user
  GET    /v1/users         - List users
```

## REST API 示例

### 创建用户

```bash
curl -X POST http://localhost:8080/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Alice",
    "email": "alice@example.com"
  }'
```

响应：
```json
{
  "user": {
    "id": "507f1f77bcf86cd799439011",
    "name": "Alice",
    "email": "alice@example.com",
    "created_at": "2026-05-29T13:50:00Z",
    "updated_at": "2026-05-29T13:50:00Z"
  }
}
```

### 获取用户

```bash
curl http://localhost:8080/v1/users/507f1f77bcf86cd799439011
```

### 列表用户（游标分页）

第一页，获取前 2 条：

```bash
curl http://localhost:8080/v1/users?limit=2
```

响应：
```json
{
  "users": [
    {...},
    {...}
  ],
  "next_cursor": "507f1f77bcf86cd799439012"
}
```

下一页，使用 `next_cursor`：

```bash
curl "http://localhost:8080/v1/users?limit=2&after_id=507f1f77bcf86cd799439012"
```

### 更新用户

```bash
curl -X PATCH http://localhost:8080/v1/users/507f1f77bcf86cd799439011 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Alice Updated",
    "email": "alice.new@example.com"
  }'
```

### 删除用户

```bash
curl -X DELETE http://localhost:8080/v1/users/507f1f77bcf86cd799439011
```

## gRPC 客户端调用

使用 `grpcurl` 工具（需要先安装）：

```bash
# 创建用户
grpcurl -plaintext -d '{"name": "Bob", "email": "bob@example.com"}' \
  localhost:50051 api.user.v1.UserService/CreateUser

# 列表用户
grpcurl -plaintext -d '{"limit": 2}' \
  localhost:50051 api.user.v1.UserService/ListUsers
```

## 直接使用 gRPC

参考 `api/user/v1/user_grpc.pb.go` 中的接口定义，可以编写 Go 客户端代码。

## 项目结构

```
.
├── api/
│   ├── proto/user/v1/user.proto     - 服务定义
│   └── user/v1/                      - 生成的 Go 代码
│       ├── user.pb.go                - 消息类型
│       ├── user_grpc.pb.go           - gRPC 接口
│       └── user.pb.gw.go             - gRPC-Gateway
├── internal/
│   ├── handler/grpc.go               - gRPC 服务实现
│   └── user/                         - 业务逻辑
├── cmd/grpc-gateway/main.go          - 服务启动点
└── go.mod
```

## 重新生成 protobuf 代码

如果修改了 `.proto` 文件，运行：

```bash
protoc -I api/proto \
  --go_out=. --go_opt=module=dapr-tutorial \
  --go-grpc_out=. --go-grpc_opt=module=dapr-tutorial \
  --grpc-gateway_out=. --grpc-gateway_opt=module=dapr-tutorial \
  .\api\proto\user\v1\user.proto
```

确保 PATH 中包含 `%GOPATH%\bin`。

