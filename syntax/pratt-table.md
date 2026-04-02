## Pratt 表模型（MVP 最小规范）

本文件定义 Lin 的 Pratt 解析所需的运算符模型、内置运算符表（MVP 占位即可），以及用户运算符声明在语义上的约束。

## 1. 基本概念

- **Operator token**：lexer 产出的 `Operator(text)`（`text` 为符号串，如 `+`、`**`）。
- **Pratt parsing**：通过 `nud`/`led` 与 binding power（BP）驱动表达式优先级/结合性解析。
- **可用运算符集合（Available Operators）**：在解析任何函数体/表达式之前，由“内置表 + 头部 operator 声明 + import 导入的导出运算符”合并得到；头部结束后不得再变化。

lexer/解析职责（强调：lexer 不做“表”校验）：

- lexer 可以对“潜在运算符字符序列”做尽量贪婪/最长匹配的 token 化，统一产出 `Operator(text)`
- lexer 不需要知道当前文件头部声明了哪些运算符，也不做“是否允许/是否在表中”的判断
- “是否允许/是否在表中”由 header scan 构建可用集合，并在 Pratt 阶段通过 `resolveOperator(text)` 校验

## 2. 运算符声明模型（用户运算符）

用户运算符声明在 MVP 中定义为一条记录（可映射为 AST/IR 数据结构）：

| 字段 | 类型 | 含义 |
|---|---|---|
| `text` | string | 运算符的精确文本（例如 `"**"`、`"%%"`） |
| `prec` | int | 优先级（数值越大绑定越紧；建议范围 0..255，MVP 不强制） |
| `assoc` | enum | 结合性：`left` / `right` / `none` |
| `fixity` | enum | 位置：`infix` / `prefix` / `postfix`（MVP 可先只实现 `infix`） |
| `visibility` | enum | 可见性：`public` / `internal` / `private`（影响 export/import 可用性） |

> `text` 是 key：同一作用域内不得重复声明相同 `text`。

### 2.1 声明形状（与 PEG 对齐）

`syntax/lin.peg.md` 中 `OperatorDecl` 的 `OperatorSig` 在 MVP 可取以下形式之一（实现可从最简单开始）：

- **最小形式**（建议先实现）：
  - `<visibility> operator infixl <prec> "<text>"`
- 允许的关键字映射：
  - `infixl` → `fixity=infix, assoc=left`
  - `infixr` → `fixity=infix, assoc=right`
  - `infix`  → `fixity=infix, assoc=none`

示例：

```
public operator infixl 60 "**";
```

解析为：

- `text="**"`
- `prec=60`
- `assoc=left`
- `fixity=infix`
- `visibility=public`

### 2.2 可见性对导出/导入的影响（MVP 文档级约束）

- `public`：可被其他模块通过 `import` 获取并加入“可用运算符集合”
- `internal`：仅允许同 package（或同工作区/同构建单元，具体以实现为准）导入；跨 package 导入应报错
- `private`：不导出；其他模块导入应报错（或视为不存在）

冲突处理（MVP）：

- 若 `import` 带来的运算符 `text` 与当前文件头部已声明的用户运算符 `text` 冲突：**报错（重复定义/冲突）**
- 若 `import` 带来的运算符 `text` 与任何内置运算符冲突：**报错**（内置不可覆盖）

## 3. 内置运算符表（MVP 占位）

MVP 内置运算符（不可覆盖）：

| text | prec | assoc | fixity | 备注 |
|---|---:|---|---|---|
| `*` | 70 | left | infix | 乘法 |
| `/` | 70 | left | infix | 除法 |
| `+` | 60 | left | infix | 加法 |
| `-` | 60 | left | infix | 减法 |

> 数值仅为占位；关键是相对顺序：`*`/`/` > `+`/`-`。

### 3.1 “内置不可覆盖”规则（必须）

- 若头部 `operator` 声明的 `text` 与任何内置运算符 `text` 相同：**在头部解析阶段直接报错**（不要进入 Pratt 阶段再处理）。
- import 导入的运算符同理：若导入集合中含有内置同名运算符，必须视为无效导入或直接报错（MVP 可选择“忽略并告警”或“报错”，但不得改变内置含义）。

## 4. “未声明/未导入则报错”的阶段与触发点（必须）

### 4.1 触发点：Pratt 解析阶段

当 Pratt 解析在 token 流中遇到 `Operator(text)`：

- 若 `text` 在**内置表**中：按内置表取 `prec/assoc/fixity`。
- 否则若 `text` 在**用户可用集合**（本文件头部声明 + import 可见导入）中：按用户记录取 `prec/assoc/fixity`。
- 否则：**报错**，错误类型建议为：
  - `UnknownOperator(text)` / `OperatorNotDeclared(text)`
  - 错误信息包含：`text`、位置（token span）、以及“需要在 header 的 operator 声明或通过 import 获取”提示。

### 4.2 为什么放在 Pratt 阶段

- 运算符 token 可能由 lexer“最长匹配”产出；在 Pratt 阶段才能正确将其作为操作符处理并决定解析走向。
- 允许在语句/表达式层进行一致的错误报告（未知运算符不是语法错误，而是“不可用操作符”的解析/语义错误边界）。

## 5. Pratt 表的最小算法接口（实现约定，不写代码）

实现（不在本任务范围内）应具备以下最小接口概念：

- `lookupBuiltin(text) -> OperatorSpec?`
- `lookupUser(text) -> OperatorSpec?`（已按 header/import 构建）
- `resolveOperator(text) -> OperatorSpec | error`（实现 4.1 规则）

其中 `OperatorSpec` 至少包含：

- `text`
- `prec`
- `assoc`
- `fixity`

## 6. 与调用/ bracket-call 的关系（MVP 关键点）

调用 `()` 与 bracket-call `[]` 在表达式里表现为**后缀操作**（postfix）。在 Pratt 里它们通常是：

- 作为 `led`（left denotation）的特殊分支，不走 `Operator(text)` token
- 绑定强度应高于所有中缀运算符（例如等价于 `prec=1000` 的 postfix）

因此：

- `f(x)[a, b] + 1` 应解析为 `(((f(x))[a, b]) + 1)`
- 这不依赖用户运算符声明，且不受“未知运算符”规则影响

并且（与 spec 对齐）：

- `[]` 不是索引语法；它是 bracket-call（调用形态），允许 0+ 个实参：`foo[]`、`foo[a]`、`foo[a, b]`
- 语义层面：对每个实参做 best-effort 的 comptime 折叠（不在本文档展开）

