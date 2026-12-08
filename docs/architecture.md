# Lin 编译器架构

目标：全编译器核心控制在 **2~3 万行 Go**，架构扁平、阶段边界清晰、编译速度达秒级。

## 五阶段管线

```text
  .lin 源码
     │
     ▼
  1. Lexer & Parser  (internal/lexer, internal/parser, internal/ast)
     │  纯词法与语法分析，生成扁平 AST，无语义依赖
     ▼
  2. Sem             (internal/sem)
     │  名称解析 + 声明处单次类型检查 + 极简 const 折叠
     │  输出：已定型语义模型（同时供 Source Generator 只读消费）
     ▼
  3. Typed IR        (internal/ir)
     │  唯一一层极简带类型中间表示（展开 match/defer/闭包/泛型调用）
     ▼
  4. C17 Codegen     (internal/cgen)
     │  生成可读、零 UB 的标准 C17 源码 + 静态 TypeInfo 表
     ▼
  5. Runtime & CC    (internal/runtime)
        链接极简自研 Mark-Sweep GC Runtime（纯 C，零外部依赖）并调用系统 C 编译器产出可执行文件
```

## 包职责边界

| 包路径 | 职责 | 明确不做 |
| --- | --- | --- |
| `cmd/lin` | CLI 入口（`check`/`build`/`run`/`test`/`fmt`/`gen`） | 不写编译业务逻辑 |
| `internal/source` / `internal/diag` | 源码位置与结构化诊断输出 | 无语法/语义耦合 |
| `internal/lexer` / `internal/token` | 词法切分 | 不做上下文语义猜测 |
| `internal/ast` / `internal/parser` | 语法树与递归下降/Pratt 解析 | 不做符号查找与类型推导 |
| `internal/sem` | 符号表、Trait/泛型单次类型检查、只读语义视图 | 不做 CTFE 解释、不做借用来源证明 |
| `internal/ir` | 单层 Typed IR（CFG/语句/显式闭包与 `defer` 降低） | 不再拆 HIR/TIR/LIR 多层与多套 schema |
| `internal/cgen` | C17 代码生成与 `TypeInfo` 元数据生成 | 不包含类型推导逻辑 |
| `internal/runtime` | 嵌入式极简 Mark-Sweep GC 与基础运行时（C 源码） | 不引入重型 VM 或多后端 ABI |
| `internal/fmt` | Lin 源码格式化 | 不依赖语义检查 |

## 自研极简 Mark-Sweep GC 设计概要（M1 起步）

- **分配头**：所有堆对象（`*T`、闭包环境、容器底层缓冲、`String` 数据、装箱 `dyn Trait`）带统一紧凑对象头（`next` 链表指针、`mark` 标记位、指向静态 `TypeDesc` 指针偏移表的指针）。
- **根追踪**：采用显式轻量影子栈（Shadow Stack / `lin_gc_root` 帧链表）注册活跃指针根，配合全局根表——零平台汇编依赖、严格符合标准 C17、Windows/Linux/macOS 行为 100% 一致，且无保守扫描误留内存问题。
- **回收策略**：分配计数/字节数达到阈值时触发 Stop-the-World Mark-Sweep，标记后清扫未标记对象并动态调整下次阈值；先保证简单正确，自举后再按需演进分代或增量回收。

## Source Generator 插件边界（M4）

- 插件作为独立进程或标准接口消费 `internal/sem` 导出的**只读结构化语义模型**（JSON/API）。
- 插件只产生新的 `.lin` 源码文件（放入构建缓存目录），主编译器随后将其与用户源码一同通过标准五阶段编译，保持核心管线完全纯净。
