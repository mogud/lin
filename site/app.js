const EXAMPLES = {
  overview: {
    file: "main.lin",
    cmd: "lin run main.lin",
    out: "Lin",
    code: `type UserId = I64
struct User { pub id: UserId; pub name: String }
enum LoadErr { NotFound(UserId) }

fun FindUser(id: UserId, name: ?String) -> *User ! LoadErr {
\tif id <= 0 { return .Err(.NotFound(id)) }
\tlet u = box User{ id: id; name: name ?? "guest" }
\t.Ok(u)
}

pub fun Main() -> I64 {
\tlet user: ?*User = match FindUser(42, .Some("Lin")) {
\t\t.Ok(u) => .Some(u)
\t\t.Err(_) => .None
\t}
\tPrintln(user?.name ?? "unknown")
\t0
}`
  },
  concurrency: {
    file: "select.lin",
    cmd: "lin run select.lin",
    out: "picked: from-A",
    code: `fun Worker(tx: Sender[String], label: String) {
\tdefer Println("worker done: \${label}")
\t_ = tx <- "from-\${label}"
}

pub fun Main() -> I64 {
\tlet .(tx1, rx1) = Channel[String].New(1).Split()
\tlet .(tx2, rx2) = Channel[String].New(1).Split()
\tlet t1 = spawn Worker(tx1, "A")
\tlet t2 = spawn Worker(tx2, "B")
\tlet first = select {
\t\tlet msg = <-rx1 { msg ?? "closed" }
\t\tlet msg = <-rx2 { msg ?? "closed" }
\t}
\tPrintln("picked: \${first}")
\tt1.Join()
\tt2.Join()
\t0
}`
  },
  generics: {
    file: "serialize.lin",
    cmd: "lin gen . && lin run .",
    out: "{\"host\":\"localhost\",\"port\":8080}",
    code: `trait Summary {
\tfun Title(self) -> String
}

@Serialize
struct Config {
\tpub host: String
\tpub port: I64 = 8080
}

def Config: Summary {
\tfun Title(self) -> String { "\${self.host}:\${self.port}" }
}

pub fun Main() -> I64 {
\tlet cfg = Config{ host: "localhost" }
\tPrintln(cfg.Title())
\tPrintln(cfg.ToJson())
\t0
}`
  },
  unsafe: {
    file: "ffi_pin.lin",
    cmd: "lin check ffi_pin.lin",
    out: "0 errors · @NoGC verified",
    code: `@When(os: .Windows)
@Extern("GetTickCount", lib: "kernel32")
unsafe fun WinGetTickCount() -> U32

@ReprC
struct NativePair { pub a: I64; pub b: I64 }

@NoGC
fun SumNative(ptr: RawPtr[NativePair]) -> I64 {
\tunsafe (ptr->a + ptr->b)
}

fun InspectPinned(msg: String) -> I64 {
\tvar pair = NativePair{ a: 19; b: 23 }
\tpin (msg) {
\t\tunsafe {
\t\t\tlet raw = msg.AsRawPtr()
\t\t\tif !raw.IsNull() && msg.Len() > 0 { return SumNative(&pair) }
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
  "nav.tour": "Syntax Tour",
  "nav.features": "Code Showcase",
  "nav.arch": "Toolchain",
  "nav.download": "Download",
  "hero.badge": "Self-Hosted · Windows Native PE64",
  "hero.title": "Reads like a script,<br /><span class=\"jb-gradient-text\">runs as native code</span>",
  "hero.lead": "Value semantics meet tracing GC, exhaustive matching, error flows, and channel concurrency — native speed with zero borrow-checker friction.",
  "hero.ctaTour": "5-Minute Tour",
  "hero.ctaDownload": "Download Lin 0.2.0",
  "hero.ctaVscode": "VS Code Extension ↗",
  "btn.copy": "Copy",
  "tour.kicker": "SYNTAX IN 5 MINUTES",
  "tour.heading": "5-Minute Syntax Tour",
  "tour.sub": "Read the code directly — one concept per card.",
  "tour.c1.title": "Variables &amp; Returns",
  "tour.c1.note": "<code>let</code> is immutable; <code>var</code> is mutable.",
  "tour.c2.title": "Lists, Maps &amp; Loops",
  "tour.c2.note": "<code>[...]</code> builds lists; <code>[:]</code> builds empty maps.",
  "tour.c3.title": "Value Structs &amp; box",
  "tour.c3.note": "Stack copies by default; add <code>box</code> for GC heap.",
  "tour.c4.title": "Nullable ?T &amp; Result T ! E",
  "tour.c4.note": "<code>??</code> defaults, <code>?.</code> chains, <code>try</code> returns early.",
  "tour.c5.title": "Enums &amp; Exhaustive match",
  "tour.c5.note": "Checked for exhaustiveness with guards &amp; <code>|</code>.",
  "tour.c6.title": "Concurrency &amp; defer",
  "tour.c6.note": "<code>spawn</code> tasks, <code>defer</code> cleans up.",
  "feat.kicker": "SHOW, DON'T TELL",
  "feat.heading": "Advanced features, shown in code",
  "feat.sub": "Predictable compile speed, reflection-free generation, and clean systems escape hatches.",
  "feat.b1.title": "Single-Check [T] Generics &amp; Traits",
  "feat.b2.title": "@Serialize Without Reflection",
  "feat.b3.title": "@NoGC Verification &amp; RawPtr",
  "feat.b4.title": "@When &amp; C FFI",
  "arch.kicker": "SELF-HOSTED CLI",
  "arch.heading": "One binary for the entire workflow",
  "arch.sub": "Pure Lin self-hosted compiler: native PE64 on Windows, C17 fallback on Linux.",
  "dl.kicker": "GET STARTED · v0.2.0",
  "dl.heading": "Download Lin 0.2.0",
  "dl.win": "Zero gcc needed; emits native .exe directly.",
  "dl.linux": "Builds cleanly with system gcc or clang.",
  "dl.vscodeTitle": "VS Code Extension",
  "dl.vscode": "Highlighting, formatting &amp; hover out of the box.",
  "cli.c1": "# Initialize a lin.toml workspace project",
  "cli.c2": "# Compile &amp; run within seconds",
  "cli.c3": "# Discover and run all @Test suites",
  "cli.c4": "# Run @Serialize code generators",
  "cli.c5": "# Format code canonically (UTF-8 / LF)",
  "cli.c6": "# Built-in LSP (diagnostics, hover, goto-def)",
  "src.c1": "# Or bootstrap from source (requires any C17 compiler + just)",
  "src.c2": "# Full test suite + fixed-point bootstrap check",
  "src.c3": "# Link local VS Code extension for development"
};

const EN_SNIPPETS = {
  tour1: `const PI = 3.14

fun Add(a: I64, b: I64) -> I64 {
\ta + b   // last expression returns
}

fun Demo() -> I64 {
\tlet name = "Lin"
\tvar count = 0
\tcount += 1
\tAdd(count, 41)
}`,
  tour2: `// Lists & empty List
let nums = [1, 2, 3]
let empty: List[I64] = []

// Maps & empty Map [:]
let scores = ["alice": 95]
let blank: Map[String, I64] = [:]

for x in nums {
\tPrintln("\${x}")
}`,
  bento1: `trait Show { fun Text(self) -> String }

fun Log[T: Show](item: T) {
\tPrintln(item.Text())
}

// Dynamic dispatch & safe downcast
let d: dyn Show = item as dyn Show
if let u = d.Downcast[User]() { Println(u.name) }`,
  bento2: `@Serialize
struct Config {
\tpub host: String
\tpub port: I64 = 8080
}

// Generated at build time by lin gen:
let json = Config{ host: "localhost" }.ToJson()`
};

const ZH_TITLE = document.title;
const EN_TITLE = "Lin — Fast-Compiling, Ergonomic Application Language";

const codeView = document.getElementById("codeView");
const codeGutter = document.getElementById("codeGutter");
const codePre = document.querySelector(".ide-pre");
const codeCmd = document.getElementById("codeCmd");
const codeOut = document.getElementById("codeOut");
const copyBtn = document.getElementById("copyCodeBtn");
const tabBtns = document.querySelectorAll(".ide-tab");
const langToggle = document.getElementById("langToggle");

let currentTab = "overview";
let currentLang = "zh";
const ZH_DEFAULTS = {};
const ZH_SNIPPETS = {};

document.querySelectorAll("[data-i18n]").forEach((el) => {
  ZH_DEFAULTS[el.getAttribute("data-i18n")] = el.innerHTML;
});

document.querySelectorAll("code.lin-snippet[data-snippet]").forEach((el) => {
  ZH_SNIPPETS[el.getAttribute("data-snippet")] = el.textContent || "";
});

function renderExample(key, animate = false) {
  currentTab = key;
  const item = EXAMPLES[key];
  tabBtns.forEach((btn) => {
    btn.classList.toggle("active", btn.dataset.tab === key);
  });
  const apply = () => {
    const lines = item.code.split("\n").length;
    codeGutter.innerHTML = Array.from({ length: lines }, (_, i) => i + 1).join("<br />");
    codeCmd.textContent = item.cmd;
    codeOut.textContent = item.out;
    codeView.innerHTML = highlightLin(item.code);
    codePre.classList.remove("switching");
  };
  if (animate) {
    codePre.classList.add("switching");
    setTimeout(apply, 100);
  } else {
    apply();
  }
}

function highlightAllSnippets(lang = currentLang) {
  document.querySelectorAll("code.lin-snippet").forEach((el) => {
    const id = el.getAttribute("data-snippet");
    const raw =
      id && lang === "en" && EN_SNIPPETS[id]
        ? EN_SNIPPETS[id]
        : id && ZH_SNIPPETS[id]
          ? ZH_SNIPPETS[id]
          : el.textContent || "";
    el.innerHTML = highlightLin(raw);
  });
}

function applyLang(lang) {
  currentLang = lang;
  document.documentElement.lang = lang === "en" ? "en" : "zh-CN";
  document.title = lang === "en" ? EN_TITLE : ZH_TITLE;
  langToggle.textContent = lang === "en" ? "中文" : "EN";
  const dict = lang === "en" ? I18N_EN : ZH_DEFAULTS;
  document.querySelectorAll("[data-i18n]").forEach((el) => {
    const key = el.getAttribute("data-i18n");
    if (dict[key] !== undefined) el.innerHTML = dict[key];
  });
  highlightAllSnippets(lang);
}

tabBtns.forEach((btn) => {
  btn.addEventListener("click", () => renderExample(btn.dataset.tab, true));
});

copyBtn.addEventListener("click", async () => {
  try {
    await navigator.clipboard.writeText(EXAMPLES[currentTab].code);
    copyBtn.textContent = currentLang === "en" ? "Copied!" : "已复制!";
    setTimeout(() => {
      copyBtn.textContent = currentLang === "en" ? "Copy" : "复制";
    }, 1500);
  } catch {
    copyBtn.textContent = currentLang === "en" ? "Failed" : "失败";
  }
});

langToggle.addEventListener("click", () => {
  applyLang(currentLang === "zh" ? "en" : "zh");
});

document.querySelectorAll(".spotlight").forEach((el) => {
  el.addEventListener("mousemove", (e) => {
    const rect = el.getBoundingClientRect();
    el.style.setProperty("--mx", `${e.clientX - rect.left}px`);
    el.style.setProperty("--my", `${e.clientY - rect.top}px`);
  });
});

const observer = new IntersectionObserver(
  (entries) => {
    entries.forEach((entry) => {
      if (entry.isIntersecting) {
        entry.target.classList.add("in-view");
        observer.unobserve(entry.target);
      }
    });
  },
  { threshold: 0.1 }
);
document.querySelectorAll(".reveal:not(.in-view)").forEach((el, idx) => {
  el.style.transitionDelay = `${Math.min((idx % 3) * 65, 160)}ms`;
  observer.observe(el);
});

const navAnchors = Array.from(document.querySelectorAll(".nav-links a"));
const sections = navAnchors
  .map((a) => document.querySelector(a.getAttribute("href")))
  .filter(Boolean);

window.addEventListener(
  "scroll",
  () => {
    const pos = window.scrollY + 150;
    let activeId = "";
    sections.forEach((sec) => {
      if (pos >= sec.offsetTop) activeId = sec.id;
    });
    navAnchors.forEach((a) => {
      a.classList.toggle("active", a.getAttribute("href") === `#${activeId}`);
    });
  },
  { passive: true }
);

highlightAllSnippets();
renderExample("overview", false);
