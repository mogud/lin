## 背景与目标

本 spec 是对 `lin` 近期编译闭环（编译到 Go）的增量设计，聚焦把**控制流**引入语言核心：`if` 表达式、无分号（可选分号）、换行分隔与续行规则，以及在 IR（LIR/TIR）中用 **block 参数**承载 `if` 表达式的合流值，为未来优化阶段可选转换到 phi 预留空间。

与总体管线一致：Tokenizer → Parser(AST/Pratt) → LIR(无类型 SSA/CFG) → 语义/类型到 TIR(有类型) → Go 后端。

---

## 非目标（本阶段不做）

- 完整语句集合与完整控制流（先从 `if` 开始）
- `for` 的完整语义（仅锁定语法风格：无括号且必须 `{}`）
- 多文件模块系统的完整落地（仍可使用注入式 imported operator table）
- 复杂错误恢复（以“确定性规则 + 可测试”为主）

---

## 语法与分隔规则（已确认）

### 1) 无分号（可选分号）

- 默认不需要分号。
- `;` 仅作为**表达式分割符**使用（显式分割/一行多表达式时用）。

### 2) Go 风格块

- `if` 后**不使用括号**：`if cond { ... }`
- `if` / `else` 必须带 `{}`：`else { ... }`
- `for` 未来同风格：无括号、必须 `{}`（本 spec 不定义 for 语义，仅约束外形）

---

## 换行分隔与续行（选择 B）

你选择的策略是：**默认换行分隔表达式**，但在某些“可续行 token”后，换行会被视作空白，下一行自动续接。

### 有效 token 与“行尾 token”

- “行尾 token”指：忽略空白与注释后，该行最后一个 token。
- 注释（`//` / `/*...*/`）不改变“行尾 token”的判定：例如 `a + // comment` 的行尾 token 仍然是 `+`。

### 续行 token 集合（B：在 A 的基础上加入关键字）

当行尾 token 属于以下任一集合时，下一行自动续接：

1) **运算符与分隔符**（偏保守、实现稳定）
- 任意 `Operator(text)`（含内置与用户运算符）
- `,` `.` `:`（逗号、点、冒号）
- 打开括号：`(` `[` `{`

2) **关键字续行**（提升书写体验）
- 控制流/表达式头部：`if` `else` `for` `return`
- 声明头部：`func` `operator` `import` `package`

> 解释：这些 token 在行尾出现时，用户几乎总是希望下一行继续补充（例如 `return` 后换行继续表达式，或 `if` 换行继续条件）。

### 失败模型（必要约束）

- 续行规则只影响“是否把换行当作分隔符”，不改变表达式优先级与 Pratt 解析规则。
- 若续行导致语法不合法，应给出清晰诊断（优先在 parser 阶段报错，带 span）。

---

## `if` 作为表达式（已确认）

### 语法外形（MVP）

- `if cond { <block> } else { <block> }`
- `if cond { <block> }`（无 else）

其中 `<block>` 的**最后一个表达式**作为该 block 的结果值（Rust/Zig 风格）。

#### 空/无结果表达式的 block

- 若 block 为空（`{}`），或 block 中没有可作为“最后表达式”的表达式（例如只有分隔符/注释），则该 block 的结果值为 `Unit`。
- 该规则同样适用于 `if` 分支 block 的结果值参与 `^` 合并。

### 无 else 的类型规则

- `if cond { ... }` 无 `else` 时，视为 `else` 分支的结果类型为 `Unit`（等价隐式 `else { Unit }`）

### 条件表达式 `cond` 的类型规则（MVP）

- `cond` 必须为 `Bool` 类型。
- MVP 不支持“truthy/falsy”隐式转换；非 `Bool` 条件一律报错并定位到 `cond` span。

### `else if`（MVP）

- 为保持“`else` 必须跟 `{}`”的 Go 风格约束，本阶段 **不支持** `else if ...` 语法糖。
- 需要链式分支时，使用显式嵌套：`else { if ... { ... } else { ... } }`。

### 类型与控制流终止（Never）

本阶段把以下构造视为**表达式**，其类型为 `Never`（当该表达式在运行时被求值时，控制流在该点终止/跳转，不会从该点“正常继续”）：

- `return <expr>`
- `break` / `continue`（后续引入 loop 后生效；类型规则先锁定）

### 类型合并规则（值类型 meet：`^`，含 Never 与 Unit）

设：
- then 分支 block 的结果类型为 \(T_{then}\)
- else 分支 block 的结果类型为 \(T_{else}\)（无 else 时 \(T_{else} = Unit\)）

`if` 表达式结果类型定义为：

\[
T_{if} = T_{then} \; ^ \; T_{else}
\]

其中 `^` 表示类型的“交集/meet”（你给出的规则优先于其它推导）。

#### `^` 的 MVP 规则（已确认）

- `^` 是**交换且结合**的（commutative & associative）。
- 对任意 \(T\)：`T ^ Never = T` 且 `Never ^ T = T`（`Never` 作为值类型的“底类型/空值域”，不约束结果值类型）
- 对任意 \(T\)（且 \(T \neq Never\)）：`T ^ Unit = Unit`（对称成立）
- `T ^ T = T`
- 其它组合：MVP 先报错（后续再扩展更丰富的 meet/提升规则）

#### 例子（作为规范测试用例）

- `if c { 1 } else { 2 } : Int`
- `if c { return 1 } else { 2 } : Int`（`Int ^ Never = Int`）
- `if c { return 1 }`：else 缺省 `Unit`，因此 `Unit ^ Never = Unit`
- `if c { return 1 } else { return 2 } : Never`（`Never ^ Never = Never`）

### 控制流效果：是否“必终止”（must-terminate）

为避免把“某个分支终止”错误提升为“整个 if 表达式必终止”，本 spec 将**值类型**与**控制流效果**分离：

- 以上 `^` 只决定 **`if` 表达式的值类型**
- 另定义布尔属性 `Terminating`（必终止）：表示“执行到该表达式后一定不会继续执行其后续代码”（例如 `return`）

MVP 规则：

- 默认基例：除非某表达式被规则显式标注为 `Terminating = true`（例如 `return/break/continue`），否则其 `Terminating = false`。
- `Terminating(return <expr>) = true`
- `Terminating(break/continue) = true`
- `Terminating(block)`（MVP）：block 按顺序求值。**任何 Terminating 表达式之后不允许再出现可达表达式**；若出现则报“不可达代码”(unreachable code) 错误。
  - 因此在 “无不可达代码” 的前提下：`Terminating(block) = Terminating(lastExpr(block))`。
- `Terminating(if cond { A } else { B }) = Terminating(A) && Terminating(B)`
- `Terminating(if cond { A }) = Terminating(A) && false`（隐式 else 分支不终止）

例子：
- `if c { return 1 } else { 2 }`：值类型为 `Int`，但 `Terminating = false`
- `if c { return 1 } else { return 2 }`：值类型为 `Never`，且 `Terminating = true`

---

## IR 设计：LIR 用 block 参数，TIR 可选转 phi（已确认为 C）

### LIR（无类型 SSA/CFG）的 `if` lowering

以：

```lin
x = if c { a } else { b }
```

为例，生成基本块：`entry`、`then`、`else`、`join`，其中 `join` 有块参数 `v`（即 `if` 表达式值）：

- `entry`：
  - 计算 `c` 得到 `vc`
  - `condbr vc then else`
- `then`：
  - 计算 `a` 得到 `va`
  - `br join(va)`
- `else`：
  - 计算 `b` 得到 `vb`
  - `br join(vb)`
- `join(v)`：
  - `v` 作为 `if` 表达式的结果值继续使用

### 无 else（返回 Unit）的 lowering

```lin
y = if c { sideEffect(); 123 }
```

- `then` 分支仍会执行并计算其最后表达式（`123`），但其值会被丢弃，因为整个 `if` 表达式结果为 `Unit`。
- lowering 形状上可以：
  - 让 `join` 无参数：`then/else -> br join()`，`join` 产出 `Unit` 常量/空值
  - 或者让 `join` 参数固定为一个 `Unit` 值（两边都传同一个）

MVP 建议：`join` 无参数，结果在 TIR 层用 `TypeVoid/Unit` 表示。

### TIR 与 phi

- TIR 可继续保持“block 参数”形态，便于后端结构化/重建。
- 需要 phi 的优化（经典 SSA）时，再在 TIR→优化 IR 的 pass 中把 block 参数转换成 phi。

---

## 错误处理与测试建议（MVP）

### Parser/语法层
- 续行规则要有 golden tests：关键字续行、运算符续行、注释在行尾的续行。
- `if` 必须 `{}`：缺失 braces 必须在 parser 阶段报错并定位到 `if/else` token。

### 语义层
- 无 else 的 `if` 结果类型为 Unit：在类型检查中可验证 `x = if ...` 时若 `x` 不是 Unit 则报错（除非你允许丢弃/隐式转换）。
- Never 规则：按 meet(`^`) 规则计算（`T ^ Never = T`），并单独计算 `Terminating`（两分支都必终止才必终止）。

