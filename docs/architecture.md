# Lin 编译器架构

Lin 编译器现已**完全自举**，当前以 **Windows x86_64 Native PE64**（无外部工具链、零 gcc / 外部 linker）为 Windows 默认主力后端；**C17 后端**（`--cgen` / `bootstrap/lin.c`）已于 `select` 与语言表面闭合后进入功能冻结期，仅作冷启动自举种子及 ELF64/Mach-O 落地前的 Unix 过渡回退。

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
  4. Backend         (a) Native IR & x64 PE64 (compiler/ir.lin + compiler/native_x64.lin) -> 内存直出 PE64 .exe + 纯 Lin runtime/（Windows 默认）
                     (b) C17 Codegen (compiler/cgen.lin, 已冻结) -> 系统 C17 编译器 + runtime/c/（--cgen / Unix 回退）
```

## 目录与模块职责

| 路径 | 职责 |
| --- | --- |
| `compiler/` | 纯 Lin 自举编译器源码（`token`、`lexer`、`ast`、`parser`、`sem`、`ir`、`cgen`、`native_x64`、`gen`、`fmt`、`lsp`、`manifest`、`main`） |
| `runtime/` | 纯 Lin 核心运行时（`runtime/*.lin` + `runtime/native/*.lin`；另同步生成 `runtime/c/lin_core.c` 与薄 C17 Shim `lin_shim.c`/`lin_runtime.h`） |
| `bootstrap/lin.c` | 受版本控制的自举引导种子（仅在编译器自身使用新语法或里程碑时用 `just update-seed` 刷新） |
| `std/` | 纯 Lin 标准库模块（目录即模块：`std/path/`、`std/fs/`、`std/json/`、`std/testing/`） |
| `tests/` | 端到端核心语言回归测试套件（由 `lin test tests` 驱动） |

## 自研极简 Mark-Sweep GC 设计概要

- **分配头**：所有堆对象（`*T`、闭包环境、容器底层缓冲、`String` 数据、装箱 `dyn Trait`、`Channel[T]`、`Mutex[T]`、`Task`）带统一紧凑对象头（`next` 链表指针、`mark` 标记位、静态 `LinTypeDesc` 描述符）。
- **精确根追踪**：采用 `_Thread_local` 轻量影子栈（`LinGcRootFrame` 帧链表）注册活跃指针根，配合多参数调用与表达式临时根自动落盘（`SpillGC`），零平台汇编依赖、严格符合标准 C17。
- **并发协调**：全局分配锁保护堆链表（Windows `SRWLOCK` / POSIX `pthread_mutex_t`），后台 `Task` 活跃期间延迟自动 Sweep，避免多线程竞态与误回收。
- **Native / M:N 运行时（Windows x86_64 已落地，见 `runtime/native/`）**：
  - **并发三色 GC（`native_gc.lin`）**：基于 `.rdata` 精确 RBP Stack Map 与循环 Safepoint 淘汰影子栈帧链表，Size-Class 8KB Span 分页 + 3 级 48-bit `PageMap` 位图回收，配合混合写屏障、阻塞系统调用停顿与后台并发标记线程；`pin` 保持为词法 Keep-Alive 根保活作用域（不做分代写屏障与并发搬迁压缩）。
  - **M:N 协程调度器（`native_sched.lin`）**：采用 **`Coro`（协程执行载体）/ `Worker`（OS 线程）/ `RunQ`（本地工作窃取队列）** 模型，`Coro` 栈默认 `256KB MEM_RESERVE` + 初始 `8KB` 可读写页与 `PAGE_GUARD` VEH 按需扩页，隔离每协程 `defer`/`recover`/用户态 `@ThreadLocal`，支持 `Channel`/`select`/`Mutex`/`Task` 协程级挂起唤醒；后续规划接入异步 Netpoller（`IOCP`/`epoll`/`kqueue`）、Timer 堆、阻塞 syscall `RunQ` 移交，并按需在 `std.runtime` 抽象原子三态唤醒原语（如 `WaitSlot` / `Yield`）以支撑生态自定义非标准异步 I/O。
