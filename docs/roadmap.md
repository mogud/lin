# Lin 迭代路线图

本文件是 Lin 的唯一进度清单。**只维护阶段勾选与当前焦点，不写按提交堆积的过程日记。**

当前阶段：**M5 已完成自举闭环（Stage 1 → Stage 2 → Stage 3 字节级不动点通过）**

## M1：最小可运行闭环

目标：跑通 `Lexer → Parser → Sem → Typed IR → C17 + Mark-Sweep GC`，能够编译并执行真实 `.lin` 程序。

- [x] 移植并精简 `lexer` / `token` / `source` / `diag`（从 `archive/` 精选复用）
- [x] 移植并精简 `ast` / `parser`（按 `docs/spec.md` 删去旧借用/CTFE/多轨持有语法，保留 `@Attr`、`*T`、`defer`、lambda）
- [x] 实现基础 `sem`（符号解析 + 基础类型检查：标量、函数、控制流、`struct`、`*T`、`var`、`defer`、结构 `==`）
- [x] 实现单层 `ir`（极简 Typed IR）
- [x] 实现 `cgen`（C17 代码生成）与极简自研 Mark-Sweep GC Runtime
- [x] 打通 `lin build` / `lin run` / `lin check` 与端到端 `.lin` 黄金测试（`just check` < 10 秒）

## M2：现代类型系统与泛型

目标：完整支持应用级核心类型特性与多文件包组织，并保持声明处单次泛型检查。

- [x] `enum`（ADT）与穷尽 `match` 模式匹配
- [x] `trait`、`impl`、`where` 约束与 `dyn Trait` 动态分派
- [x] 声明式 `[T]` 泛型（泛型类型、泛型函数、泛型方法；声明处单次检查）
- [x] 闭包自动捕获与 trailing lambda
- [x] 多文件包、`import`、`package` 可见性与模块成员
- [x] `lin fmt`（复用并精简 `archive/` formatter）与 `lin test`（`@Test` 发现与运行）

## M3：实用标准库与运行时元数据

目标：具备编写真实 CLI / 解析器 / 服务工具的标准库能力。

- [x] `Option[T]`、`Result[T, E]`、`String`、`StringBuilder`
- [x] `List[T]`、`Map[K, V]`、`Set[T]`
- [x] 文件 / 进程 / 环境变量 / 标准 I/O 与错误传播
- [x] 极简只读 `TypeInfo`（`std.reflect`）与通用格式化打印
- [x] 基础并发原语：`Mutex`
- [ ] 扩展并发原语：`Task` / `Channel[T]`（不阻塞 M5 自举）
- [x] 用 Lin 编写并运行一个真实 CLI 工具作为阶段验收

## M4：Source Generator 编译器插件

目标：建立不污染核心类型检查器的现代元编程生态。

- [x] 暴露只读结构化语义模型接口（类型、字段、方法、`@Attr`）
- [x] 实现 `lin gen` 插件调度与生成源码并入编译管线
- [x] 使用插件实现 `@Serialize`（零反射 JSON 编解码）端到端验收

## M5：自举（Stage 1 → Stage 2）

目标：用 Lin 编写 Lin 编译器，完成自举闭环。

- [x] 用 Lin 实现前端（Lexer / Parser / AST）
- [x] 用 Lin 实现语义分析与单层 Typed IR
- [x] 用 Lin 实现 C17 后端与 CLI
- [x] Stage 1 编译 Stage 2，并通过全套端到端 `.lin` 语料等价性验收
- [ ] *(自举后可选)* 评估并按需从 `archive/internal/backend/nativecode` 接回原生后端
