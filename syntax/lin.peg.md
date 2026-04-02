## lin 语法（MVP 最小 PEG 草案）

本文件定义 Lin 语言在 MVP 阶段的**最小**语法/词法约定（偏 PEG 表达方式）。它不是最终实现代码，仅作为 parser/lexer 的约定与测试样例来源。

<!-- lin-peg-sync: keywords=if,else,for,func,return,package,import,operator,public,private,internal -->

## 范围与目标

- **目标**：覆盖最小可运行结构：
  - `package` / `import` / `operator` 头部（可选，但**顺序严格**）
  - 最小函数定义 `func main(): Int { println("Hello, World!"); return 0 }`
  - 调用 `()` 与 bracket-call `[]`（`foo[a, b]`；**不是索引**）
  - 表达式采用 Pratt（见 `syntax/pratt-table.md`），本 PEG 只负责结构与 token 形状
- **非目标**：类型系统细节、完整语句集合、完整字面量/转义规范、错误恢复策略。

## Tokens / Lexemes 约定（MVP）

> 说明：PEG 里可用“终结符”表达这些 token，但实现上建议 lexer 先产出 token 流，parser 再按下述约定消费。

### 空白与注释

- **Whitespace**：`[ \\t\\r\\n]+`（除字符串内部）
- **Line comment**：`//` 到行尾
- **Block comment**：`/* ... */`（MVP 支持）

### 标识符（identifier）

- **Identifier**：
  - 形状：`[A-Za-z_][A-Za-z0-9_]*`
  - **关键字保留**（与 lexer `isKeyword` 一致）：`if` `else` `for` `func` `return` `package` `import` `operator` `public` `internal` `private`
  - **类型名**在 MVP 中同样用 Identifier（例如 `Int`），语义层再区分。
- **布尔字面量 `true` / `false`**：词法上**不是**关键字，按普通标识符输出（`Identifier` token）；**parser 将** `true` 与 `false` 解析为布尔字面量（AST：`BoolLitExpr`）。类型检查（布尔上下文）由语义层负责（见 `sem`）。

### 续行规则 B

换行默认插入语句分隔（`StmtSep`）；若上一枚**有效** token 满足续行条件，则**不**插入 `StmtSep`，换行视为空白（与 lexer 中 **Spec B** 一致）：

- **`Keyword` 续行**：`if` `else` `for` `return` `func` `operator` `import` `package`
- **`Operator` token**：任意运算符 token 后换行可续行
- **`Punct` 续行**：`,` `.` `:` 与开括号 `(` `[` `{`

### if 表达式

- 形状：`if` *CondExpr* `{` *ThenBlock* `}`（可选 `else` `{` *ElseBlock* `}`）
- **then / else 分支必须是块**：`{ ... }`。否则报错 `IfRequiresBraces` / `ElseRequiresBraces`。
- **`else if` 不支持**：`else` 后若紧跟 `if`，报错 `ElseIfNotSupported`；应写嵌套 `if` 在 `else { ... }` 内。

### 字面量（string / int）

- **IntLiteral**：`0` 或 `[1-9][0-9]*`
- **StringLiteral**（双引号）：
  - 形状：`"` 之后是若干字符（MVP：不支持复杂转义也可，但至少支持 `\"` 与 `\\`）
  - 文档约定：实现可先支持最小转义集合，其余报错。

### 运算符 token（operator）

MVP 里将运算符分成两类：

- **内置运算符 token**：`+ - * /`（作为单独 token，lexer 可直接识别）
- **用户运算符 token**：来自 `operator` 声明（见下文头部），其文本字段 `text` 可能是 1+ 个非字母数字的符号串（例如 `**`、`%%`）。

lexer/解析职责（与实现解耦，避免职责矛盾）：

- lexer 只做**形状**上的 token 化：将“潜在运算符字符序列”尽量用**贪婪/最长匹配**切分并产出 `Operator(text)` token（内置亦可统一为 `Operator(text)`）
- lexer **不需要**也**不应该**依赖“已声明/已导入运算符集合”
- `Operator(text)` 是否允许、是否在表中：由 **header scan** 构建可用集合，并在 **Pratt 解析阶段**做校验（见下文与 `syntax/pratt-table.md`）

#### “先声明/导入后使用”的校验约定（关键）

- parser 在进入表达式解析（Pratt）前，必须已经建立**可用运算符集合**：
  - **内置运算符**始终可用
  - **用户运算符**仅在：
    - 当前文件头部存在 `operator` 声明，或
    - 通过 `import` 导入的模块导出了该运算符（可见性允许）
  - 头部结束后不允许出现新的 `operator` 声明，因此“可用集合”在进入 body 后应保持不变
- **规则**：在 Pratt 阶段遇到 `Operator(text)` token 时：
  - 若 `text` 不在“可用集合”中：**报错（未声明/未导入运算符）**
  - 若 `text` 属于内置运算符：其 binding power/结合性由内置表决定，且**不可被覆盖**（即使用户声明同名也应在头部解析时直接报错）

## 头部（可选）与严格顺序约束

文件结构（MVP）：

- 文件可以没有头部（直接从 `func` 开始）。
- **一旦出现头部，则必须以 `package` 开始**（至多 1 次，且在最前）。
- `import`（可选，0+ 次，紧随 package 之后）
- `operator`（可选，0+ 次，必须在 package 与所有 import 之后）
- 头部结束后进入“顶层声明区”（MVP：仅 `func`），此后**禁止**再出现 `operator`

可见性前缀（与 spec 对齐）：

- MVP **语法上允许** `public` / `internal` / `private` 作为 `package` / `import` / `operator` 的前缀
- MVP **语义上**可先只让可见性对 `operator` 生效；`package/import` 的可见性前缀可先“解析但忽略/预留”

示例（允许）：

- 仅函数：
  - `func main(): Int { ... }`
- package + imports + operators + funcs：
  - `package hello`
  - `import "std/io"`
  - `public operator infixl 60 "**"`
  - `func main(): Int { ... }`

示例（禁止）：

- `operator ...` 出现在任何 `func` 之后
- `operator ...` 出现在 `import` 之前
- 重复 `package`

## PEG（结构产生式）

> 说明：表达式细节交给 Pratt；因此这里把 `Expr` 当作一个非终结符占位，实际实现用 Pratt 解析 token 流得到 AST。

### 顶层

```
File        <- Spacing Header? TopLevelDecl* EOF

Header      <- PackageDecl ImportDecl* OperatorDecl*

Visibility  <- 'public' / 'internal' / 'private'

PackageDecl <- Visibility? Sp 'package' Sp Identifier Sp Semi?
ImportDecl  <- Visibility? Sp 'import'  Sp ImportPath Sp Semi?

ImportPath  <- StringLiteral
             # 未来可扩展：Identifier ('.' Identifier)* 等形式；MVP 先用字符串路径

OperatorDecl <- Visibility? Sp 'operator' Sp OperatorSig Sp Semi?
OperatorSig  <- OperatorFixity Sp IntLiteral Sp StringLiteral
OperatorFixity <- 'infixl' / 'infixr' / 'infix'

TopLevelDecl <- FuncDecl
```

### 函数与块

```
FuncDecl    <- 'func' Sp Identifier Sp ParamList Sp? ReturnType? Sp Block

ParamList   <- '(' Sp? (Param (Sp? ',' Sp? Param)*)? Sp? ')'
Param       <- Identifier Sp? ':' Sp? TypeRef

ReturnType  <- ':' Sp? TypeRef
TypeRef     <- Identifier

Block       <- '{' Sp? StmtList? Sp? '}'
StmtList    <- Stmt (Sp? Semi Sp? Stmt)* Semi?
```

### 语句（MVP 最小）

```
Stmt        <- ReturnStmt
             / ExprStmt

ReturnStmt  <- 'return' (Sp Expr)?                # MVP: 允许 return; 或 return Expr;
ExprStmt    <- Expr
```

### 表达式与后缀（调用与 bracket-call）

Pratt 负责中缀/前缀等；但 MVP 明确需要 `()` 与 `[]` 后缀链，其中 `[]` 是 **bracket-call**：

- 形状：`foo[a, b]`（允许 0+ 个实参）
- 语义：调用形态（不是数组/切片索引）

```
Expr        <- PrattExpr

PrattExpr   <- PostfixExpr                         # 占位：实现用 Pratt，且把 Postfix 视作 led/nud 组合

PostfixExpr <- Primary (Sp? PostfixOp)*
PostfixOp   <- CallSuffix / BracketCallSuffix

CallSuffix  <- '(' Sp? (Expr (Sp? ',' Sp? Expr)*)? Sp? ')'
BracketCallSuffix <- '[' Sp? BracketCallArgs? Sp? ']'
BracketCallArgs   <- Expr (Sp? ',' Sp? Expr)*

Primary     <- IntLiteral
             / StringLiteral
             / Identifier
             / '(' Sp? Expr Sp? ')'
```

### 词法辅助

```
Semi        <- ';'
Sp          <- Spacing
Spacing     <- (Whitespace / LineComment / BlockComment)*
Whitespace  <- [ \\t\\r\\n]+
LineComment <- '//' (!'\\n' .)* ('\\n' / EOF)
BlockComment<- '/*' (!'*/' .)* '*/'

Identifier  <- !Keyword [A-Za-z_][A-Za-z0-9_]*
Keyword     <- 'if' / 'else' / 'for' / 'package' / 'import' / 'operator' / 'func' / 'return' / 'public' / 'internal' / 'private'

IntLiteral  <- '0' / [1-9][0-9]*
StringLiteral <- '\"' (Escape / !'\"' .)* '\"'
Escape      <- '\\\\' [\"\\\\]
EOF         <- !.
```

## MVP 覆盖示例

```
func main(): Int {
  println("Hello, World!");
  return 0
}
```

调用与 bracket-call 链：

```
func main(): Int {
  foo["a", "b"](1, 2)
  return 0
}
```

