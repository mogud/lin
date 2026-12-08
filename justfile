set windows-shell := ["powershell.exe", "-NoLogo", "-Command"]

default:
    @just --list

# 日常必跑门禁：静态检查 + 全部测试
check: vet test

# 静态检查
vet:
    go vet ./...

# 运行全部测试（Go 单元测试 + 自举编译器与 std 原生 Lin 测试）
test:
    go test ./...
    go run ./cmd/lin test compiler
    go run ./cmd/lin test std/path
    go run ./cmd/lin test std/fs
    go run ./cmd/lin test std/json

# 构建 lin CLI
build:
    go build -o .lin/bin/lin ./cmd/lin

# 运行指定 .lin 文件
run file:
    go run ./cmd/lin run {{file}}

# 格式化 Go 源码
fmt:
    gofmt -w ./cmd ./internal

# 自举验证：Stage 0 (Go) -> Stage 1 (Lin) -> Stage 2 (Lin) -> Stage 3 不动点校验 + Stage 2 原生自测
bootstrap:
    New-Item -ItemType Directory -Force -Path .lin\tmp | Out-Null; $env:TMP = (Resolve-Path .lin\tmp).Path; $env:TEMP = $env:TMP; go run ./cmd/lin build compiler -o .lin/bin/lin-stage1.exe; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; & .\.lin\bin\lin-stage1.exe emit-c compiler -o .lin/bin/stage2.c; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; & .\.lin\bin\lin-stage1.exe build compiler -o .lin/bin/lin-stage2.exe; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; & .\.lin\bin\lin-stage2.exe emit-c compiler -o .lin/bin/stage3.c; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; if ((Get-FileHash .lin/bin/stage2.c).Hash -ne (Get-FileHash .lin/bin/stage3.c).Hash) { throw 'bootstrap fixed-point mismatch!' }; & .\.lin\bin\lin-stage2.exe test compiler; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; & .\.lin\bin\lin-stage2.exe test std/path; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; & .\.lin\bin\lin-stage2.exe test std/fs; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; & .\.lin\bin\lin-stage2.exe test std/json; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; Write-Output 'Bootstrap fixed-point OK (stage2.c == stage3.c)'
