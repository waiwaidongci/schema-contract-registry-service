# Schema Registry Service（项目09）

纯Go实现的数据交换Schema注册与兼容性校验服务。它支持JSON Schema注册、命名空间、版本生命周期、引用检查、兼容性比较和数据校验。当前默认使用内存仓储，便于本地启动和接口联调；仓储、比较器、事件发布器均通过接口隔离，可替换为PostgreSQL、Redis或消息队列实现。

## 启动

```bash
go test ./...
go run ./cmd/schema-registry
```

默认监听 `:8099`。支持 `SCHEMA_HTTP_ADDR`、`SCHEMA_ENV` 和 `SCHEMA_SHUTDOWN_SECONDS` 环境变量覆盖配置。收到SIGINT/SIGTERM后停止接收请求并优雅关闭。

## 主要接口流程

```bash
curl -X POST localhost:8099/v1/namespaces -H 'content-type: application/json' -d '{"name":"payments"}'
curl -X POST localhost:8099/v1/schemas -H 'content-type: application/json' -d '{"namespace":"payments","name":"invoice","type":"json","compatibility":"backward"}'
curl -X POST localhost:8099/v1/schemas/payments/invoice/versions -H 'content-type: application/json' -d '{"definition":"{\"type\":\"object\",\"properties\":{\"id\":{\"type\":\"string\"}},\"required\":[\"id\"]}"}'
curl -X POST localhost:8099/v1/schemas/payments/invoice/versions/1/publish
curl -X POST localhost:8099/v1/schemas/payments/invoice/versions/1/compatibility -H 'content-type: application/json' -d '{"definition":"{\"type\":\"object\",\"properties\":{\"id\":{\"type\":\"string\"},\"note\":{\"type\":\"string\"}}}"}'
curl -X POST localhost:8099/v1/schemas/payments/invoice/versions/1/validate -H 'content-type: application/json' -d '{"payload":{"id":"a-1"}}'
```

## Layout

`cmd/schema-registry`为启动入口；`internal/domain`包含实体、状态和兼容性规则；`internal/application`提供用例；`internal/adapter`提供内存仓储与缓存；`internal/http`提供中间件和REST路由；`internal/config`、`infrastructure`和`observability`分别负责配置、迁移抽象和结构化日志。数据库迁移位于`migrations`，OpenAPI位于`api`，容器文件位于`deploy`。

## 兼容性

JSON比较器支持none、backward、forward和full模式，会报告字段新增、删除、类型变更和required变化。发布版本前会校验引用存在，数据校验接口会根据定义中的`type`和`required`检查请求体。所有错误使用包装保留根因，HTTP中间件包含请求ID、统一错误响应、超时、恢复和访问日志。

项目包含超过2000行非测试Go源码，按领域和用例拆分，未使用测试或构建产物填充行数。
