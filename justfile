set windows-shell := ["powershell.exe", "-NoLogo", "-Command"]

default:
    @just --list

# 日常必跑门禁：静态检查 + 全部测试
check: vet test

# 静态检查
vet:
    go vet ./...

# 运行全部测试（Go 单元测试 + 自举编译器原生 Lin 测试）
test:
    go test ./...
    go run ./cmd/lin test compiler

# 构建 lin CLI
build:
    go build -o .lin/bin/lin ./cmd/lin

# 运行指定 .lin 文件
run file:
    go run ./cmd/lin run {{file}}

# 格式化 Go 源码
fmt:
    gofmt -w ./cmd ./internal

# 自举验证：Stage 0 (Go) -> Stage 1 (Lin) -> Stage 2 (Lin) -> Stage 3 不动点校验
bootstrap:
    New-Item -ItemType Directory -Force -Path .lin\tmp | Out-Null; $env:TMP = (Resolve-Path .lin\tmp).Path; $env:TEMP = $env:TMP; $files = @('compiler/token.lin','compiler/lexer.lin','compiler/ast.lin','compiler/parser.lin','compiler/sem.lin','compiler/cgen.lin','compiler/gen.lin','compiler/fmt.lin','compiler/main.lin'); go run ./cmd/lin build compiler -o .lin/bin/lin-stage1.exe; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; & .\.lin\bin\lin-stage1.exe emit-c .lin/bin/stage2.c @files; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; & .\.lin\bin\lin-stage1.exe build .lin/bin/lin-stage2.exe internal/runtime/csrc @files; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; & .\.lin\bin\lin-stage2.exe emit-c .lin/bin/stage3.c @files; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; if ((Get-FileHash .lin/bin/stage2.c).Hash -ne (Get-FileHash .lin/bin/stage3.c).Hash) { throw 'bootstrap fixed-point mismatch!' }; Write-Output 'Bootstrap fixed-point OK (stage2.c == stage3.c)'
