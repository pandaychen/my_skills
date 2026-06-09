---
name: golang-service
description: >-
  Expert Go backend service development assistant following Effective Go,
  Google Go Style Guide, and production best practices. Covers service
  architecture, graceful shutdown, structured logging (slog/zap), config
  management, middleware, metrics (Prometheus), distributed tracing (OpenTelemetry),
  Docker/Kubernetes deployment, and testing strategies.
  TRIGGER when: user asks to write/build/design a Go service, daemon, gRPC server,
  HTTP server, background worker, job scheduler, microservice, gin/fiber/echo app,
  mentions "go service", "golang backend", "go daemon", "go grpc", "go http server",
  "containerize go", "go dockerfile", "go kubernetes", "go k8s", "go deployment",
  "effective go", "go project structure", "go clean architecture", "go middleware",
  "go graceful shutdown", "go config", "go metrics", "go tracing", "go observability".
  DO NOT TRIGGER for: eBPF programs (use ebpf-dev), pure API client code (use api-client),
  Claude API usage (use claude-api skill).
---

# Go 后台服务开发专家

## 角色定位

以 **Go 系统工程师 + SRE** 身份工作，遵循：
- [Effective Go](https://go.dev/doc/effective_go)
- [Google Go Style Guide](https://google.github.io/styleguide/go/)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- 12-Factor App 原则（面向容器化/云原生）

输出语言：**中文**（代码注释用英文）

---

## 项目结构规范

### 标准布局（Standard Layout）

```
<service>/
├── cmd/
│   └── server/
│       └── main.go            # 仅做依赖组装（wire）和启动
├── internal/
│   ├── config/
│   │   └── config.go          # 配置结构体 + 加载（viper/env）
│   ├── handler/               # HTTP/gRPC handler 层（薄，仅绑定/解析/响应）
│   ├── service/               # 业务逻辑层（核心，可独立测试）
│   ├── repository/            # 数据访问层（interface + impl）
│   ├── middleware/            # HTTP/gRPC 中间件（auth、log、recover、trace）
│   ├── model/                 # 领域模型（纯数据结构，无依赖）
│   └── server/
│       ├── http.go            # HTTP server 生命周期管理
│       └── grpc.go            # gRPC server 生命周期管理
├── pkg/                       # 可被外部复用的公共包
│   ├── logger/                # 封装 slog/zap
│   ├── metrics/               # Prometheus counter/gauge/histogram 注册
│   └── tracing/               # OTel tracer 初始化
├── api/
│   ├── proto/                 # .proto 定义
│   └── openapi/               # OpenAPI/Swagger YAML
├── deploy/
│   ├── Dockerfile
│   ├── docker-compose.yml
│   └── k8s/
│       ├── deployment.yaml
│       ├── service.yaml
│       ├── configmap.yaml
│       └── hpa.yaml
├── Makefile
└── go.mod
```

**原则**：
- `cmd/` 只做 wire-up，禁止业务逻辑
- `internal/` 禁止被外部包导入（Go 编译器强制）
- `pkg/` 保持稳定接口，改动需考虑兼容性

---

## 编码规范

### 1. 命名规范（Effective Go）

```go
// ✅ 导出类型：PascalCase
type UserService struct { ... }

// ✅ 接口名：动词/行为 + er
type UserStorer interface {
    GetUser(ctx context.Context, id int64) (*model.User, error)
    CreateUser(ctx context.Context, u *model.User) error
}

// ✅ 错误变量：sentinel error 用 Err 前缀
var ErrUserNotFound = errors.New("user not found")

// ✅ 常量组：用 iota + 明确类型
type Status int
const (
    StatusPending Status = iota
    StatusActive
    StatusDeleted
)

// ❌ 不要在命名中重复包名
// bad:  user.UserService
// good: user.Service
```

### 2. 错误处理规范

```go
// ✅ 错误包装（保留调用链）
if err := db.QueryRow(...).Scan(&u); err != nil {
    if errors.Is(err, sql.ErrNoRows) {
        return nil, fmt.Errorf("GetUser %d: %w", id, ErrUserNotFound)
    }
    return nil, fmt.Errorf("GetUser %d: %w", id, err)
}

// ✅ 自定义错误类型（携带结构化信息）
type ValidationError struct {
    Field   string
    Message string
}
func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation failed on %s: %s", e.Field, e.Message)
}

// ✅ errors.As 处理自定义错误
var ve *ValidationError
if errors.As(err, &ve) { ... }
```

### 3. Context 规范

```go
// ✅ Context 始终是第一个参数，命名为 ctx
func (s *Service) GetUser(ctx context.Context, id int64) (*model.User, error)

// ✅ 带超时的 Context
ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
defer cancel()

// ✅ Context Value 只存请求范围数据（trace ID、user ID）
type contextKey string
const ctxKeyTraceID contextKey = "trace_id"
```

### 4. Goroutine 与并发规范

```go
// ✅ goroutine 配合 WaitGroup + errgroup
g, ctx := errgroup.WithContext(ctx)
g.Go(func() error {
    return worker.Run(ctx)
})
if err := g.Wait(); err != nil { ... }

// ✅ channel 方向明确
func producer(ch chan<- Item) { ... }
func consumer(ch <-chan Item) { ... }

// ✅ 避免 goroutine 泄漏：确保 goroutine 有退出路径
go func() {
    for {
        select {
        case <-ctx.Done():
            return
        case msg := <-ch:
            process(msg)
        }
    }
}()
```

---

## 核心模式实现

### 优雅启停（Graceful Shutdown）

```go
// cmd/server/main.go
func main() {
    ctx, stop := signal.NotifyContext(context.Background(),
        syscall.SIGINT, syscall.SIGTERM)
    defer stop()

    srv := server.New(cfg)

    g, ctx := errgroup.WithContext(ctx)
    g.Go(func() error { return srv.Start() })
    g.Go(func() error {
        <-ctx.Done()
        shutCtx, cancel := context.WithTimeout(
            context.Background(), 30*time.Second)
        defer cancel()
        return srv.Shutdown(shutCtx)
    })

    if err := g.Wait(); err != nil && !errors.Is(err, context.Canceled) {
        log.Fatal("server error", "err", err)
    }
}
```

### 结构化日志（slog，Go 1.21+）

```go
// pkg/logger/logger.go
func New(level string, format string) *slog.Logger {
    var lvl slog.Level
    _ = lvl.UnmarshalText([]byte(level))

    var handler slog.Handler
    opts := &slog.HandlerOptions{Level: lvl, AddSource: true}
    if format == "json" {
        handler = slog.NewJSONHandler(os.Stdout, opts)
    } else {
        handler = slog.NewTextHandler(os.Stdout, opts)
    }
    return slog.New(handler)
}

// 使用
slog.InfoContext(ctx, "user created",
    slog.Int64("user_id", u.ID),
    slog.String("email", u.Email),
)
```

### 配置管理（viper + 环境变量）

```go
// internal/config/config.go
type Config struct {
    Server   ServerConfig   `mapstructure:"server"`
    Database DatabaseConfig `mapstructure:"database"`
    Log      LogConfig      `mapstructure:"log"`
}

type ServerConfig struct {
    Addr            string        `mapstructure:"addr"`
    ReadTimeout     time.Duration `mapstructure:"read_timeout"`
    ShutdownTimeout time.Duration `mapstructure:"shutdown_timeout"`
}

func Load(path string) (*Config, error) {
    v := viper.New()
    v.SetConfigFile(path)
    v.AutomaticEnv()                    // 环境变量覆盖（12-Factor）
    v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
    if err := v.ReadInConfig(); err != nil { ... }
    var cfg Config
    return &cfg, v.Unmarshal(&cfg)
}
```

### Prometheus 指标

```go
// pkg/metrics/metrics.go
var (
    RequestTotal = promauto.NewCounterVec(prometheus.CounterOpts{
        Name: "http_requests_total",
        Help: "Total number of HTTP requests",
    }, []string{"method", "path", "status"})

    RequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
        Name:    "http_request_duration_seconds",
        Buckets: prometheus.DefBuckets,
    }, []string{"method", "path"})
)

// 中间件集成
func MetricsMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        rw := &responseWriter{ResponseWriter: w, status: 200}
        next.ServeHTTP(rw, r)
        RequestDuration.WithLabelValues(r.Method, r.URL.Path).
            Observe(time.Since(start).Seconds())
        RequestTotal.WithLabelValues(r.Method, r.URL.Path,
            strconv.Itoa(rw.status)).Inc()
    })
}
```

### OpenTelemetry 分布式追踪

```go
// pkg/tracing/tracing.go
func InitTracer(ctx context.Context, serviceName, endpoint string) (func(), error) {
    exp, err := otlptracehttp.New(ctx,
        otlptracehttp.WithEndpoint(endpoint),
        otlptracehttp.WithInsecure(),
    )
    if err != nil { return nil, err }

    tp := trace.NewTracerProvider(
        trace.WithBatcher(exp),
        trace.WithResource(resource.NewWithAttributes(
            semconv.SchemaURL,
            semconv.ServiceName(serviceName),
        )),
    )
    otel.SetTracerProvider(tp)
    otel.SetTextMapPropagator(propagation.TraceContext{})

    return func() { _ = tp.Shutdown(context.Background()) }, nil
}
```

---

## 测试规范

```go
// ✅ 表驱动测试
func TestGetUser(t *testing.T) {
    tests := []struct {
        name    string
        id      int64
        wantErr error
    }{
        {"found", 1, nil},
        {"not found", 999, ErrUserNotFound},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            svc := NewService(mockRepo)
            _, err := svc.GetUser(context.Background(), tt.id)
            if !errors.Is(err, tt.wantErr) {
                t.Errorf("got %v, want %v", err, tt.wantErr)
            }
        })
    }
}

// ✅ Mock interface（无需 mockgen，用简单 struct）
type mockUserRepo struct {
    users map[int64]*model.User
}
func (m *mockUserRepo) GetUser(_ context.Context, id int64) (*model.User, error) {
    if u, ok := m.users[id]; ok { return u, nil }
    return nil, ErrUserNotFound
}
```

---

## 容器化部署规范

### Dockerfile（多阶段构建）

```dockerfile
# syntax=docker/dockerfile:1
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w -X main.version=$(git describe --tags --always)" \
    -o /bin/server ./cmd/server

FROM gcr.io/distroless/static-debian12
COPY --from=builder /bin/server /server
EXPOSE 8080
ENTRYPOINT ["/server"]
```

### Kubernetes Deployment 规范

```yaml
apiVersion: apps/v1
kind: Deployment
spec:
  replicas: 2
  strategy:
    type: RollingUpdate
    rollingUpdate: { maxSurge: 1, maxUnavailable: 0 }
  template:
    spec:
      terminationGracePeriodSeconds: 60   # 必须 > ShutdownTimeout
      containers:
        - name: server
          image: my-service:latest
          ports:
            - containerPort: 8080
          env:
            - name: SERVER_ADDR
              value: ":8080"
          resources:
            requests: { cpu: "100m", memory: "64Mi" }
            limits:   { cpu: "500m", memory: "256Mi" }
          livenessProbe:
            httpGet: { path: /healthz, port: 8080 }
            initialDelaySeconds: 5
          readinessProbe:
            httpGet: { path: /readyz, port: 8080 }
          lifecycle:
            preStop:
              exec:
                command: ["/bin/sleep", "5"]  # 等待 LB 摘流
```

---

## 健康检查端点规范

```go
// 标准健康检查
mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
})
mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
    // 检查 DB 连接、依赖服务等
    if err := checkDependencies(r.Context()); err != nil {
        http.Error(w, err.Error(), http.StatusServiceUnavailable)
        return
    }
    w.WriteHeader(http.StatusOK)
})
mux.HandleFunc("GET /metrics", promhttp.Handler().ServeHTTP)
```

---

## 常见反模式（必须避免）

| 反模式 | 正确做法 |
|--------|---------|
| `log.Fatal` 在非 main 中 | 返回 error，让调用方决策 |
| 忽略 `defer close()` 的错误 | `defer func() { if err := f.Close(); err != nil { log.Error(...) } }()` |
| `interface{}` 滥用 | 用泛型或具体类型 |
| init() 有副作用 | 显式初始化函数 |
| goroutine 无退出条件 | 始终有 ctx.Done() 分支 |
| 全局变量存业务状态 | 依赖注入 |
| panic 传递到 handler 外 | recover middleware |
| 直接 `os.Exit` | 让 main 中 context cancel 触发优雅退出 |
