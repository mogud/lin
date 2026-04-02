# lin Go 后端 MVP Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 实现 lin 编译器的最小可验证闭环：从单文件源代码解析与语义分析，生成可读 Go 源码，并能通过 `go run` 运行 `test_main.lin`（Hello World + return 0）。

**Architecture:** 采用前端 AST → 无类型但 SSA/CFG 的 LIR → 语义分析+类型定型到 TIR(SSA/CFG) → Go 代码生成的管线。表达式解析使用 Pratt；运算符 precedence 表通过 package 头部扫描（package/import/operator）构建，且运算符必须先声明/导入后使用。

**Tech Stack:** Go（标准库 `go/parser`/`go/format` 可选），本仓库内自研 tokenizer/parser/IR，测试使用 `go test`。

---

## 参考文档

- Spec: `docs/superpowers/specs/2026-04-02-lin-compiler-pipeline-design.md`
- 示例源码：`test_main.lin`

## 语法规范资产（必须先有，MVP 最小化即可）

本计划要求在开始实现 lexer/parser 之前，先落两份“规范定义”文件（后续可迭代更新，但必须存在，且测试应以其为依据）：

- `syntax/lin.peg.md`：最小 PEG（覆盖：`func`、block、`return`、调用、字面量、以及可选的 `package/import/operator` 头部骨架）
- `syntax/pratt-table.md`：最小 Pratt 表定义（内置运算符 + 用户运算符声明的字段模型；并说明“未声明运算符报错”）

## 输入约定（MVP）

- 单文件输入路径：仓库根目录的 `test_main.lin`
- `test_main.lin`（当前内容）应至少满足：
  - 输出一行 `Hello, World!`
  - 以进程退出码 0 结束

### `test_main.lin` 的语法契约（MVP 固定）

本阶段固定 `test_main.lin` 的最小语法形状为：

```lin
func main(): Int {
    println("Hello, World!")
    return 0
}
```

约定：
- **本阶段不要求 `package/import/operator` 头部**（从而 MVP 能尽快跑通）；但 parser 仍需支持“若存在头部则按 spec 校验”。
- `return 0` 的 Go 映射 **定死为**：在生成的 Go 代码中写 `os.Exit(0)`（并确保 import `os`）。若未来引入“main 返回值语义”，再统一调整。

---

## 目标文件结构（将被创建）

> 由于当前仓库缺少可编辑源码，本计划从 0 建立最小 Go 工程骨架与编译器模块边界。

- Create: `go.mod`
- Create: `cmd/lin/main.go`（CLI：读取 `.lin` 文件，输出 Go，支持 `--run`）
- Create: `internal/diag/diag.go`（诊断：span、错误聚合、打印）
- Create: `internal/token/token.go`（Token 类型、位置）
- Create: `internal/lexer/lexer.go`（Tokenizer：含 operator token）
- Create: `internal/pratt/table.go`（Pratt 表：内置 + 用户声明合并）
- Create: `internal/parser/ast.go`（AST 结构：仅 MVP）
- Create: `internal/parser/parser.go`（package 头部预扫描 + Pratt 表解析表达式）
- Create: `internal/ir/lir/lir.go`（LIR：函数/块/指令/值；SSA/CFG；call 带 `isBracketCall`）
- Create: `internal/ir/tir/tir.go`（TIR：与 LIR 类似但值带类型）
- Create: `internal/sem/sem.go`（名字解析、类型检查、`[]` best-effort 常量折叠）
- Create: `internal/backend/goemit/goemit.go`（TIR → Go 源码：可读优先，必要时 goto）
- Create: `internal/rt/rt.go`（可选：`println` 等内建映射；也可直接用 fmt）

## 测试文件结构（将被创建）

- Create: `internal/lexer/lexer_test.go`
- Create: `internal/parser/parser_test.go`
- Create: `internal/sem/sem_test.go`
- Create: `internal/backend/goemit/goemit_test.go`
- Create: `tests/e2e/e2e_test.go`（编译 `test_main.lin` → 运行 `go run` 并断言输出）

---

### Task 0: 写入最小 PEG + Pratt 规范定义（MVP）

**Files:**
- Create: `syntax/lin.peg.md`
- Create: `syntax/pratt-table.md`
- Test: `internal/parser/parser_test.go`（后续任务会引用这里的约束）

- [ ] **Step 1: 写 `syntax/lin.peg.md`（最小 PEG，面向 MVP 语法）**

要求至少包含（以文档形式描述即可）：
- tokens/lexeme 约定：identifier、operator、string/int
- 语句/表达式最小产生式：`func main(): Int { ... }`、`return <expr>`
- 调用：`foo(...)` 与 `foo[...]`
- 可选头部：`package` / `import` / `operator`（仅描述形状与顺序约束，不要求本阶段 `test_main.lin` 一定包含）

- [ ] **Step 2: 写 `syntax/pratt-table.md`（最小 Pratt 模型）**

要求至少包含：
- 内置运算符表（可以先空或只放 `+ - * /` 之类占位，但要写明“内置不可被覆盖”）
- 用户运算符声明字段：`text, prec, assoc, fixity, visibility`
- 规则：operator 必须在 package 头部声明/导入后才能在表达式中使用，否则前端报错（Pratt 阶段）

- [ ] **Step 3: Commit**

```bash
git add syntax/lin.peg.md syntax/pratt-table.md
git commit -m "docs(syntax): add minimal PEG and Pratt specs for MVP"
```

---

### Task 1: 建立 Go 工程骨架与 CLI 入口

**Files:**
- Create: `go.mod`
- Create: `cmd/lin/main.go`
- Create: `internal/diag/diag.go`
- Create: `internal/diag/span.go`

- [ ] **Step 1: 创建 `internal/diag` 的最小类型**

- 定义 `Span{File, StartOffset, EndOffset, StartLine, StartCol, EndLine, EndCol}`
- 定义 `Diag{Code, Message, Span}`，以及 `type Diags []Diag` 的 `Error()` 友好输出

- [ ] **Step 2: 写一个失败的 e2e 测试骨架（先跳过实现）**

在 `tests/e2e/e2e_test.go` 写一个测试（先 `t.Skip()`）：调用 `cmd/lin` 编译 `test_main.lin` 生成临时 `out.go`，然后 `go run out.go`，断言 stdout 包含 `Hello, World!`。

- [ ] **Step 3: 运行测试确认失败**

Run: `go test ./...`
Expected: FAIL（找不到包/CLI 未实现）

- [ ] **Step 4: 创建 `go.mod` 与最小 `cmd/lin`（先不做编译器）**

实现参数：
- `lin <file.lin>`：把输出 Go 写到 stdout（先）
- `lin --out out.go <file.lin>`：写文件（后续）
- `lin --run <file.lin>`：编译并 `go run`（后续）

先只需要让 `go test` 能编译通过，e2e 可以暂时 `t.Skip()`。

- [ ] **Step 5: 运行测试确认编译通过**

Run: `go test ./...`
Expected: PASS（或 e2e 被 skip）

- [ ] **Step 6: Commit**

```bash
git add go.mod cmd/lin/main.go internal/diag tests/e2e/e2e_test.go
git commit -m "chore: bootstrap Go module and lin CLI skeleton"
```

---

### Task 2: Tokenizer（lexer）MVP

**Files:**
- Create: `internal/token/token.go`
- Create: `internal/lexer/lexer.go`
- Test: `internal/lexer/lexer_test.go`

- [ ] **Step 1: 写失败测试：能 token 化 `func main(): Int { println(\"Hello\") return 0 }`**

断言至少识别出：`func`、identifier、括号/冒号/花括号、字面量（int/string）、operator token（例如 `=` 若后续加入）。

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./internal/lexer -v`
Expected: FAIL

- [ ] **Step 3: 实现最小 lexer**

最小要求：
- 位置（line/col/offset）
- token kind：Identifier、Keyword、IntLit、StringLit、Operator、Punct（(){}[],:;）、EOF、Newline（若需要）
- `OperatorToken(text)`：按字符集做“尽量贪婪”（但正式解析阶段会对未声明运算符报错）

- [ ] **Step 4: 运行测试确认通过**

Run: `go test ./internal/lexer -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/token internal/lexer
git commit -m "feat(frontend): add lexer MVP with operator tokens"
```

---

### Task 3: package 头部预扫描 + Pratt 表（含用户运算符声明）

**Files:**
- Create: `internal/pratt/table.go`
- Create: `internal/parser/ast.go`
- Create: `internal/parser/parser.go`
- Test: `internal/parser/parser_test.go`

- [ ] **Step 1: 写失败测试：头部区段结束条件 + 顺序约束**

测试输入示例（MVP 语法，后续可调整但必须体现约束）：

- `package main`
- `import "std"`
- `public operator "**" (prec=70, assoc=right, fixity=infix)`
- 然后出现 `func`，头部区段结束
- 若在 `func` 之后再出现 `operator`，应报错
- 若在 `package` 之前出现 `operator`，应报错
- 若在任意 `import` 之前出现 `operator`，应报错（必须在所有 import 之后）

- [ ] **Step 2: 写失败测试：未声明运算符在表达式中报错**

例如 `a ** b` 如果 `**` 未在头部声明或 import，parser 应报错。

- [ ] **Step 3: 写失败测试：导入 public 运算符可用 + 冲突报错**

为避免引入完整多文件模块系统，本阶段把 import 的解析与解析期 Pratt 表构建拆开测试：

- 新增纯函数测试：`MergeOperatorTables(builtins, importedPublic, localDecls)`：
  - importedPublic 中包含 `**` 时，表达式解析允许 `**`
  - 两个来源提供同名运算符时（哪怕定义相同），MVP 直接报错

- [ ] **Step 4: 运行测试确认失败**

Run: `go test ./internal/parser -v`
Expected: FAIL

- [ ] **Step 5: 实现 Pratt 表数据结构（不接 parser）**

实现 `internal/pratt/table.go`：
- 表项：`text, prec, assoc(left/right/nonassoc), fixity(prefix/infix/postfix)`
- 内置表常量（hard-coded）

- [ ] **Step 6: 实现导入/本地/内置合并（纯函数）**

实现 `MergeOperatorTables(...)`：
- 内置运算符不可被覆盖（同名报错）
- 同名冲突（来自不同模块/本地重复）报错

- [ ] **Step 7: 实现 package 头部预扫描（只解析头部，先只做收集）**

实现 `ScanHeader(tokens)`：
- 只允许 `package`、`import`、`operator`（允许访问控制符前缀）
- 遇到其它顶层构造立即结束
- 记录 package 名、import 列表、operator 声明列表（**先不做顺序校验**）

- [ ] **Step 8: 为 ScanHeader 增加顺序校验：operator 必须在所有 import 之后**

新增规则：
- 一旦扫描到第一个 `operator`，后续在头部区段内再出现 `import` 必须报错
- 在 `package` 之前出现 `import/operator` 必须报错

- [ ] **Step 9: 为 ScanHeader 增加“头部结束后不允许 operator”校验**

当遇到头部结束（例如 `func`）后，若后续 token 序列中仍出现 `operator`，应报错（报错位置以该 `operator` 的 span 为准）。

- [ ] **Step 10: 明确 parser 注入点：ImportedPublicOperators**

定义 parser 构造函数（或入口函数）必须允许测试注入：
- `NewParser(tokens, ParserOptions{ImportedPublicOperators: pratt.Table})`
以便在不实现跨文件 import 读取的情况下，覆盖 spec 的“导入 public 运算符可用/冲突报错”。

- [ ] **Step 11: 接入 parser：用 scan 结果构建 Pratt 表并解析表达式**

实现点：
- 内置运算符表（硬编码，不允许用户覆盖同名）
- 收集用户运算符声明（带 `public/internal/private`）
- import 的运算符导入：本阶段先用“注入 importedPublic 运算符表”的方式测试（例如 parser 构造时传入），把跨文件解析留到后续模块系统任务
- 构建最终 Pratt 表（builtins + importedPublic + localDecls）

- [ ] **Step 12: 实现表达式 Pratt 解析（最小，先不做未知运算符报错）**

覆盖：
- 字面量、标识符
- 函数调用 `()` 与 bracket-call `[]`（生成 AST 节点区分）
- 中缀运算符（来自 Pratt 表）

- [ ] **Step 13: 增加未知运算符即时诊断（Pratt 解析阶段）**

规则：
- Pratt 解析遇到 `OperatorToken(text)` 且 `text` 不在最终 Pratt 表：立即报错（不得拖到 sem）

- [ ] **Step 14: 运行测试确认通过**

Run: `go test ./internal/parser -v`
Expected: PASS

- [ ] **Step 15: Commit**

```bash
git add internal/pratt internal/parser
git commit -m "feat(frontend): add package header scan and Pratt expression parsing"
```

---

### Task 4: AST → LIR（SSA/CFG）MVP（仅覆盖 test_main.lin）

**Files:**
- Create: `internal/ir/lir/lir.go`
- Modify: `internal/parser/ast.go`（补齐函数/块/return/调用节点）
- Create: `internal/ir/lir/lower.go`
- Test: `internal/ir/lir/lower_test.go`

- [ ] **Step 1: 写失败测试：`test_main.lin` lowering 生成 1 个函数 main**

断言：
- 有 `main` 函数
- 有至少一个 `call` 指令（println）
- 有 `ret` 指令
- `println` 调用节点被标记为普通调用（`()`），或按源码区分（若源码使用 `[]`）

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./internal/ir/lir -v`
Expected: FAIL

- [ ] **Step 3: 实现最小 LIR 结构与 lowering**

约束：
- LIR 无类型
- 值以 SSA 形式编号
- 控制流最小：顺序块 + ret（先不做 if/loop）

- [ ] **Step 4: 运行测试确认通过**

Run: `go test ./internal/ir/lir -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/ir/lir internal/parser/ast.go
git commit -m "feat(ir): lower AST to untyped SSA LIR for MVP"
```

---

### Task 5: 语义分析（LIR → TIR）+ `[]` best-effort 常量折叠（MVP）

**Files:**
- Create: `internal/ir/tir/tir.go`
- Create: `internal/sem/sem.go`
- Test: `internal/sem/sem_test.go`

- [ ] **Step 1: 写失败测试：`[]` 折叠（可折叠）**

测试用例（作为字符串输入，走 lexer+parser+lower+sem）：
- `foo[1+2]`：若 `1+2` 可折叠，应在 TIR 中看到常量 `3`

- [ ] **Step 2: 写失败测试：`[]` 报错（未定义符号）**

- `foo[x]` 且 `x` 未定义：必须报错（不得回退）

- [ ] **Step 3: 写失败测试：`[]` 回退（已声明但不可纯化）**

为避免“未定义符号必须报错”与“不可纯化可回退”冲突，使用一个已声明且标记为不可纯化的内建/外部函数例子（MVP 约定）：

- `extern func now(): Int` 视为不可纯化（或 `builtin impure now(): Int`）
- `foo[now()]`：允许回退为运行期表达式

- [ ] **Step 4: 写失败测试：call 不可折叠但仍必须先做名字解析**

用例：
- `foo[bar()]` 且 `bar` 未声明：必须报“未定义符号 bar”
目的：防止实现里把“解释器不支持 call”误当作“能力不足回退”从而吞掉未定义符号错误。

- [ ] **Step 5: 运行测试确认失败**

Run: `go test ./internal/sem -v`
Expected: FAIL

- [ ] **Step 6: 实现名字解析（先于 comptime）：未定义符号必须报错**

仅支持 MVP：
- `Int`（或 `Int32`）、`String`、`Bool`、`Void`
- 函数签名：`func main(): Int`
- 内建 `println(string) -> Void`（或返回 Int，按你现有样例需要）

- [ ] **Step 7: 实现类型约束/检查（最小）**

至少能判定：
- `println` 期望 `String`
- `1+2` 结果为 `Int`

- [ ] **Step 8: 实现 best-effort comptime evaluator（只覆盖字面量与算术；call 一律“不可折叠”）**

规则：
- 解释器遇到 call：返回“不可折叠”，但不产生错误（错误由名字解析/类型检查阶段产生）

规则按 spec：
- 只有“能力不足/不可纯化/需要运行期信息”才回退
- 未定义符号/类型不匹配/常量除零/字面量溢出必须报错

- [ ] **Step 9: 运行测试确认通过**

Run: `go test ./internal/sem -v`
Expected: PASS

- [ ] **Step 10: Commit**

```bash
git add internal/ir/tir internal/sem
git commit -m "feat(sem): type-check and best-effort comptime folding for bracket-calls"
```

---

### Task 6: Go 代码生成（TIR SSA/CFG → 可读 Go，必要时 goto）

**Files:**
- Create: `internal/backend/goemit/goemit.go`
- Test: `internal/backend/goemit/goemit_test.go`

- [ ] **Step 1: 写失败测试：从最小 TIR 生成 Go 程序并可 `go run`**

可用 goldens：
- 生成的 Go 必须 `gofmt` 后稳定
- `main` 输出 `Hello, World!`

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./internal/backend/goemit -v`
Expected: FAIL

- [ ] **Step 3: 实现 emitter**

策略：
- 先覆盖最常见 CFG：单块顺序 + ret
- 控制流复杂时允许 `goto`（本阶段不会出现复杂 CFG，先把接口留好）
- 内建 `println` → `fmt.Println`

- [ ] **Step 4: 运行测试确认通过**

Run: `go test ./internal/backend/goemit -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/backend/goemit
git commit -m "feat(backend): emit readable Go from typed SSA TIR"
```

---

### Task 7: 端到端闭环（lin → out.go → go run）

**Files:**
- Modify: `cmd/lin/main.go`
- Modify: `tests/e2e/e2e_test.go`

- [ ] **Step 1: 取消 e2e skip，写真实断言**

- [ ] **Step 2: 实现 CLI：读取 `.lin`、生成 `out.go`、可选 `--run`**

- [ ] **Step 3: 运行全测试**

Run: `go test ./...`
Expected: PASS

- [ ] **Step 4: 手动跑一次（可选）**

Run: `go run ./cmd/lin --run test_main.lin`
Expected: stdout 包含 `Hello, World!`

- [ ] **Step 5: Commit**

```bash
git add cmd/lin/main.go tests/e2e/e2e_test.go
git commit -m "feat(cli): end-to-end compile to Go and run test_main"
```

