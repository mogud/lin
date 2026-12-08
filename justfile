set windows-shell := ["powershell.exe", "-NoLogo", "-Command"]

default:
    @just --list

# 日常必跑门禁：静态检查 + 全部测试
check: vet test

# 静态检查
vet:
    go vet ./...

# 运行全部测试
test:
    go test ./...

# 构建 lin CLI
build:
    go build -o .lin/bin/lin ./cmd/lin

# 运行指定 .lin 文件
run file:
    go run ./cmd/lin run {{file}}

# 格式化 Go 源码
fmt:
    gofmt -w ./cmd ./internal
