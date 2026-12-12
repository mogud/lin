set windows-shell := ["powershell.exe", "-NoLogo", "-Command"]

default:
    @just --list

# 日常必跑门禁：Windows、Linux 与 Apple Silicon macOS 默认走纯 Native 真自举闭环
[windows]
check: check-native

[unix]
check:
    @if [ "$(uname -s)" = "Linux" ] || ( [ "$(uname -s)" = "Darwin" ] && [ "$(uname -m)" = "arm64" ] ); then just check-native; else just check-c; fi

# 原生 x86_64 门禁：全套原生后端测试 + 无外部 gcc/linker 真自举不动点
[windows]
check-native: test-native bootstrap-native

[unix]
check-native: test-native bootstrap-native

# 冻结的 C17 种子兼容回归门禁（仅作冷启动验证与遗留回退对照）
[windows]
check-c: test-c bootstrap

[unix]
check-c: test-c bootstrap

# 全量双重门禁（Native 主力 + 冻结 C17 回退基线）
[windows]
check-all: check-native check-c

[unix]
check-all: check-native check-c

# 从 C17 种子构建 .lin/bin/lin-seed
[windows]
seed:
    New-Item -ItemType Directory -Force -Path .lin\tmp, .lin\bin | Out-Null; $env:TMP = (Resolve-Path .lin\tmp).Path; $env:TEMP = $env:TMP; gcc -std=c17 -O1 bootstrap/lin.c runtime/c/lin_core.c runtime/c/lin_shim.c -I runtime/c -o .lin/bin/lin-seed.exe; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

[unix]
seed:
    mkdir -p .lin/tmp .lin/bin
    cc -std=c17 -O1 -pthread bootstrap/lin.c runtime/c/lin_core.c runtime/c/lin_shim.c -I runtime/c -o .lin/bin/lin-seed

# 使用种子编译器构建当前最新的纯 Lin 自举编译器（Windows 下直接用 --native 产出）
[windows]
build: seed
    New-Item -ItemType Directory -Force -Path .lin\tmp, .lin\bin | Out-Null; $env:TMP = (Resolve-Path .lin\tmp).Path; $env:TEMP = $env:TMP; if (Test-Path .lin\bin\lin.exe.old) { Remove-Item .lin\bin\lin.exe.old -Force -ErrorAction SilentlyContinue }; if (Test-Path .lin\bin\lin.exe) { Move-Item .lin\bin\lin.exe .lin\bin\lin.exe.old -Force -ErrorAction SilentlyContinue }; & .\.lin\bin\lin-seed.exe build --native compiler -o .lin/bin/lin.exe; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

[unix]
build: seed
    @if [ "$(uname -s)" = "Linux" ] && [ "$(uname -m)" = "x86_64" ]; then ./.lin/bin/lin-seed build --native compiler -o .lin/bin/lin; else ./.lin/bin/lin-seed build compiler -o .lin/bin/lin; fi

# 使用当前编译器零外部 gcc/linker 直接生成原生可执行编译器
[windows]
build-native: build
    New-Item -ItemType Directory -Force -Path .lin\tmp, .lin\bin | Out-Null; $env:TMP = (Resolve-Path .lin\tmp).Path; $env:TEMP = $env:TMP; & .\.lin\bin\lin.exe build --native compiler -o .lin/bin/lin-native.exe; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

[unix]
build-native: build
    ./.lin/bin/lin build --native compiler -o .lin/bin/lin-native

# 运行全套 Lin 测试（Windows 与 Linux x86_64 默认 Native；其他 Unix 暂走 C17）
[windows]
test: build
    New-Item -ItemType Directory -Force -Path .lin\tmp | Out-Null; $env:TMP = (Resolve-Path .lin\tmp).Path; $env:TEMP = $env:TMP; & .\.lin\bin\lin.exe test; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

[unix]
test: build
    ./.lin/bin/lin test

# 使用冻结 C17 后端（--cgen）运行全工作区测试
[windows]
test-c: build
    New-Item -ItemType Directory -Force -Path .lin\tmp | Out-Null; $env:TMP = (Resolve-Path .lin\tmp).Path; $env:TEMP = $env:TMP; & .\.lin\bin\lin.exe test --cgen; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

[unix]
test-c: build
    ./.lin/bin/lin test --cgen

# 使用纯 Native x86_64 后端（零 gcc/linker）运行全工作区测试
[windows]
test-native: build
    New-Item -ItemType Directory -Force -Path .lin\tmp | Out-Null; $env:TMP = (Resolve-Path .lin\tmp).Path; $env:TEMP = $env:TMP; & .\.lin\bin\lin.exe test --native; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

[unix]
test-native: build
    ./.lin/bin/lin test --native

# 运行基准测试（@Bench，使用 -O2，由根目录 lin.toml [workspace] 驱动）
[windows]
bench: build
    New-Item -ItemType Directory -Force -Path .lin\tmp | Out-Null; $env:TMP = (Resolve-Path .lin\tmp).Path; $env:TEMP = $env:TMP; & .\.lin\bin\lin.exe bench; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

[unix]
bench: build
    ./.lin/bin/lin bench

# 运行指定 .lin 文件或目录（若已存在 .lin/bin/lin 则直接复用；改动 compiler 后请先执行 just build）
[windows]
run target:
    if (-not (Test-Path .lin\bin\lin.exe)) { just build; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE } }; New-Item -ItemType Directory -Force -Path .lin\tmp | Out-Null; $env:TMP = (Resolve-Path .lin\tmp).Path; $env:TEMP = $env:TMP; & .\.lin\bin\lin.exe run {{target}}; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

[unix]
run target:
    [ -x ./.lin/bin/lin ] || just build
    ./.lin/bin/lin run {{target}}

# 格式化指定 .lin 文件（若已存在 .lin/bin/lin 则直接复用）
[windows]
fmt file:
    if (-not (Test-Path .lin\bin\lin.exe)) { just build; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE } }; & .\.lin\bin\lin.exe fmt -w {{file}}; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

[unix]
fmt file:
    [ -x ./.lin/bin/lin ] || just build
    ./.lin/bin/lin fmt -w {{file}}

# 纯 C17 种子自举不动点校验：bootstrap/lin.c -> lin-seed -> stage1.c & lin -> stage2.c (stage1.c == stage2.c)
[windows]
bootstrap: build
    $ErrorActionPreference = 'Stop'; New-Item -ItemType Directory -Force -Path .lin\tmp, .lin\bin | Out-Null; $env:TMP = (Resolve-Path .lin\tmp).Path; $env:TEMP = $env:TMP; & .\.lin\bin\lin-seed.exe emit-c compiler -o .lin/bin/stage1.c; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; & .\.lin\bin\lin.exe emit-c compiler -o .lin/bin/stage2.c; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; $sha = [System.Security.Cryptography.SHA256]::Create(); $h1 = [System.BitConverter]::ToString($sha.ComputeHash([System.IO.File]::ReadAllBytes((Resolve-Path .lin/bin/stage1.c).Path))).Replace('-', ''); $h2 = [System.BitConverter]::ToString($sha.ComputeHash([System.IO.File]::ReadAllBytes((Resolve-Path .lin/bin/stage2.c).Path))).Replace('-', ''); if ($h1.Length -ne 64 -or $h1 -ne $h2) { throw "bootstrap fixed-point mismatch (stage1.c=$h1 != stage2.c=$h2)!" }; Write-Output "Bootstrap fixed-point OK (stage1.c == stage2.c, SHA256: $h1)"

[unix]
bootstrap: build
    ./.lin/bin/lin-seed emit-c compiler -o .lin/bin/stage1.c
    ./.lin/bin/lin emit-c compiler -o .lin/bin/stage2.c
    cmp -s .lin/bin/stage1.c .lin/bin/stage2.c || (echo 'bootstrap fixed-point mismatch (stage1.c != stage2.c)!' >&2 && exit 1)
    echo 'Bootstrap fixed-point OK (stage1.c == stage2.c)'

# 纯 Native x86_64 真自举不动点校验（零外部 gcc/linker）：stage1 == stage2 且通过 lin test --native
[windows]
bootstrap-native: build
    $ErrorActionPreference = 'Stop'; New-Item -ItemType Directory -Force -Path .lin\tmp, .lin\bin | Out-Null; $env:TMP = (Resolve-Path .lin\tmp).Path; $env:TEMP = $env:TMP; & .\.lin\bin\lin.exe build --native compiler -o .lin/bin/lin-native-stage1.exe; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; & .\.lin\bin\lin-native-stage1.exe build --native compiler -o .lin/bin/lin-native-stage2.exe; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; $sha = [System.Security.Cryptography.SHA256]::Create(); $h1 = [System.BitConverter]::ToString($sha.ComputeHash([System.IO.File]::ReadAllBytes((Resolve-Path .lin/bin/lin-native-stage1.exe).Path))).Replace('-', ''); $h2 = [System.BitConverter]::ToString($sha.ComputeHash([System.IO.File]::ReadAllBytes((Resolve-Path .lin/bin/lin-native-stage2.exe).Path))).Replace('-', ''); Write-Output "stage1 SHA256: $h1"; Write-Output "stage2 SHA256: $h2"; if ($h1.Length -ne 64 -or $h1 -ne $h2) { throw "native bootstrap fixed-point mismatch (stage1=$h1 != stage2=$h2)!" }; & .\.lin\bin\lin-native-stage2.exe test --native; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; Write-Output 'Native bootstrap fixed-point OK (lin-native-stage1.exe == lin-native-stage2.exe)'

[unix]
bootstrap-native: build
    set -e; ./.lin/bin/lin build --native compiler -o .lin/bin/lin-native-stage1; ./.lin/bin/lin-native-stage1 build --native compiler -o .lin/bin/lin-native-stage2; if command -v sha256sum >/dev/null 2>&1; then h1=$(sha256sum .lin/bin/lin-native-stage1 | awk '{print $1}'); h2=$(sha256sum .lin/bin/lin-native-stage2 | awk '{print $1}'); else h1=$(shasum -a 256 .lin/bin/lin-native-stage1 | awk '{print $1}'); h2=$(shasum -a 256 .lin/bin/lin-native-stage2 | awk '{print $1}'); fi; echo "stage1 SHA256: $h1"; echo "stage2 SHA256: $h2"; if [ -z "$h1" ] || [ "$h1" != "$h2" ]; then echo "native bootstrap fixed-point mismatch (stage1=$h1 != stage2=$h2)!" >&2; exit 1; fi; ./.lin/bin/lin-native-stage2 test --native; echo 'Native bootstrap fixed-point OK (lin-native-stage1 == lin-native-stage2)'

# 刷新受版本控制的 C17 引导种子 bootstrap/lin.c（仅在引入新语法/发版里程碑时执行）
[windows]
update-seed: bootstrap
    Copy-Item .lin/bin/stage2.c bootstrap/lin.c -Force; Write-Output 'Updated bootstrap/lin.c from stage2.c'

[unix]
update-seed: bootstrap
    cp .lin/bin/stage2.c bootstrap/lin.c
    echo 'Updated bootstrap/lin.c from stage2.c'

# 重新从 runtime/*.lin 生成 runtime/c/lin_core.c
[windows]
update-runtime: build
    & .\.lin\bin\lin.exe emit-c runtime --no-runtime --all-platforms -o runtime/c/lin_core.c; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; Write-Output 'Updated runtime/c/lin_core.c from runtime/*.lin'

[unix]
update-runtime: build
    ./.lin/bin/lin emit-c runtime --no-runtime --all-platforms -o runtime/c/lin_core.c
    echo 'Updated runtime/c/lin_core.c from runtime/*.lin'

# 将 editors/vscode 以软链/Junction 方式安装到本地 VS Code 扩展目录（可传自定义扩展目录）
[windows]
install-vscode ext_dir="": build
    $base = if ('{{ext_dir}}' -ne '') { '{{ext_dir}}' } else { Join-Path $env:USERPROFILE '.vscode\extensions' }; New-Item -ItemType Directory -Force -Path $base | Out-Null; $dst = Join-Path $base 'lin-lang'; if (Test-Path $dst) { cmd /c rmdir "$dst" 2>$null; if (Test-Path $dst) { Remove-Item -Recurse -Force $dst } }; $src = (Resolve-Path 'editors\vscode').Path; New-Item -ItemType Junction -Path $dst -Target $src | Out-Null; Write-Output "Installed Lin VS Code extension: $dst -> $src"

[unix]
install-vscode ext_dir="": build
    base="{{ext_dir}}"; [ -z "$base" ] && base="$HOME/.vscode/extensions"; mkdir -p "$base"; dst="$base/lin-lang"; rm -rf "$dst"; src="$(pwd)/editors/vscode"; ln -s "$src" "$dst"; echo "Installed Lin VS Code extension: $dst -> $src"

# 卸载本地 VS Code 扩展目录中的 lin-lang 链接
[windows]
uninstall-vscode ext_dir="":
    $base = if ('{{ext_dir}}' -ne '') { '{{ext_dir}}' } else { Join-Path $env:USERPROFILE '.vscode\extensions' }; $dst = Join-Path $base 'lin-lang'; if (Test-Path $dst) { cmd /c rmdir "$dst" 2>$null; if (Test-Path $dst) { Remove-Item -Recurse -Force $dst }; Write-Output "Removed $dst" } else { Write-Output "Not installed: $dst" }

[unix]
uninstall-vscode ext_dir="":
    base="{{ext_dir}}"; [ -z "$base" ] && base="$HOME/.vscode/extensions"; dst="$base/lin-lang"; if [ -L "$dst" ] || [ -e "$dst" ]; then rm -rf "$dst"; echo "Removed $dst"; else echo "Not installed: $dst"; fi

# 将 editors/vscode 打包为可安装的 .vsix 扩展包（默认输出到 .lin/bin/）
[windows]
package-vscode version="" out_dir=".lin/bin":
    $ErrorActionPreference = 'Stop'; New-Item -ItemType Directory -Force -Path .lin\tmp, '{{out_dir}}' | Out-Null; $stage = Join-Path (Resolve-Path .lin\tmp).Path 'vsix_stage'; if (Test-Path $stage) { Remove-Item -Recurse -Force $stage }; New-Item -ItemType Directory -Force -Path $stage | Out-Null; Copy-Item 'editors\vscode\*' $stage -Recurse -Force; Copy-Item 'LICENSE' (Join-Path $stage 'LICENSE') -Force; $verArg = '{{version}}'; $outAbs = (Resolve-Path '{{out_dir}}').Path; $pkgVer = node -e "const fs=require('fs'),p=require('path');const f=p.join(process.argv[1],'package.json');const d=JSON.parse(fs.readFileSync(f,'utf8'));const v=process.argv[2];if(v){const m=v.match(/^\d+\.\d+\.\d+/);if(m)d.version=m[0];fs.writeFileSync(f,JSON.stringify(d,null,2)+'\n');}console.log(v||d.version);" "$stage" "$verArg"; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; $outFile = Join-Path $outAbs ("lin-$pkgVer-vscode.vsix"); Push-Location $stage; try { npx --yes @vscode/vsce package --out $outFile; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE } } finally { Pop-Location; Remove-Item -Recurse -Force $stage -ErrorAction SilentlyContinue }; Write-Output "Packaged VS Code extension: $outFile"

[unix]
package-vscode version="" out_dir=".lin/bin":
    set -e; mkdir -p .lin/tmp "{{out_dir}}"; stage="$(pwd)/.lin/tmp/vsix_stage"; rm -rf "$stage"; mkdir -p "$stage"; cp -r editors/vscode/. "$stage/"; cp LICENSE "$stage/LICENSE"; out_abs="$(cd "{{out_dir}}" && pwd)"; pkg_ver="$(node -e 'const fs=require("fs"),p=require("path");const f=p.join(process.argv[1],"package.json");const d=JSON.parse(fs.readFileSync(f,"utf8"));const v=process.argv[2];if(v){const m=v.match(/^[0-9]+\.[0-9]+\.[0-9]+/);if(m)d.version=m[0];fs.writeFileSync(f,JSON.stringify(d,null,2)+"\n");}console.log(v||d.version);' "$stage" "{{version}}")"; out_file="${out_abs}/lin-${pkg_ver}-vscode.vsix"; (cd "$stage" && npx --yes @vscode/vsce package --out "$out_file"); rm -rf "$stage"; echo "Packaged VS Code extension: $out_file"

# 将自举 Lin 编译器直接编译为无服务器浏览器 Playground 使用的 site/lin-compiler.wasm 与 site/vfs.json
[windows]
build-playground-wasm: build
    & .\.lin\bin\lin.exe build --target wasm32-freestanding compiler -o site/lin-compiler.wasm; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; node -e "const fs=require('fs');const paths=['runtime/types.lin','runtime/containers.lin','runtime/strings.lin','runtime/wasm/wasm_shim.lin','std/strings/strings.lin','std/json/json.lin','std/path/path.lin'];const vfs={};for(const p of paths){vfs[p]=fs.readFileSync(p,'utf8').replace(/\r/g,'');}fs.writeFileSync('site/vfs.json',JSON.stringify(vfs),'utf8');console.log('built site/vfs.json ('+paths.length+' files)');"

[unix]
build-playground-wasm: build
    ./.lin/bin/lin build --target wasm32-freestanding compiler -o site/lin-compiler.wasm
    node -e "const fs=require('fs');const paths=['runtime/types.lin','runtime/containers.lin','runtime/strings.lin','runtime/wasm/wasm_shim.lin','std/strings/strings.lin','std/json/json.lin','std/path/path.lin'];const vfs={};for(const p of paths){vfs[p]=fs.readFileSync(p,'utf8').replace(/\r/g,'');}fs.writeFileSync('site/vfs.json',JSON.stringify(vfs),'utf8');console.log('built site/vfs.json ('+paths.length+' files)');"

# 启动本地静态 HTTP 服务预览 site/（含 WASM Playground，默认 http://localhost:8080）
preview-site port="8080":
    node -e "const http=require('http'),fs=require('fs'),path=require('path');const root=path.resolve('site');const mime={'.html':'text/html; charset=utf-8','.js':'application/javascript; charset=utf-8','.css':'text/css; charset=utf-8','.json':'application/json; charset=utf-8','.wasm':'application/wasm','.svg':'image/svg+xml','.png':'image/png'};http.createServer((req,res)=>{const u=(req.url||'/').split('?')[0];const f=path.join(root,u==='/'?'index.html':u);if(!f.startsWith(root)||!fs.existsSync(f)||fs.statSync(f).isDirectory()){res.writeHead(404);res.end('Not Found');return;}res.writeHead(200,{'Content-Type':mime[path.extname(f)]||'application/octet-stream'});fs.createReadStream(f).pipe(res);}).listen({{port}},()=>console.log('Lin site preview: http://localhost:{{port}}'));"
