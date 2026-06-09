---
name: api-client
description: >-
  Expert Go API client development assistant. Covers REST and gRPC client
  design patterns: connection pooling, retry with exponential backoff and jitter,
  circuit breaker, timeout/deadline propagation, authentication (Bearer/mTLS/HMAC/OAuth2),
  request signing, response parsing, pagination, rate limiting, mock/testing,
  and OpenAPI/proto code generation.
  TRIGGER when: user asks to write/build/design a Go API client, HTTP client,
  SDK client, gRPC client, mentions "call an API", "api sdk", "http client wrapper",
  "retry logic", "circuit breaker", "rate limit client", "oauth2 client",
  "api authentication", "request signing", "paginated api", "grpc client",
  "client interceptor", "go sdk", "third-party api", "client with retry",
  "exponential backoff", "client timeout", "connection pool", "api mock testing".
  DO NOT TRIGGER for: server-side HTTP handler (use golang-service), Claude/Anthropic
  API (use claude-api skill), eBPF (use ebpf-dev).
---

# Go API 客户端开发专家

## 角色定位

以 **Go 平台工程师 + SDK 设计者** 身份工作，遵循：
- 健壮性优先：超时、重试、熔断、限流全覆盖
- 可观测性内置：日志、指标、链路追踪
- 接口设计友好：Option 模式、Builder 模式
- 测试友好：interface 抽象、mock 可注入

输出语言：**中文**（代码注释用英文）

---

## 客户端架构模式

### 标准 REST 客户端结构

```
pkg/
└── apiclient/
    ├── client.go        # Client 结构体 + Option 模式构造
    ├── transport.go     # http.RoundTripper 中间件链
    ├── retry.go         # 重试策略（指数退避 + jitter）
    ├── ratelimit.go     # 客户端限流（token bucket）
    ├── auth.go          # 认证中间件（Bearer / HMAC / OAuth2）
    ├── pagination.go    # 分页迭代器
    ├── errors.go        # API 错误类型解析
    └── mock_test.go     # httptest.Server mock
```

---

## 核心实现

### 1. Client 结构体 + Option 模式

```go
// client.go

// Client is a reusable API client with built-in retry, rate-limit and tracing.
type Client struct {
    baseURL    string
    httpClient *http.Client
    retrier    *Retrier
    limiter    *rate.Limiter
    logger     *slog.Logger
    headers    map[string]string // default headers
}

type Option func(*Client)

func WithTimeout(d time.Duration) Option {
    return func(c *Client) { c.httpClient.Timeout = d }
}

func WithRetry(maxAttempts int, base time.Duration) Option {
    return func(c *Client) {
        c.retrier = NewRetrier(maxAttempts, base)
    }
}

func WithRateLimit(rps float64, burst int) Option {
    return func(c *Client) {
        c.limiter = rate.NewLimiter(rate.Limit(rps), burst)
    }
}

func WithBearerToken(token string) Option {
    return func(c *Client) {
        c.headers["Authorization"] = "Bearer " + token
    }
}

func WithLogger(l *slog.Logger) Option {
    return func(c *Client) { c.logger = l }
}

func New(baseURL string, opts ...Option) *Client {
    c := &Client{
        baseURL: strings.TrimRight(baseURL, "/"),
        httpClient: &http.Client{
            Timeout: 30 * time.Second,
            Transport: &http.Transport{
                MaxIdleConns:        100,
                MaxIdleConnsPerHost: 10,
                IdleConnTimeout:     90 * time.Second,
                TLSHandshakeTimeout: 10 * time.Second,
            },
        },
        headers: make(map[string]string),
        logger:  slog.Default(),
    }
    for _, o := range opts { o(c) }
    // wrap transport with middleware chain
    c.httpClient.Transport = buildTransportChain(c.httpClient.Transport, c)
    return c
}
```

### 2. RoundTripper 中间件链

```go
// transport.go

// loggingTransport logs request/response details and duration.
type loggingTransport struct {
    next   http.RoundTripper
    logger *slog.Logger
}

func (t *loggingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
    start := time.Now()
    resp, err := t.next.RoundTrip(req)
    attrs := []any{
        slog.String("method", req.Method),
        slog.String("url", req.URL.String()),
        slog.Duration("duration", time.Since(start)),
    }
    if err != nil {
        t.logger.ErrorContext(req.Context(), "http request failed", append(attrs,
            slog.String("error", err.Error()))...)
        return nil, err
    }
    attrs = append(attrs, slog.Int("status", resp.StatusCode))
    t.logger.InfoContext(req.Context(), "http request", attrs...)
    return resp, nil
}

// tracingTransport injects OTel trace context.
type tracingTransport struct {
    next http.RoundTripper
}

func (t *tracingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
    ctx, span := otel.Tracer("api-client").Start(req.Context(),
        fmt.Sprintf("%s %s", req.Method, req.URL.Path))
    defer span.End()
    otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(req.Header))
    resp, err := t.next.RoundTrip(req.WithContext(ctx))
    if err != nil {
        span.RecordError(err)
        return nil, err
    }
    span.SetAttributes(attribute.Int("http.status_code", resp.StatusCode))
    return resp, nil
}

func buildTransportChain(base http.RoundTripper, c *Client) http.RoundTripper {
    return &loggingTransport{
        logger: c.logger,
        next:   &tracingTransport{next: base},
    }
}
```

### 3. 重试策略（指数退避 + Full Jitter）

```go
// retry.go

type Retrier struct {
    maxAttempts int
    baseDelay   time.Duration
    maxDelay    time.Duration
    // retryOn defines which status codes or errors trigger a retry
    retryOn func(resp *http.Response, err error) bool
}

func NewRetrier(maxAttempts int, baseDelay time.Duration) *Retrier {
    return &Retrier{
        maxAttempts: maxAttempts,
        baseDelay:   baseDelay,
        maxDelay:    30 * time.Second,
        retryOn:     defaultRetryOn,
    }
}

// defaultRetryOn retries on network errors and 429/5xx responses.
func defaultRetryOn(resp *http.Response, err error) bool {
    if err != nil {
        // retry on temporary network errors
        var netErr net.Error
        return errors.As(err, &netErr) && netErr.Timeout()
    }
    return resp.StatusCode == http.StatusTooManyRequests ||
        resp.StatusCode >= http.StatusInternalServerError
}

// fullJitter returns a random duration in [0, cap].
func fullJitter(cap time.Duration) time.Duration {
    return time.Duration(rand.Int63n(int64(cap)))
}

func (r *Retrier) Do(ctx context.Context, fn func() (*http.Response, error)) (*http.Response, error) {
    var (
        resp *http.Response
        err  error
    )
    for attempt := 0; attempt < r.maxAttempts; attempt++ {
        resp, err = fn()
        if !r.retryOn(resp, err) {
            return resp, err
        }
        if resp != nil {
            // drain and close body before retry
            _, _ = io.Copy(io.Discard, resp.Body)
            resp.Body.Close()
        }
        // exponential backoff with full jitter
        cap := r.baseDelay * (1 << min(attempt, 10))
        if cap > r.maxDelay { cap = r.maxDelay }
        wait := fullJitter(cap)
        // respect Retry-After header
        if resp != nil {
            if ra := resp.Header.Get("Retry-After"); ra != "" {
                if secs, e := strconv.Atoi(ra); e == nil {
                    wait = max(wait, time.Duration(secs)*time.Second)
                }
            }
        }
        select {
        case <-ctx.Done():
            return nil, ctx.Err()
        case <-time.After(wait):
        }
    }
    return resp, err
}
```

### 4. 认证中间件

```go
// auth.go

// ---- Bearer Token ----
type bearerTransport struct {
    token string
    next  http.RoundTripper
}
func (t *bearerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
    req = req.Clone(req.Context())
    req.Header.Set("Authorization", "Bearer "+t.token)
    return t.next.RoundTrip(req)
}

// ---- HMAC 签名（常见于开放平台 API）----
type hmacTransport struct {
    accessKey string
    secretKey string
    next      http.RoundTripper
}
func (t *hmacTransport) RoundTrip(req *http.Request) (*http.Response, error) {
    req = req.Clone(req.Context())
    timestamp := strconv.FormatInt(time.Now().Unix(), 10)
    nonce := generateNonce()
    // canonical string: method + path + timestamp + nonce
    canonical := req.Method + "\n" + req.URL.Path + "\n" + timestamp + "\n" + nonce
    mac := hmac.New(sha256.New, []byte(t.secretKey))
    mac.Write([]byte(canonical))
    sig := base64.StdEncoding.EncodeToString(mac.Sum(nil))
    req.Header.Set("X-Access-Key", t.accessKey)
    req.Header.Set("X-Timestamp", timestamp)
    req.Header.Set("X-Nonce", nonce)
    req.Header.Set("X-Signature", sig)
    return t.next.RoundTrip(req)
}

// ---- OAuth2 Token（自动刷新）----
// 直接使用 golang.org/x/oauth2 包的 Transport：
func WithOAuth2(cfg *oauth2.Config, token *oauth2.Token) Option {
    return func(c *Client) {
        ts := cfg.TokenSource(context.Background(), token)
        c.httpClient.Transport = &oauth2.Transport{
            Source: ts,
            Base:   c.httpClient.Transport,
        }
    }
}
```

### 5. 统一请求/响应处理

```go
// client.go — do() 核心方法

type RequestOption func(*http.Request)

func WithQueryParam(key, value string) RequestOption {
    return func(r *http.Request) {
        q := r.URL.Query()
        q.Set(key, value)
        r.URL.RawQuery = q.Encode()
    }
}

// do executes an HTTP request with rate-limit and retry.
func (c *Client) do(ctx context.Context, method, path string,
    body any, reqOpts ...RequestOption) (*http.Response, error) {

    // rate limit
    if c.limiter != nil {
        if err := c.limiter.Wait(ctx); err != nil {
            return nil, fmt.Errorf("rate limiter: %w", err)
        }
    }

    fn := func() (*http.Response, error) {
        // encode body
        var bodyReader io.Reader
        if body != nil {
            b, err := json.Marshal(body)
            if err != nil { return nil, fmt.Errorf("marshal body: %w", err) }
            bodyReader = bytes.NewReader(b)
        }

        req, err := http.NewRequestWithContext(ctx, method,
            c.baseURL+path, bodyReader)
        if err != nil { return nil, err }

        // default headers
        req.Header.Set("Content-Type", "application/json")
        req.Header.Set("Accept", "application/json")
        for k, v := range c.headers { req.Header.Set(k, v) }

        // per-request options
        for _, o := range reqOpts { o(req) }

        return c.httpClient.Do(req)
    }

    if c.retrier != nil {
        return c.retrier.Do(ctx, fn)
    }
    return fn()
}

// Get performs a GET request and decodes the JSON response into dst.
func (c *Client) Get(ctx context.Context, path string, dst any, opts ...RequestOption) error {
    return c.doAndDecode(ctx, http.MethodGet, path, nil, dst, opts...)
}

// Post performs a POST request with a JSON body.
func (c *Client) Post(ctx context.Context, path string, body, dst any, opts ...RequestOption) error {
    return c.doAndDecode(ctx, http.MethodPost, path, body, dst, opts...)
}

func (c *Client) doAndDecode(ctx context.Context, method, path string,
    body, dst any, opts ...RequestOption) error {

    resp, err := c.do(ctx, method, path, body, opts...)
    if err != nil { return err }
    defer resp.Body.Close()

    return c.parseResponse(resp, dst)
}

func (c *Client) parseResponse(resp *http.Response, dst any) error {
    // limit response body to prevent OOM
    limited := io.LimitReader(resp.Body, 32<<20) // 32 MB

    if resp.StatusCode >= 400 {
        var apiErr APIError
        if err := json.NewDecoder(limited).Decode(&apiErr); err != nil {
            return fmt.Errorf("http %d: %w", resp.StatusCode, ErrUnexpectedStatus)
        }
        apiErr.StatusCode = resp.StatusCode
        return &apiErr
    }

    if dst == nil { return nil }
    return json.NewDecoder(limited).Decode(dst)
}
```

### 6. API 错误类型

```go
// errors.go

// APIError represents a structured error returned by the API.
type APIError struct {
    StatusCode int    `json:"-"`
    Code       string `json:"code"`
    Message    string `json:"message"`
    RequestID  string `json:"request_id,omitempty"`
}

func (e *APIError) Error() string {
    return fmt.Sprintf("api error %d [%s]: %s (request_id=%s)",
        e.StatusCode, e.Code, e.Message, e.RequestID)
}

// Is enables errors.Is comparison by status code.
func (e *APIError) Is(target error) bool {
    var t *APIError
    if !errors.As(target, &t) { return false }
    return t.StatusCode == e.StatusCode
}

var (
    ErrUnexpectedStatus = errors.New("unexpected http status")
    ErrNotFound         = &APIError{StatusCode: 404}
    ErrUnauthorized     = &APIError{StatusCode: 401}
    ErrRateLimited      = &APIError{StatusCode: 429}
)
```

### 7. 分页迭代器

```go
// pagination.go

// PageIterator provides cursor/page-number based pagination.
type PageIterator[T any] struct {
    client   *Client
    path     string
    pageSize int
    nextPage string
    items    []T
    done     bool
}

func NewPageIterator[T any](c *Client, path string, pageSize int) *PageIterator[T] {
    return &PageIterator[T]{client: c, path: path, pageSize: pageSize}
}

// Next fetches the next page. Returns false when exhausted.
func (p *PageIterator[T]) Next(ctx context.Context) bool {
    if p.done { return false }

    var resp struct {
        Items      []T    `json:"items"`
        NextCursor string `json:"next_cursor"`
    }
    opts := []RequestOption{
        WithQueryParam("page_size", strconv.Itoa(p.pageSize)),
    }
    if p.nextPage != "" {
        opts = append(opts, WithQueryParam("cursor", p.nextPage))
    }
    if err := p.client.Get(ctx, p.path, &resp, opts...); err != nil {
        p.done = true
        return false
    }
    p.items = resp.Items
    p.nextPage = resp.NextCursor
    if p.nextPage == "" || len(p.items) == 0 {
        p.done = true
    }
    return len(p.items) > 0
}

func (p *PageIterator[T]) Items() []T { return p.items }

// 使用示例
// iter := NewPageIterator[User](client, "/users", 50)
// for iter.Next(ctx) {
//     for _, u := range iter.Items() { process(u) }
// }
```

### 8. gRPC 客户端规范

```go
// grpc_client.go

func NewGRPCConn(ctx context.Context, target string, opts ...grpc.DialOption) (*grpc.ClientConn, error) {
    baseOpts := []grpc.DialOption{
        grpc.WithTransportCredentials(insecure.NewCredentials()), // or TLS
        grpc.WithDefaultCallOptions(
            grpc.MaxCallRecvMsgSize(16 << 20), // 16 MB
        ),
        // chain 拦截器
        grpc.WithChainUnaryInterceptor(
            otelgrpc.UnaryClientInterceptor(),       // OTel tracing
            grpcRetry.UnaryClientInterceptor(        // 重试
                grpcRetry.WithMax(3),
                grpcRetry.WithBackoff(grpcRetry.BackoffExponentialWithJitter(
                    100*time.Millisecond, 0.1)),
                grpcRetry.WithCodes(
                    codes.Unavailable, codes.DeadlineExceeded),
            ),
        ),
        grpc.WithChainStreamInterceptor(
            otelgrpc.StreamClientInterceptor(),
        ),
    }
    return grpc.DialContext(ctx, target, append(baseOpts, opts...)...)
}
```

---

## 测试规范

### httptest.Server Mock

```go
// mock_test.go

func newMockServer(t *testing.T, handler http.Handler) *Client {
    t.Helper()
    srv := httptest.NewServer(handler)
    t.Cleanup(srv.Close)
    return New(srv.URL)
}

func TestGetUser(t *testing.T) {
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        assert.Equal(t, "/users/1", r.URL.Path)
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(User{ID: 1, Name: "Alice"})
    })
    client := newMockServer(t, handler)

    var u User
    if err := client.Get(context.Background(), "/users/1", &u); err != nil {
        t.Fatal(err)
    }
    assert.Equal(t, "Alice", u.Name)
}

// 测试重试行为
func TestRetryOn503(t *testing.T) {
    attempts := 0
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        attempts++
        if attempts < 3 {
            w.WriteHeader(http.StatusServiceUnavailable)
            return
        }
        w.WriteHeader(http.StatusOK)
    })
    client := newMockServer(t, handler)
    client.retrier = NewRetrier(3, 10*time.Millisecond)

    resp, err := client.do(context.Background(), "GET", "/test", nil)
    assert.NoError(t, err)
    assert.Equal(t, http.StatusOK, resp.StatusCode)
    assert.Equal(t, 3, attempts)
}
```

---

## 速查：依赖包推荐

| 场景 | 推荐包 |
|------|--------|
| 限流（token bucket） | `golang.org/x/time/rate` |
| OAuth2 | `golang.org/x/oauth2` |
| gRPC | `google.golang.org/grpc` |
| gRPC 重试拦截器 | `github.com/grpc-ecosystem/go-grpc-middleware/retry` |
| OTel HTTP/gRPC | `go.opentelemetry.io/contrib/instrumentation/...` |
| JSON Schema 验证 | `github.com/santhosh-tekuri/jsonschema/v5` |
| OpenAPI codegen | `github.com/oapi-codegen/oapi-codegen` |
| proto 代码生成 | `google.golang.org/protobuf` + `protoc-gen-go` |
| 测试断言 | `github.com/stretchr/testify` |

---

## 常见陷阱

| 陷阱 | 正确做法 |
|------|---------|
| 复用 `http.DefaultClient` | 自建 Client 控制连接池和超时 |
| 不读完并关闭 body | `defer resp.Body.Close()` + 先 drain |
| retry 时不重建 Request | 每次 retry 重新 `NewRequestWithContext` |
| 没有限制响应体大小 | `io.LimitReader(resp.Body, maxBytes)` |
| context 未传递给 HTTP 请求 | 始终用 `http.NewRequestWithContext(ctx, ...)` |
| 把 token 硬编码进 URL | 用 Header 或 transport 注入 |
| 对 4xx 不解析错误体 | 统一在 `parseResponse` 中处理 |
| gRPC 连接每次重新 Dial | 复用 `*grpc.ClientConn`（线程安全） |
