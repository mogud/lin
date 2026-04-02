# Roadmap And Syntax-Sync Rollout Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 在 `main` 上落地 roadmap 的第一执行周期，建立 spec/syntax/实现三方一致性硬约束，并完成当前语法文档与实现的同步补债。

**Architecture:** 以 `docs/superpowers/feature-matrix.yaml` 作为机器可读的特性索引，`scripts/feature-sync` 作为一致性校验入口，配套三条 CI 工作流。先以非 required 运行稳定，再按规则切换 required checks。计划采用小步 TDD：每个能力先写失败测试，再最小实现，再全量回归。

**Tech Stack:** Go（测试与编译）、YAML（特性矩阵）、Bash/Python 脚本（feature-sync）、GitHub Actions（CI）

---

## Scope Split Check

本 spec 同时包含两块可独立推进的内容：

1. 治理与基础设施（feature matrix + sync checker + CI）
2. 语法补债（`syntax/lin.peg.md` 对齐当前实现）

为保证可并行与可回滚，本计划拆成 2 个可独立交付子流：

- 子流 A：治理落地（Task 1-4）
- 子流 B：语法同步补债（Task 5）

二者在 Task 6 汇合验收。

---

## File Structure Map

### 新增文件

- `docs/superpowers/feature-matrix.yaml`
  - 机器可读特性列表；记录状态、四向引用、责任边界
- `scripts/feature-sync`
  - 一致性检查入口（`--strict`），供本地与 CI 复用
- `.github/workflows/ci-test-all.yml`
  - 统一执行 `go test ./...`
- `.github/workflows/ci-feature-sync.yml`
  - 执行 `scripts/feature-sync --strict`
- `.github/workflows/ci-docs-lint.yml`
  - 文档基础约束检查（spec/syntax 文件存在与格式）
- `scripts/docs-lint`
  - docs-lint 可执行脚本（让 CI 与本地一致）

### 修改文件

- `syntax/lin.peg.md`
  - 对齐当前 `main` 实现：关键字、`if/else`、续行规则 B、布尔字面量说明
- `README.md`
  - 增加“语法变更流程”最小贡献说明（matrix + scripts + CI）

### 参考文件（只读）

- `docs/superpowers/specs/2026-04-02-lin-roadmap-and-syntax-sync-design.md`
- `internal/lexer/lexer.go`
- `internal/parser/parser.go`
- `internal/sem/sem.go`

---

### Task 1: 建立 feature matrix 初版

**Files:**
- Create: `docs/superpowers/feature-matrix.yaml`
- Test: `scripts/feature-sync`（后续 Task 2 创建后用于验证）

- [ ] **Step 1: 写 matrix 初版（先不追求全量）**

```yaml
version: 1
features:
  - id: if-expression
    status: implemented
    spec_refs:
      - docs/superpowers/specs/2026-04-02-lin-if-cfg-design.md#if-作为表达式已确认
    syntax_refs:
      - syntax/lin.peg.md#if
    impl_refs:
      - internal/parser/parser.go::parseIfExpr
      - internal/ir/lir/lower.go::lowerIfExpr
      - internal/sem/sem.go::TerminatingIfExpr
    tests_refs:
      - internal/parser/parser_test.go::TestIfElse_ParsesAsExpressionIncludingInCall
      - internal/sem/sem_test.go::TestSem_CondMustBeBool
      - tests/e2e/e2e_test.go::TestE2E_IfElse_PrintlnBranch
```

- [ ] **Step 2: 人工检查核心引用可定位（仅存在性预检查）**

Run: `rg "^func \\(.*\\) parseIfExpr\\(|^func \\(.*\\) lowerIfExpr\\(|^func TerminatingIfExpr\\(|^func TestE2E_IfElse_PrintlnBranch\\(" internal tests`
Expected: 所有核心引用至少命中 1 行（全量唯一性由 Task 2 的 `feature-sync --strict` 统一校验）

- [ ] **Step 3: 提交**

```bash
git add docs/superpowers/feature-matrix.yaml
git commit -m "docs(governance): add initial feature matrix for implemented capabilities"
```

---

### Task 2: 实现 `scripts/feature-sync`（严格模式）

**Files:**
- Create: `scripts/feature-sync`
- Test: `scripts/feature-sync`（自测试）

- [ ] **Step 1: 写失败用例（最小可复现）**

在临时目录构造一个最小 matrix，故意放一条坏引用，并保存为 `tmp/feature-matrix-bad.yaml`：

```yaml
version: 1
features:
  - id: broken
    status: implemented
    spec_refs: [docs/nope.md#x]
    syntax_refs: [syntax/lin.peg.md#x]
    impl_refs: [internal/parser/parser.go::missingSymbol]
    tests_refs: [internal/parser/parser_test.go::MissingTest]
```

- [ ] **Step 2: 运行脚本（当前应失败）**

Run: `bash scripts/feature-sync --strict --matrix tmp/feature-matrix-bad.yaml`
Expected: FAIL，包含 `[feature-sync] ... unresolved ref ...`

- [ ] **Step 3: 写参数解析骨架（支持 `--matrix`）**

```bash
#!/usr/bin/env bash
set -euo pipefail
MATRIX="docs/superpowers/feature-matrix.yaml"
STRICT=0
# 支持: --strict, --matrix <path>
```

- [ ] **Step 4: 写最小严格校验（存在性/可定位性/唯一性/完整性）**

```bash
# 对 status=implemented 执行四类 refs 非空检查
# 支持 path#anchor 与 path::symbol 两种解析
# 输出统一错误格式并返回非 0
```

- [ ] **Step 5: 用真实 matrix 验证通过**

Run: `bash scripts/feature-sync --strict --matrix docs/superpowers/feature-matrix.yaml`
Expected: PASS，退出码 0

- [ ] **Step 6: 提交**

```bash
git add scripts/feature-sync
git commit -m "feat(ci): add strict feature-sync checker for matrix refs"
```

---

### Task 3: 增加 docs-lint 入口并接入本地可运行

**Files:**
- Create: `scripts/docs-lint`
- Modify: `README.md`
- Test: `scripts/docs-lint`

- [ ] **Step 1: 写失败用例（缺文件/空文件场景）**

用临时路径模拟缺失 `syntax/lin.peg.md` 或 spec 文件为空。

- [ ] **Step 2: 运行验证失败**

Run: `bash scripts/docs-lint`
Expected: FAIL，错误描述缺失或空文档

- [ ] **Step 3: 写最小实现**

```bash
#!/usr/bin/env bash
set -euo pipefail
# 检查关键文档存在且非空
# 检查 docs/superpowers/specs 至少有 1 个 design 文档
```

- [ ] **Step 4: 运行验证通过**

Run: `bash scripts/docs-lint`
Expected: PASS

- [ ] **Step 5: README 增加治理流程最小说明**

新增内容要点：
- 语法/语义特性变更必须同步更新 matrix
- 本地先跑 `go test ./...`、`scripts/feature-sync --strict`、`scripts/docs-lint`

- [ ] **Step 6: 提交**

```bash
git add scripts/docs-lint README.md
git commit -m "docs: add local docs-lint and sync-check workflow guidance"
```

---

### Task 4: 接入三条 CI 工作流（先非 required）

**Files:**
- Create: `.github/workflows/ci-test-all.yml`
- Create: `.github/workflows/ci-feature-sync.yml`
- Create: `.github/workflows/ci-docs-lint.yml`

- [ ] **Step 1: 写工作流文件（push + pull_request）**

`ci-test-all.yml` 核心步骤：

```yaml
- uses: actions/setup-go@v5
- run: go test ./...
```

`ci-feature-sync.yml` 核心步骤：

```yaml
- run: bash scripts/feature-sync --strict
```

`ci-docs-lint.yml` 核心步骤：

```yaml
- run: bash scripts/docs-lint
```

- [ ] **Step 2: 本地快速语法检查（可选）**

Run: `go test ./...`
Expected: PASS（确保工作流将跑通）

- [ ] **Step 3: 提交**

```bash
git add .github/workflows/ci-test-all.yml .github/workflows/ci-feature-sync.yml .github/workflows/ci-docs-lint.yml
git commit -m "ci: add test-all, feature-sync, and docs-lint workflows"
```

- [ ] **Step 4: 记录 required 切换门槛（不在本任务启用）**

在 PR 描述或 issue 中记录：
- 连续 3 个 PR 绿灯后切 required
- 若误伤，允许 1 个双周 warning 窗口并记录原因

---

### Task 5: 同步 `syntax/lin.peg.md` 到当前实现

**Files:**
- Modify: `syntax/lin.peg.md`
- Test: `internal/lexer/lexer_test.go`
- Test: `internal/parser/parser_test.go`

- [ ] **Step 1: 写失败测试（必须先红灯）**

新增或补强测试方向：
- `if/else` braces 必须存在
- newline continuation 规则 B（关键字和运算符）
- `true/false` 的解析行为（与当前 parser 升格策略一致）

Run: `go test ./internal/lexer/... ./internal/parser/... -v`
Expected: FAIL（新增测试至少 1 个失败）

- [ ] **Step 2: 更新 `syntax/lin.peg.md` 的关键字与布尔字面量说明**

至少同步：
- 关键字集合与现状一致
- `if` 语法外形和 `else if` 限制
- 续行规则 B 说明
- 布尔字面量处理备注（词法/语义职责边界）

- [ ] **Step 3: 更新 `if/else` 与续行规则 B 说明**

- [ ] **Step 4: 运行前端测试验证通过**

Run: `go test ./internal/lexer/... ./internal/parser/... -v`
Expected: PASS

- [ ] **Step 5: 更新 matrix 引用（若新增 feature 条目）**

Run: `bash scripts/feature-sync --strict --matrix docs/superpowers/feature-matrix.yaml`
Expected: PASS

- [ ] **Step 6: 提交**

```bash
git add syntax/lin.peg.md internal/lexer/lexer_test.go internal/parser/parser_test.go docs/superpowers/feature-matrix.yaml
git commit -m "docs(syntax): align PEG notes with current lexer/parser behavior"
```

---

### Task 6: 汇合验收与 rollout 决策记录

**Files:**
- Modify: `docs/superpowers/feature-matrix.yaml`
- Modify: `docs/superpowers/plans/2026-04-02-roadmap-syntax-sync-rollout.md`

- [ ] **Step 1: 全量回归**

Run: `go test ./...`
Expected: PASS

- [ ] **Step 2: 治理检查回归**

Run: `bash scripts/feature-sync --strict --matrix docs/superpowers/feature-matrix.yaml && bash scripts/docs-lint`
Expected: PASS

- [ ] **Step 3: 记录 rollout 状态（本计划内）**

在本文末追加执行记录模板：
- 第 1/2/3 次 PR 绿灯记录
- 切 required 的时间点
- 若发生 warning 窗口，记录原因与恢复时间

- [ ] **Step 4: 最终提交**

```bash
git add docs/superpowers/feature-matrix.yaml docs/superpowers/plans/2026-04-02-roadmap-syntax-sync-rollout.md
git commit -m "chore(governance): finalize rollout checkpoints for sync gates"
```

---

## Verification Checklist (Before Completion)

- [ ] `go test ./...` 全绿
- [ ] `bash scripts/feature-sync --strict --matrix docs/superpowers/feature-matrix.yaml` 全绿
- [ ] `bash scripts/docs-lint` 全绿
- [ ] 新增 CI 三工作流已在 PR 触发并通过
- [ ] feature matrix 中 `implemented` 条目无 dangling refs

---

## Execution Notes

- 推荐执行方式：`@superpowers:subagent-driven-development`
- 备选执行方式：`@superpowers:executing-plans`
- 每完成一个 Task 即提交，避免跨任务大提交导致回滚困难
- 全程坚持 YAGNI：先覆盖 spec 已确认范围，不预埋未决特性

---

## Rollout 执行记录（sync gates）

> 在切 GitHub required checks 前后填写；与 Task 4「连续 3 个 PR 绿灯后切 required」及 warning 窗口约定一致。

### PR 绿灯（连续 3 次）

| 次序 | PR / 链接 | CI 结果（日期） | 备注 |
|------|-----------|-----------------|------|
| 第 1 次 | [#1](https://github.com/mogud/lin/pull/1) | 绿灯 / 2026-04-02 | 已合并 |
| 第 2 次 | [#2](https://github.com/mogud/lin/pull/2) | 绿灯 / 2026-04-02 | 已合并 |
| 第 3 次 | 待创建（ci-observe-3） | 待观察 / 2026-04-02 | 第三次观察 PR |

### 切 required 时间点

- **计划或实际切换日期（UTC 或本地时区注明）：**
- **设为 required 的 check 名称（test-all / feature-sync / docs-lint）：**
- **操作人 / 引用（issue 或团队记录）：**

### Warning 窗口（若启用）

若误伤或紧急旁路需要临时放宽，允许 **1 个双周 warning 窗口**，须记录原因与恢复。

| 字段 | 内容 |
|------|------|
| 起止日期 | |
| 原因（链接到 issue/ incident 更佳） | |
| 受影响范围（分支 / 仓库设置） | |
| 恢复 required 的日期 | |
| 复盘备注 | |
