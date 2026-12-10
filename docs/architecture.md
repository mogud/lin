# Lin 编译器架构

Lin 编译器现已**完全自举**（约 5,000 行纯 Lin 代码），采用单后端 C17 + 极简精确 Mark-Sweep GC 运行时，仓库通过单文件 C17 种子 `bootstrap/lin.c` 实现零外部工具链自举。

## 编译管线

```text
  .lin 源码（目录即模块）
     │
     ▼
  1. Lexer & Parser  (compiler/token.lin, compiler/lexer.lin, compiler/ast.lin, compiler/parser.lin)
     │  纯词法与递归下降/Pratt 解析，生成扁平 AST
     ▼
  2. Source Gen      (compiler/gen.lin)
     │  只读消费声明 AST（如 @Serialize），产出标准 .lin 源码并入管线
     ▼
  3. Sem & Check     (compiler/sem.lin)
     │  符号收集、类型推导、泛型单态化、Trait/dyn Trait 解析与语义诊断（CheckAll）
     ▼
  4. C17 Codegen     (compiler/cgen.lin)
     │  生成可读、零 UB 的标准 C17 源码（含精确 GC 追踪器、闭包环境、虚表、测试入口）
     ▼
  5. Runtime & CC    (runtime/*.lin -> runtime/c/lin_core.c + runtime/c/lin_shim.c / lin_runtime.h)
        链接纯 Lin 编写的自研 Mark-Sweep GC + 并发运行时（lin_core.c）与薄 C17 平台/OS/setjmp Shim（lin_shim.c），调用系统 C17 编译器产出可执行文件
```

## 目录与模块职责

| 路径 | 职责 |
| --- | --- |
| `compiler/` | 纯 Lin 自举编译器源码（`token`、`lexer`、`ast`、`parser`、`sem`、`cgen`、`gen`、`fmt`、`manifest`、`main`） |
| `runtime/` | 纯 Lin 核心运行时（`runtime/*.lin` 经 `--no-runtime` 生成 `runtime/c/lin_core.c`）与薄 C17 平台/OS/setjmp Shim（`runtime/c/lin_shim.c` / `lin_runtime.h`） |
| `bootstrap/lin.c` | 受版本控制的自举引导种子（仅在编译器自身使用新语法或里程碑时用 `just update-seed` 刷新） |
| `std/` | 纯 Lin 标准库模块（目录即模块：`std/path/`、`std/fs/`、`std/json/`、`std/testing/`） |
| `tests/` | 端到端核心语言回归测试套件（由 `lin test tests` 驱动） |

## 自研极简 Mark-Sweep GC 设计概要

- **分配头**：所有堆对象（`*T`、闭包环境、容器底层缓冲、`String` 数据、装箱 `dyn Trait`、`Channel[T]`、`Mutex[T]`、`Task`）带统一紧凑对象头（`next` 链表指针、`mark` 标记位、静态 `LinTypeDesc` 描述符）。
- **精确根追踪**：采用 `_Thread_local` 轻量影子栈（`LinGcRootFrame` 帧链表）注册活跃指针根，配合多参数调用与表达式临时根自动落盘（`SpillGC`），零平台汇编依赖、严格符合标准 C17。
- **并发协调**：全局分配锁保护堆链表（Windows `SRWLOCK` / POSIX `pthread_mutex_t`），后台 `Task` 活跃期间延迟自动 Sweep，避免多线程竞态与误回收。
- **Native / M:N 阶段演进方向**：随原生交叉编译后端与 M:N 调度器同步升级为 **Go 式非移动并发三色标记-清除**（基于精确 Stack Map 与 Safepoint 抢占点淘汰影子栈帧链表，混合写屏障配合 Size-Class Span 位图回收；`pin` 保持为词法 Keep-Alive 根保活作用域）。
