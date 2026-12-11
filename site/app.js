const EXAMPLES = {
  overview: {
    file: "main.lin",
    code: `type UserId = I64

struct User {
\tpub id: UserId
\tpub name: String
\tpub active: Bool = true
}

enum LoadErr {
\tEmptyName
\tNotFound(UserId)
}

fun FindUser(id: UserId, name: ?String) -> *User ! LoadErr {
\tlet resolved = name ?? "guest"
\tif resolved == "" { return .Err(.EmptyName) }
\tif id <= 0 { return .Err(.NotFound(id)) }
\tlet u = box User{ id: id; name: resolved }
\t.Ok(u)
}

pub fun Main() -> I64 {
\tlet res: ?*User = match FindUser(42, .Some("Lin")) {
\t\t.Ok(u) => .Some(u)
\t\t.Err(_) => .None
\t}
\tPrintln(res?.name ?? "unknown")
\t0
}`
  },
  concurrency: {
    file: "select_demo.lin",
    code: `fun Worker(tx: Sender[String], label: String) {
\tdefer Println("worker done: \${label}")
\t_ = tx <- "from-\${label}"
}

pub fun Main() -> I64 {
\tlet ch1 = Channel[String].New(1)
\tlet ch2 = Channel[String].New(1)
\tlet p1 = ch1.Split()
\tlet p2 = ch2.Split()

\tlet t1 = spawn Worker(p1.0, "A")
\tlet t2 = spawn Worker(p2.0, "B")

\tlet first = select {
\t\tlet msg = <-p1.1 { msg ?? "closed" }
\t\tlet msg = <-p2.1 { msg ?? "closed" }
\t}
\tPrintln("picked: \${first}")
\tt1.Join()
\tt2.Join()
\t0
}`
  },
  generics: {
    file: "serialize_demo.lin",
    code: `trait Summary {
\tfun Title(self) -> String
}

@Serialize
struct Config {
\tpub host: String
\tpub port: I64 = 8080
}

def Config: Summary {
\tfun Title(self) -> String {
\t\t"\${self.host}:\${self.port}"
\t}
}

fun PrintSummary[T: Summary](item: T) {
\tPrintln(item.Title())
}

pub fun Main() -> I64 {
\tlet cfg = Config{ host: "localhost" }
\tPrintSummary(cfg)
\tPrintln(cfg.ToJson())
\t0
}`
  },
  unsafe: {
    file: "ffi_pin.lin",
    code: `@When(os: .Windows)
@Extern("GetTickCount", lib: "kernel32")
unsafe fun WinGetTickCount() -> U32

@ReprC
struct NativePair {
\tpub a: I64
\tpub b: I64
}

@NoGC
fun SumNative(ptr: RawPtr[NativePair]) -> I64 {
\tunsafe (ptr->a + ptr->b)
}

fun InspectPinned(msg: String) -> I64 {
\tvar pair = NativePair{ a: 19; b: 23 }
\tlet sum = unsafe SumNative(&pair)
\tpin (msg) {
\t\tunsafe {
\t\t\tlet raw = msg.AsRawPtr()
\t\t\tif !raw.IsNull() && msg.Len() > 0 { return sum }
\t\t}
\t}
\t0
}`
  }
};

const KEYWORDS = new Set([
  "fun", "struct", "enum", "trait", "def", "type", "const", "let", "var",
  "pub", "internal", "import", "as", "if", "else", "for", "in", "match",
  "select", "return", "break", "continue", "defer", "spawn", "box", "pin",
  "unsafe", "panic", "recover", "try", "where", "self", "Self", "dyn",
  "asm", "true", "false"
]);

const TYPES = new Set([
  "I8", "I16", "I32", "I64", "ISize", "U8", "U16", "U32", "U64", "USize",
  "F32", "F64", "Bool", "Char", "String", "StringBuilder", "Unit", "Any",
  "Option", "Result", "List", "Map", "Set", "Array", "Slice", "Seq",
  "MutSeq", "Iter", "Channel", "Sender", "Receiver", "Task", "Mutex",
  "Once", "RawPtr", "CFunc", "CChar", "CInt", "CSize", "CVoid"
]);

function escapeHtml(s) {
  return s
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;");
}

function highlightLin(src) {
  let out = "";
  let i = 0;
  const n = src.length;
  while (i < n) {
    if (src[i] === "/" && src[i + 1] === "/") {
      const end = src.indexOf("\n", i);
      const cut = end === -1 ? n : end;
      out += `<span class="tok-com">${escapeHtml(src.slice(i, cut))}</span>`;
      i = cut;
      continue;
    }
    if (src[i] === '"') {
      let j = i + 1;
      while (j < n && src[j] !== '"') {
        if (src[j] === "\\") j += 2;
        else j += 1;
      }
      if (j < n) j += 1;
      out += `<span class="tok-str">${escapeHtml(src.slice(i, j))}</span>`;
      i = j;
      continue;
    }
    if (src[i] === "@" && /[A-Za-z_]/.test(src[i + 1] || "")) {
      let j = i + 1;
      while (j < n && /[A-Za-z0-9_]/.test(src[j])) j += 1;
      out += `<span class="tok-attr">${escapeHtml(src.slice(i, j))}</span>`;
      i = j;
      continue;
    }
    if (/[0-9]/.test(src[i])) {
      let j = i;
      while (j < n && /[0-9A-Za-z_.]/.test(src[j])) {
        if (src[j] === "." && src[j + 1] === ".") break;
        j += 1;
      }
      out += `<span class="tok-num">${escapeHtml(src.slice(i, j))}</span>`;
      i = j;
      continue;
    }
    if (/[A-Za-z_]/.test(src[i])) {
      let j = i + 1;
      while (j < n && /[A-Za-z0-9_]/.test(src[j])) j += 1;
      const word = src.slice(i, j);
      if (KEYWORDS.has(word)) {
        out += `<span class="tok-kw">${word}</span>`;
      } else if (TYPES.has(word)) {
        out += `<span class="tok-ty">${word}</span>`;
      } else if (src[j] === "(") {
        out += `<span class="tok-fn">${word}</span>`;
      } else {
        out += escapeHtml(word);
      }
      i = j;
      continue;
    }
    const two = src.slice(i, i + 2);
    if (["->", "<-", "=>", "??", "?.", "==", "!=", "<=", ">="].includes(two)) {
      out += `<span class="tok-op">${escapeHtml(two)}</span>`;
      i += 2;
      continue;
    }
    out += escapeHtml(src[i]);
    i += 1;
  }
  return out;
}

const I18N_EN = {
  "nav.tour": "5-Min Tour",
  "nav.features": "Features",
  "nav.examples": "Examples",
  "nav.design": "Design",
  "nav.arch": "Toolchain",
  "nav.download": "Download",
  "hero.badge": "Self-Hosted · Windows x86_64 Native PE64 (Zero gcc)",
  "hero.title": "Fast-Compiling, Ergonomic <span class=\"grad-text\">Application Language</span>",
  "hero.lead": "Keep the simplicity of Go's GC &amp; value structs, gain Rust/Zig-grade <code>enum</code> <code>match</code>, <code>?T</code> / <code>T ! E</code>, and <code>select</code> channels, and isolate systems code cleanly with <code>unsafe</code>, <code>RawPtr[T]</code>, and <code>pin</code>.",
  "hero.ctaDownload": "Download Lin 0.2.0",
  "hero.ctaTour": "5-Minute Syntax Tour",
  "hero.ctaVscode": "VS Code Extension (.vsix)",
  "stat.selfhostVal": "100% Pure Lin",
  "stat.selfhostLbl": "Lexer, Sem, IR, Native PE64 &amp; LSP",
  "stat.nativeVal": "Zero External Linker",
  "stat.nativeLbl": "In-memory PE64 .exe emitter on Windows",
  "stat.genVal": "Easy to Learn",
  "stat.genLbl": "Zero borrow checker, no class trees or CTFE traps",
  "tab.overview": "Values &amp; Errors",
  "tab.concurrency": "Concurrency &amp; select",
  "tab.generics": "Generics &amp; @Serialize",
  "tab.unsafe": "unsafe / pin / FFI",
  "btn.copy": "Copy",
  "tour.heading": "5-Minute Syntax Tour (For Beginners)",
  "tour.sub": "If you know any of Go, Python, TypeScript, C#, or Rust, you can read and write Lin within minutes.",
  "tour.c1.title": "1. Bindings &amp; Functions",
  "tour.c1.note": "<code>let</code> is immutable, <code>var</code> is mutable, and the last expression in a block returns automatically without needing <code>return</code>.",
  "tour.c2.title": "2. Collections &amp; Iteration",
  "tour.c2.note": "Literals work cleanly: <code>[...]</code> for lists/arrays, <code>[\"k\": v]</code> / <code>[:]</code> for maps, and <code>for x in ...</code> loops directly.",
  "tour.c3.title": "3. Structs vs <code>box</code> (*T)",
  "tour.c3.note": "<code>struct</code> defaults to stack values; write <code>box Expr</code> for shared or recursive GC-managed <code>*T</code> pointers.",
  "tour.c4.title": "4. Nullables <code>?T</code> &amp; Errors <code>T ! E</code>",
  "tour.c4.note": "Use <code>?.</code>, <code>??</code>, and <code>try</code> to keep happy paths flat without hidden exceptions.",
  "tour.c5.title": "5. Exhaustive <code>match</code>",
  "tour.c5.note": "Both <code>enum</code> payloads and structs destructure via <code>match</code> or <code>if let</code> with compiler exhaustiveness checks.",
  "tour.c6.title": "6. <code>spawn</code> &amp; <code>defer</code>",
  "tour.c6.note": "Run work concurrently with <code>spawn</code>, clean up files/locks with <code>defer</code>, and wait via <code>t.Join()</code>.",
  "feat.heading": "Core Language Features",
  "feat.sub": "Every feature below is implemented in the self-hosted compiler and verified on Windows Native and Linux C17.",
  "feat.f1.title": "Value <code>struct</code> &amp; Algebraic <code>enum</code>",
  "feat.f1.desc": "Named, tuple, and anonymous structs construct via <code>T{...}</code> or <code>.{...}</code> in O(1) with structural <code>==</code>; exhaustive <code>match</code> supports <code>|</code>, guards, <code>if let</code>, and sequence patterns.",
  "feat.f2.title": "<code>*T</code> + <code>box</code> &amp; Tracing GC",
  "feat.f2.desc": "Use <code>box Expr</code> for GC-managed pointers <code>*T</code> (single-layer auto-deref, no pointer arithmetic or UAF); standard containers (<code>List</code>, <code>Map</code>, <code>Set</code>) are lightweight reference-semantics handles.",
  "feat.f3.title": "<code>?T</code> / <code>T ! E</code> &amp; <code>try</code> Flow",
  "feat.f3.desc": "Null-safe <code>?.</code> / <code>?[i]</code>, lazy fallback <code>??</code>, and high-precedence <code>try expr</code>; unrecoverable panics unwind cleanly through <code>panic</code> / <code>recover</code> and deterministic <code>defer</code> stacks.",
  "feat.f4.title": "<code>spawn</code>, <code>&lt;-</code> &amp; <code>select</code>",
  "feat.f4.desc": "<code>spawn { ... }</code> yields typed <code>Task[T]</code>; <code>Channel[T]</code> / <code>Sender[T]</code> / <code>Receiver[T]</code> communicate via blocking <code>&lt;-</code>, multi-arm <code>select</code>, <code>Mutex[T]</code>, and <code>Once[T]</code>.",
  "feat.f5.title": "<code>[T]</code> Generics, <code>trait</code> &amp; Codegen",
  "feat.f5.desc": "Declarative <code>[T]</code> generics typecheck once at definition against <code>where</code> bounds; operator traits, <code>dyn Trait</code> with O(1) <code>Downcast[T]</code>, and zero-reflection <code>@Serialize</code> via <code>lin gen</code>.",
  "feat.f6.title": "Isolated Systems &amp; FFI Escape Hatch",
  "feat.f6.desc": "Auditable <code>unsafe</code> blocks, <code>RawPtr[T]</code> (with <code>p-&gt;field</code>, <code>p + n</code>, <code>&amp;lvalue</code>), lexical <code>pin (...)</code>, <code>@NoGC</code> enforcement, <code>@Extern(\"sym\", lib: \"...\")</code>, and <code>@When</code> conditional compilation.",
  "bound.heading": "Deliberate Red Lines: Why Lin Stays Fast",
  "bound.sub": "Predictable build times come from knowing what NOT to put into the core compiler.",
  "bound.colNeed": "Need",
  "bound.colLin": "Lin Approach",
  "bound.colAvoid": "Explicitly Excluded",
  "bound.r1c1": "Memory safety &amp; hot paths",
  "bound.r1c2": "Value <code>struct</code> + <code>var</code> ref params + Tracing GC + <code>@NoGC</code> / <code>RawPtr[T]</code>",
  "bound.r1c3": "<code>own</code>/<code>share</code>/<code>weak</code>, lifetime proofs, partial moves",
  "bound.r2c1": "Polymorphism &amp; reuse",
  "bound.r2c2": "<code>trait</code>, single-check <code>[T]</code> generics, <code>dyn Trait</code>, scoped <code>def Type</code> extensions",
  "bound.r2c3": "<code>class</code> inheritance, <code>in</code>/<code>out</code> variance, HKT, associated type projections",
  "bound.r3c1": "Serialization &amp; boilerplate",
  "bound.r3c2": "<code>@Serialize</code> + <code>lin gen</code> Source Generator + compile-time <code>const</code> / <code>@When</code>",
  "bound.r3c3": "Full CTFE interpreter, first-class <code>Type</code> values, overload backtracking",
  "bound.r4c1": "Deterministic resource cleanup",
  "bound.r4c2": "Lexical <code>defer</code> stack + <code>Close</code> trait (files, sockets, locks, channels)",
  "bound.r4c3": "Implicit RAII <code>Drop</code> chains and hidden move constructors",
  "arch.heading": "Self-Hosted Compiler Pipeline",
  "arch.sub": "Directories are modules. The compiler, stdlib, and core runtime are all written in pure Lin with verified fixed-point bootstrap.",
  "arch.s1": "Hand-written lexer &amp; recursive-descent/Pratt parser with doc comments preserved for LSP.",
  "arch.s2": "Reads typed attribute ASTs (e.g. <code>@Serialize</code>) and feeds generated <code>.lin</code> files into the build.",
  "arch.s3": "Local type inference, <code>@NoGC</code> / <code>pin</code> checks, and CFG/SSA IR preserving GC safepoints.",
  "arch.s4": "Direct in-memory Windows x86_64 PE64 emission (zero gcc); Unix uses frozen C17 seed fallback.",
  "arch.cliTitle": "Batteries-Included CLI &amp; Built-in LSP",
  "cli.init": "Initialize a <code>lin.toml</code> project",
  "cli.run": "Compile and run immediately",
  "cli.build": "Build a package or workspace",
  "cli.test": "Discover &amp; run all <code>@Test</code> functions",
  "cli.bench": "Run <code>@Bench</code> suites with <code>-O2</code>",
  "cli.fmt": "Format source code canonically",
  "cli.gen": "Run Source Generator plugins",
  "cli.lsp": "Start built-in Language Server",
  "dl.heading": "Download 0.2.0 or Bootstrap from Source",
  "dl.sub": "Release archives bundle the compiler binary, pure Lin stdlib &amp; runtime, docs, and ready-to-install VS Code .vsix.",
  "dl.win": "Zero gcc or external linker needed on Windows x86_64.",
  "dl.linux": "Builds and links natively via any system C17 compiler (<code>gcc</code> / <code>clang</code>).",
  "dl.vscode": "TextMate syntax highlighting, formatting, and built-in <code>lin lsp</code> client via <code>code --install-extension</code>.",
  "dl.srcTitle": "Bootstrap from Source (requires any C17 compiler + just)"
};

const codeView = document.getElementById("codeView");
const codeFilename = document.getElementById("codeFilename");
const copyBtn = document.getElementById("copyCodeBtn");
const tabBtns = document.querySelectorAll(".tab-btn");
const langToggle = document.getElementById("langToggle");

let currentTab = "overview";
let currentLang = "zh";
const ZH_DEFAULTS = {};

document.querySelectorAll("[data-i18n]").forEach((el) => {
  ZH_DEFAULTS[el.getAttribute("data-i18n")] = el.innerHTML;
});

function renderExample(key) {
  currentTab = key;
  const item = EXAMPLES[key];
  codeFilename.textContent = item.file;
  codeView.innerHTML = highlightLin(item.code);
  tabBtns.forEach((btn) => {
    btn.classList.toggle("active", btn.dataset.tab === key);
  });
}

function highlightAllSnippets() {
  document.querySelectorAll("code.lin-snippet").forEach((el) => {
    el.innerHTML = highlightLin(el.textContent || "");
  });
}

function applyLang(lang) {
  currentLang = lang;
  document.documentElement.lang = lang === "en" ? "en" : "zh-CN";
  langToggle.textContent = lang === "en" ? "中文" : "EN";
  const dict = lang === "en" ? I18N_EN : ZH_DEFAULTS;
  document.querySelectorAll("[data-i18n]").forEach((el) => {
    const key = el.getAttribute("data-i18n");
    if (dict[key] !== undefined) el.innerHTML = dict[key];
  });
}

tabBtns.forEach((btn) => {
  btn.addEventListener("click", () => renderExample(btn.dataset.tab));
});

copyBtn.addEventListener("click", async () => {
  try {
    await navigator.clipboard.writeText(EXAMPLES[currentTab].code);
    copyBtn.textContent = currentLang === "en" ? "Copied!" : "已复制!";
    setTimeout(() => {
      copyBtn.textContent = currentLang === "en" ? "Copy" : "复制代码";
    }, 1500);
  } catch {
    copyBtn.textContent = currentLang === "en" ? "Copy failed" : "复制失败";
  }
});

langToggle.addEventListener("click", () => {
  applyLang(currentLang === "zh" ? "en" : "zh");
});

highlightAllSnippets();
renderExample("overview");
