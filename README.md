# bookmark-management

API quản lý bookmark viết bằng Go + Gin.

## Yêu cầu

- Go **1.27.4** trở lên (xem `go.mod`)
- `make` (trên Windows chạy qua Git Bash / `sh` của Git)
- [swag](https://github.com/swaggo/swag) để sinh Swagger docs: `go install github.com/swaggo/swag/cmd/swag@latest`
- [mockery](https://github.com/vektra/mockery) để sinh mock: cấu hình trong `.mockery.yaml`

## Chạy nhanh

```sh
make install   # go mod tidy
make run       # chạy server ở :8080
```

Hoặc sinh lại Swagger docs rồi chạy:

```sh
make dev-run
```

## Chạy bằng Docker Compose

Chạy API cùng Redis, không cần cài Go:

```sh
docker compose up --build -d   # build image, chạy api (:8080) + redis (:6379)
docker compose logs -f api     # xem log
docker compose down            # dừng; thêm -v để xoá luôn dữ liệu Redis
```

- Redis có healthcheck, `api` chỉ khởi động khi Redis sẵn sàng.
- Dữ liệu Redis lưu ở volume `redis-data`.
- Biến môi trường đặt trong `docker-compose.yml` (`API_APP_PORT`, `API_LOG_LEVEL`, `API_REDIS_ADDRESS`).
- Image build từ `docs/` có sẵn, không chạy `swag init`: sửa annotation thì chạy `make swagger` trước khi build.

## Cấu hình

Đọc từ biến môi trường:

| Biến           | Mặc định                | Ý nghĩa                                       |
|----------------|-------------------------|-----------------------------------------------|
| `APP_PORT`     | `8080`                  | Cổng HTTP                                     |
| `SERVICE_NAME` | `bookmark-management`   | Tên service trả về ở health check             |
| `INSTANCE_ID`  | UUID ngẫu nhiên mỗi lần chạy | ID instance trả về ở health check        |
| `LOG_LEVEL`    | `info`                  | Mức log: `trace`, `debug`, `info`, `warn`, `error`, ...; giá trị sai thì dùng `info` |
| `RATE_LIMIT_CAPACITY` | `20`             | Số request tối đa gửi dồn một lúc (sức chứa bucket) của mỗi IP |
| `RATE_LIMIT_PER_SECOND` | `5`            | Số token nạp lại mỗi giây, nhận số lẻ (vd. `0.5`) |
| `TRUSTED_PROXIES` | (trống)              | IP/CIDR của reverse proxy, cách nhau bởi dấu phẩy. Chạy sau Nginx/load balancer thì **phải** đặt, nếu không mọi client bị tính chung một IP |

### Rate limit

`/v1/links/*` giới hạn theo IP bằng token bucket lưu trong Redis (nhiều instance dùng chung). Hết token trả `429` kèm header `Retry-After` (giây). Redis lỗi thì bỏ qua giới hạn.

## Endpoints

| Method | Path              | Mô tả                                   |
|--------|-------------------|-----------------------------------------|
| GET    | `/health-check`   | Trạng thái service                      |
| GET    | `/genpass`        | Sinh mật khẩu ngẫu nhiên 12 ký tự       |
| GET    | `/swagger/index.html` | Swagger UI                          |

Ví dụ:

```sh
curl localhost:8080/health-check
# {"instance-id":"...","message":"OK","service-name":"bookmark-management"}

curl localhost:8080/genpass
# {"password":"..."}
```

## Giao diện web (`web/`)

React + TypeScript (Vite), gồm form rút gọn link (chọn thời gian hết hạn, copy link) và form mở link rút gọn từ code.

```sh
# chạy API + Redis trước (make run hoặc docker compose up -d), rồi:
cd web
npm install
npm run dev      # http://localhost:5173
```

Khi dev, Vite proxy `/v1/*` sang `http://localhost:8080` nên không cần CORS. Nếu deploy frontend ở domain khác API, build với `VITE_API_URL=https://api.example.com npm run build` và bật CORS cho domain đó ở backend.

## Make targets

| Lệnh            | Việc làm                                                         |
|-----------------|------------------------------------------------------------------|
| `make install`  | `go mod tidy`                                                    |
| `make fmt`      | `go fmt ./...`                                                   |
| `make vet`      | `go vet ./...`                                                   |
| `make test`     | Chạy test + coverage, xuất `coverage.out` và `coverage.html`     |
| `make test-cover` | Chạy test, in coverage từng package                           |
| `make build`    | Build binary vào `bin/`                                          |
| `make run`      | `go run ./cmd/api`                                               |
| `make swagger`  | Sinh lại `docs/` từ annotation                                   |
| `make mock`     | Sinh lại mock vào `internal/mocks/`                              |
| `make clean`    | Xoá `bin/`                                                       |
| `make dev-run`  | `make swagger` rồi `make run`                                    |
| `make web-install` | `npm install` trong `web/`                                    |
| `make web-dev`  | Chạy giao diện ở http://localhost:5173 (cần API đang chạy)       |
| `make web-build` | Build giao diện ra `web/dist/`                                  |
| `make web-lint` | ESLint cho `web/`                                                |

### Coverage

`make test` dùng `-coverpkg=./...` để tính coverage chéo package (integration test tính cho cả `internal/api`), rồi lọc bỏ code sinh tự động theo regex `COVERAGE_EXCLUDE` trong `Makefile` (`internal/mocks`, `docs`, `cmd`). Số % in ra khi chạy `go test` là **trước** khi lọc; xem số thật bằng:

```sh
go tool cover -func=coverage.out
```

## Cấu trúc thư mục

```
cmd/api/                  entrypoint (main.go, annotation Swagger chung)
docs/                     Swagger docs sinh bởi swag — không sửa tay
internal/api/             config, Gin engine, đăng ký route
internal/handler/         HTTP handlers
internal/service/         business logic
internal/mocks/           mock sinh bởi mockery — không sửa tay
internal/integration_test/ test gọi endpoint qua engine thật
web/                      giao diện React + TypeScript (Vite)
```
