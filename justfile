set windows-shell := ["powershell.exe", "-NoLogo", "-Command"]

default:
    @just --list

# 日常必跑门禁：构建 + 全套原生测试 + C-seed 自举不动点验证
check: test bootstrap

# 从 C17 种子构建 .lin/bin/lin-seed
[windows]
seed:
    New-Item -ItemType Directory -Force -Path .lin\tmp, .lin\bin | Out-Null; $env:TMP = (Resolve-Path .lin\tmp).Path; $env:TEMP = $env:TMP; gcc -std=c17 -O1 bootstrap/lin.c runtime/lin_runtime.c -I runtime -o .lin/bin/lin-seed.exe; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

[unix]
seed:
    mkdir -p .lin/tmp .lin/bin
    cc -std=c17 -O1 -pthread bootstrap/lin.c runtime/lin_runtime.c -I runtime -o .lin/bin/lin-seed

# 使用种子编译器构建当前最新的纯 Lin 自举编译器
[windows]
build: seed
    New-Item -ItemType Directory -Force -Path .lin\tmp, .lin\bin | Out-Null; $env:TMP = (Resolve-Path .lin\tmp).Path; $env:TEMP = $env:TMP; & .\.lin\bin\lin-seed.exe build compiler -o .lin/bin/lin.exe; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

[unix]
build: seed
    ./.lin/bin/lin-seed build compiler -o .lin/bin/lin

# 运行全套原生 Lin 测试（编译器 + 标准库 + 核心语言回归测试）
[windows]
test: build
    New-Item -ItemType Directory -Force -Path .lin\tmp | Out-Null; $env:TMP = (Resolve-Path .lin\tmp).Path; $env:TEMP = $env:TMP; & .\.lin\bin\lin.exe test compiler; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; & .\.lin\bin\lin.exe test std/path; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; & .\.lin\bin\lin.exe test std/fs; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; & .\.lin\bin\lin.exe test std/json; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; & .\.lin\bin\lin.exe test tests; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

[unix]
test: build
    ./.lin/bin/lin test compiler
    ./.lin/bin/lin test std/path
    ./.lin/bin/lin test std/fs
    ./.lin/bin/lin test std/json
    ./.lin/bin/lin test tests

# 运行基准测试（@Bench，使用 -O2）
[windows]
bench: build
    New-Item -ItemType Directory -Force -Path .lin\tmp | Out-Null; $env:TMP = (Resolve-Path .lin\tmp).Path; $env:TEMP = $env:TMP; & .\.lin\bin\lin.exe bench compiler; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; & .\.lin\bin\lin.exe bench std/json; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

[unix]
bench: build
    ./.lin/bin/lin bench compiler
    ./.lin/bin/lin bench std/json

# 运行指定 .lin 文件或目录
[windows]
run target: build
    New-Item -ItemType Directory -Force -Path .lin\tmp | Out-Null; $env:TMP = (Resolve-Path .lin\tmp).Path; $env:TEMP = $env:TMP; & .\.lin\bin\lin.exe run {{target}}

[unix]
run target: build
    ./.lin/bin/lin run {{target}}

# 格式化指定 .lin 文件
[windows]
fmt file: build
    & .\.lin\bin\lin.exe fmt -w {{file}}

[unix]
fmt file: build
    ./.lin/bin/lin fmt -w {{file}}

# 纯 C17 种子自举不动点校验：bootstrap/lin.c -> lin-seed -> stage1.c & lin -> stage2.c (stage1.c == stage2.c)
[windows]
bootstrap: seed
    New-Item -ItemType Directory -Force -Path .lin\tmp, .lin\bin | Out-Null; $env:TMP = (Resolve-Path .lin\tmp).Path; $env:TEMP = $env:TMP; & .\.lin\bin\lin-seed.exe emit-c compiler -o .lin/bin/stage1.c; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; & .\.lin\bin\lin-seed.exe build compiler -o .lin/bin/lin.exe; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; & .\.lin\bin\lin.exe emit-c compiler -o .lin/bin/stage2.c; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; if ((Get-FileHash .lin/bin/stage1.c).Hash -ne (Get-FileHash .lin/bin/stage2.c).Hash) { throw 'bootstrap fixed-point mismatch (stage1.c != stage2.c)!' }; Write-Output 'Bootstrap fixed-point OK (stage1.c == stage2.c)'

[unix]
bootstrap: seed
    ./.lin/bin/lin-seed emit-c compiler -o .lin/bin/stage1.c
    ./.lin/bin/lin-seed build compiler -o .lin/bin/lin
    ./.lin/bin/lin emit-c compiler -o .lin/bin/stage2.c
    cmp -s .lin/bin/stage1.c .lin/bin/stage2.c || (echo 'bootstrap fixed-point mismatch (stage1.c != stage2.c)!' >&2 && exit 1)
    echo 'Bootstrap fixed-point OK (stage1.c == stage2.c)'

# 刷新受版本控制的 C17 引导种子 bootstrap/lin.c（仅在引入新语法/发版里程碑时执行）
[windows]
update-seed: bootstrap
    Copy-Item .lin/bin/stage2.c bootstrap/lin.c -Force; Write-Output 'Updated bootstrap/lin.c from stage2.c'

[unix]
update-seed: bootstrap
    cp .lin/bin/stage2.c bootstrap/lin.c
    echo 'Updated bootstrap/lin.c from stage2.c'
