## 背景与目标

当前 `lin` 已把 `if/CFG` 主线合入 `main`，但存在两个现实问题：

- 需要一份可执行的 roadmap（季度方向 + 短周期执行）
- `syntax` 文档与实现（lexer/parser/sem/goemit）存在同步漂移风险

本设计的目标是同时解决这两件事：

- 建立 **季度 + 双周滚动** 的执行节奏
- 建立 **spec/syntax/实现三方一致性** 的 CI 硬约束，防止未同步变更进入 `main`

---

## 约束与决策（已确认）

- roadmap 采用：**双层（季度方向 + 2 周滚动）**
- 治理强度：**C（CI 硬阻塞）**
- 真值策略：**C（双真值）**
  - 保留 `spec` 与 `syntax` 的文档价值
  - 通过一致性检查保证 `spec/syntax/实现` 同步
- 下季度实现优先级：**A + B**
  - A：语法/前端能力
  - B：语义与类型系统完善

---

## 方案对比与推荐

### 方案 1（推荐）：特性轨 + 合规轨双轨并行

每个可合并特性必须同时包含：

- 设计/规范更新（spec）
- 语法定义更新（syntax）
- 实现更新（lexer/parser/sem/goemit）
- 对应测试（parser/sem/e2e 至少两层，建议三层）

优点：长期一致性最好，不会积累文档债。  
代价：单 PR 变大，初期节奏稍慢。

### 方案 2：实现优先 + 时限补文档

允许先实现，限定 24-48 小时内补齐文档后再转强约束。  
优点：开发体感快。  
缺点：短期漂移不可避免，且补文档常被挤压。

### 方案 3：文档先行强流程

先 spec 审批，再写实现。  
优点：一致性最强。  
缺点：探索期灵活性较低。

---

## 路线设计（季度 + 双周）

### 季度层目标

- 目标 1（A）：语法前端能力可持续迭代，并与 `syntax` 同步
- 目标 2（B）：语义/类型规则稳定化（`Bool/Unit/Never`、`meet(^)`、`Terminating`、unreachable、CFG join）
- 目标 3（治理）：spec/syntax/实现三方一致性 CI 硬阻塞落地并稳定运行

### 双周层执行单元

每个双周固定输出：

- 1-2 个特性包（`spec + syntax + impl + tests`）
- 1 次一致性回归（feature-sync + 全测试）
- 规范债清零（`implemented` 特性不允许缺引用）

### 完成定义（DoD）

每个特性包合并前必须满足：

- `go test ./...` 全绿
- feature-sync 一致性检查全绿
- 至少 1 个负例测试（错误诊断）
- 特性状态与引用更新到 feature matrix

---

## CI 硬阻塞设计（三方一致性）

### 1) 建立机器可读特性矩阵

新增文件：

- `docs/superpowers/feature-matrix.yaml`

每个特性条目建议字段：

- `id`
- `status`：`proposed | implemented | deprecated`
- `spec_refs`
- `syntax_refs`
- `impl_refs`
- `tests_refs`

#### 引用规范（feature-sync 的统一格式）

为避免误报与不可重复实现，`*_refs` 必须使用统一格式：

- 文档锚点：`path#anchor-id`（例如 `docs/.../x.md#if-expression`）
- 代码符号：`path::symbol`（例如 `internal/parser/parser.go::parseIfExpr`）
- 测试条目：`path::TestName`（例如 `internal/sem/sem_test.go::TestSem_CondMustBeBool`）

`ci/feature-sync` 校验规则：

1. **存在性**：`path` 必须存在
2. **可定位性**：`#anchor-id`、`::symbol`、`::TestName` 必须在目标文件可匹配
3. **唯一性**：每条引用在目标文件应唯一匹配（避免歧义）
4. **完整性**：`status=implemented` 时，四类 refs（spec/syntax/impl/tests）均非空

失败输出模板建议：

- `[feature-sync] <id>: missing <ref-kind>`
- `[feature-sync] <id>: unresolved ref <raw-ref>`
- `[feature-sync] <id>: non-unique ref <raw-ref>`

### 2) 三类 required checks

1. `ci/test-all`：运行 `go test ./...`
2. `ci/feature-sync`：执行 `scripts/feature-sync --strict`，检查 `implemented` 特性的四向引用是否完整且可定位
3. `ci/docs-lint`：检查 spec/syntax 结构完整性与基础约束

以上三项全部设置为 GitHub required checks，任一失败则禁止合并。

#### 落地顺序（避免“一步到位”导致主干冻结）

1. 先新增并跑通三个 CI 工作流（不设 required）
2. 连续 3 个 PR 绿灯后，再把三项设为 required checks
3. 若误伤率高，允许临时切回 warning（最长 1 个双周），并记录回滚原因
4. 回滚窗口结束后必须恢复 required

### 3) 阻塞边界（避免误伤）

- `status=proposed`：允许仅文档，不触发强校验
- `status=implemented`：触发强一致性校验
- `status=deprecated`：允许下线实现，但必须保留历史追溯引用

#### 状态流转规则（防治理空档）

- `proposed -> implemented`：必须在同一 PR 同时满足四向引用完整 + 测试覆盖要求
- `implemented -> deprecated`：必须附迁移说明，且保留历史引用
- 禁止跨级状态跳转（如 `proposed -> deprecated`）

---

## 季度 Roadmap（按 6 个双周）

### 双周 1-2：治理落地 + 补债

- 建立 `feature-matrix.yaml` 并登记已实现能力（如 `if-expr`、`newline-continuation`、`cfg-join`）
- 补齐 `syntax/lin.peg.md` 与现实现状差异（关键字、续行规则、`if/else`、布尔字面量等）
- 交付物：
  - `docs/superpowers/feature-matrix.yaml` 初版
  - `scripts/feature-sync`（或等价脚本）
  - 三项 CI 工作流草案（非 required）
- 验收命令：
  - `go test ./...`
  - `scripts/feature-sync --strict`
- 退出标准：
  - `implemented` 条目 0 dangling refs
  - 连续 3 个 PR 绿灯后再切 required

### 双周 3-4：A 主线（表达式面一致性）

- 统一布尔字面量/关键字在 syntax 与 parser 中的定义
- 扩展最小表达式能力（按已有 spec 逐项）
- 同步补充 parser golden 与错误诊断用例
- 交付物：表达式相关 spec/syntax 与 parser 测试更新
- 验收命令：`go test ./internal/parser/... ./internal/sem/...`
- 退出标准：新增/更新特性全部入 matrix 且通过 feature-sync

### 双周 5-6：A+B（控制流下一步）

- 只选一个大构造推进（建议：最小 `for` 或 return/control-flow 规则加固）
- 全链路闭环：spec -> syntax -> parser -> LIR/TIR -> goemit/e2e
- 交付物：单一大构造的闭环实现与 e2e 用例
- 验收命令：`go test ./...`
- 退出标准：该构造状态变更为 `implemented` 且四向引用齐全

### 双周 7-8：B 主线（语义深度）

- 强化名字解析/类型推断在 CFG 场景下的稳定性
- 明确并覆盖 `[]` 的“回退 vs 报错”边界（与 pipeline spec 对齐）
- 交付物：语义规则补充文档 + 负例测试集
- 验收命令：`go test ./internal/sem/...`
- 退出标准：关键语义诊断（至少 3 类）均有稳定测试

### 双周 9-10：A 主线（头部与运算符机制）

- 强化 package/import/operator header scan 与 Pratt 表一致性
- 覆盖冲突与可见性规则的语法/语义测试
- 交付物：header scan 规则文档化 + parser/sem 覆盖
- 验收命令：`go test ./internal/parser/... ./internal/sem/...`
- 退出标准：冲突类错误均有正反两类样例

### 双周 11-12：整合与季度出口

- 全量一致性回归（matrix 中全部 `implemented`）
- 更新 README/贡献流程（如何安全修改语法特性）
- 形成下季度候选主题清单
- 交付物：季度回归报告 + README 流程章节
- 验收命令：
  - `go test ./...`
  - `scripts/feature-sync --strict`
- 退出标准：`implemented` 特性一致性检查 100% 通过

---

## 风险与缓解

- 范围蔓延：每个双周最多一个“大语法构造”
- 规则过严影响效率：通过 `proposed` 状态做设计缓冲
- 文档维护成本：依赖 feature matrix 与自动检查，避免纯人工记忆

---

## 立即执行建议（Next Actions）

1. 新增 `docs/superpowers/feature-matrix.yaml` 初版（仅录入已实现特性）
2. 编写 `ci/feature-sync` 脚本（先检查字段完整与引用可达）
3. 对 `syntax/lin.peg.md` 做一次与当前 `main` 的差异收敛
4. 将三项检查接入 CI（先非 required）；待连续 3 个 PR 绿灯后再设为 required checks

完成以上 4 步后，再进入第一轮双周执行。
