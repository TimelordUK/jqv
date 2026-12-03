# jqv — design

> **jqv** (working name) is a fast terminal workbench for JSON. Open a document, take it apart,
> and put it back together with jq, the way a mechanic strips an engine on the bench.

This is a living document. Settled decisions are stated plainly; open questions are marked
**OPEN** and tracked in [WISHLIST.md](WISHLIST.md).

---

## 1. Why

| Tool | What's good | What hurts |
|---|---|---|
| jq | Enormously powerful | Write-only at the prompt: edit, run, squint at the error, repeat. Hard to learn by trial |
| jless | Fast, vim-keyed tree viewer | View only: no queries, no output, nothing to build with |
| fx / jnv / ijq | Interactive jq of a kind | Either a viewer or a query box, not a bench with both; weak at explaining errors |
| sql-cli (own) | SQL over flat JSON | Needs flat data; nested JSON has to be shaped first, which is jq's job |
| SSMS | A work area: object tree, query, results grid side by side | It's for SQL Server |

**jqv's promise:** *see the whole document, try a jq idea in a keystroke, and see
exactly where it went wrong.*

## 2. Principles

1. **Built for the owner's daily use.** Ergonomics decided by use beat theory.
   Downloads are not a goal.
2. **Fast.** Startup and every keystroke must feel instant on any document you'd look at at
   work (up to tens of MB). Measure before optimising, and once something has been measured,
   don't let it regress.
3. **The document is never changed.** Queries, filters and flattening produce *output*;
   the source stays as it was loaded, key order included.
4. **jq in-process.** gojq as a library: no process spawn, and we get the AST, error positions
   and custom functions. A "run with real jq" check is allowed, never required.
5. **Keyboard first, vim-shaped.** Every action has a key. The mouse is optional.
6. **Pretty is a feature.** Colour, alignment and calm chrome all matter; a tool you enjoy
   looking at is a tool you open.
7. **Portable.** Windows Terminal (pwsh) first, Linux and macOS terminals always. No X, no browser.
8. **Teach jq.** Errors say what was wrong *and* what to try. Recipes and the AST view exist to
   build understanding, not to hide jq.

## 3. Architecture

```
cmd/jqv            flags, input (file / stdin), --print, starts the TUI
internal/doc       ordered JSON tree: Node{Kind, Key, Index, Raw, Children, Parent}; Path(); Value()
internal/tree      view state: which nodes are open; the flat visible-row list; row labels
internal/tui       bubbletea model (pure Update) + view (lipgloss); the Workspace owns the documents, the
                   program and its runs, panes draw from it (§25); options.go is the :set table
internal/config    config.toml: reads the [set] table, collects problems, never fails
internal/filter    the filter stack: jq layers over an array of records; Lift to one jq program
— planned —
internal/query     gojq wrapper: parse, compile, run with a timeout and cancel; error → position + hint
internal/shape     shape index: every path, the keys and types seen under it (autocomplete, schema view)
internal/table     array-of-objects → columns/rows (output mode, CSV/sql-cli export)
internal/pick      picks and gestures: one form of jq, read back from the text and written again (§26)
internal/recipe    named, parameterised jq snippets from a TOML file
```

**Why our own parser (C-001).** encoding/json and gojq decode objects into Go maps, which have
no order; gojq also *sorts* keys on output. A viewer has to show keys in the order they were
written, so `doc` builds its tree from `json.Decoder` tokens. gojq receives `Node.Value()`.
Query *output* comes out of gojq in sorted-key order. The REPL puts it back (Q-010, §18):
an object the program builds in the order its `{…}` is written, one passed through in the
document's.

**The row list.** `tree` keeps a flat slice of visible rows (node + depth), rebuilt on
expand/collapse. Scrolling, cursor movement and rendering only touch what is on screen, so the
size of the document matters only when rebuilding. If rebuilds ever show up in timings, the
fix is incremental splicing of the slice (C-006), not a different design.

## 4. The work area (target layout)

```
┌─ jqv  orders.json ─────────────────────────────────────────── {4} ┐
│ ▾ {4}                        │ Q  .orders[] | select(.qty > 500)    │
│ │ source: "trd-platform"     │    stage 2/2 · 2 results · 0.3 ms    │
│ │ ▾ orders [3]               ├─ output (tree | table | raw) ────────┤
│ │ │ ▸ [0] {9}                │ ▾ [2]                                │
│ │ │ ▸ [1] {10}               │ │ ▸ [0] {9}                          │
├──────────────────────────────┴──────────────────────────────────────┤
│ .orders[1]                                       NORMAL      6/14   │
└─────────────────────────────────────────────────────────────────────┘
```

Built in this order (see the wishlist milestones): the document tree (M1), then the query pane
and output (M2), then shape and autocomplete (M3).

## 5. Keys

Vim-shaped, inside the TUI only. Chords use a pending first key shown in the status bar.

| Key | Action |
|---|---|
| `j` `k` / arrows | down / up |
| `h` / left | close this container, or go to the parent |
| `l` / right | open this container, or step into it |
| `enter` | on a value: the viewer, the value whole (§36, T-009); on an object or array, toggle |
| space | on a field, pick it (§26); on an object or array, toggle |
| `gg` `G` / home end | top / bottom |
| `ctrl+f` `ctrl+b` / pgdn pgup | page down / up |
| `ctrl+d` `ctrl+u` | half page |
| `[{` `]}` | start / end of the enclosing object (vim's; arrays are skipped, so it climbs by records) |
| `%` | start of a block to its last row and back; opens a closed block; from a scalar, the start of its block |
| `{` `}` | previous / next block at this level, skipping scalars: opens it and puts it at the top of the screen. From a scalar, moves from the block it is in. Blocks left behind stay open |
| `(` `)` | previous / next element of the nearest array around the cursor, from any depth inside the element; opens it and puts it at the top of the screen; stops at the ends. On an array's own row, into its last / first element |
| `ctrl+g` | where am I: row n of m, % through the document, depth |
| `:` | command line: `:123` row, `:set` an option (§13), `:q` |
| `L` | open everything under the cursor (at the root: the whole document) |
| `H` | close everything under the cursor, keep it open as an outline |
| `zo` `zc` | open / close this node and everything under it |
| `zR` `zM` | open / close everything |
| `z1`…`z9` | open the whole document to that depth |
| `y` / `Y` | copy the jq path / the value: a string as its text without quotes (it is pasted into something), anything else as JSON |
| `/` `?` `n` `N` | search forward / back, next / previous (smartcase; `\c` `\C` force). The cursor follows as you type; esc puts everything back |
| `f` | finder: type, and every match is listed under the tree, which follows the selection. `up` `down` `ctrl+j` `ctrl+k` `pgup` `pgdown` move, enter lands, esc goes back |
| `F` | the last search as a finder list, on the match at the cursor |
| `z/` | collapse everything except the paths down to each match |
| `esc` | clear the search highlight |
| `zz` `zt` `zb` | scroll the cursor to the middle / top / bottom |
| `zl` | lock the cursor to the middle row, or unlock (vim's `scrolloff=999`; the ends of the document still stop it). `zt` and `zb` end the lock |
| `F1` | help: every key, from `internal/tui/keys.go`, and the options. Longer than a screen, so it scrolls (`j` `k` `ctrl+d` `ctrl+u` `ctrl+f` `ctrl+b` `g` `G`) and long lines wrap (T-033) |
| `q` | quit |

Planned: a key into the query bar (`i`, since `:` is now vim's command line), `K` to show the AST of the query (as nvim's
LSP hover does). **Keymap as data** (T-005) once there are enough keys to argue about.
Keys must avoid Zellij / tmux / Windows Terminal defaults (same list as hit's DESIGN §14.1).

## 6. Input

- `jqv file.json`, or JSON piped in (`… | jqv`). With piped stdin, keys come from the console
  (`tea.WithInputTTY`).
- One top-level value. **OPEN:** JSON Lines / several concatenated values (C-004).
- `--print` renders the tree as plain text (same labels as the TUI) and exits: for scripts,
  for diffing, and for tests.

## 7. Testing

**Changes must never quietly undo behaviour we've already agreed on.** Every layer is tested from day one;
CI runs it all on Windows and Linux.

| Layer | How | What it proves |
|---|---|---|
| doc unit | table tests | key order, paths and quoting, scalars, errors |
| doc fuzz | `FuzzParse` | never panics; anything accepted means what encoding/json says it means |
| tree golden | `testdata/*.golden`, `-update` to re-bless | expand/collapse/depth produce exactly these rows |
| TUI model | key messages into `Update`, no terminal | each key does what §5 says; cursor follows collapses; scroll keeps cursor visible |
| TUI view | width/height invariants + plain-text golden | nothing overflows at 20/40/120 columns; layout doesn't drift |
| CLI | `run()` with fake stdin/stdout | `--print`, stdin, error messages |
| filter stack | corpus `testdata/filter/cases.toml` over `trades.json`; each case also lifted to one jq program and run through gojq and, if on PATH, real jq | layers keep exactly these records, and mean what jq means |
| lessons | `learn/*.md`: input, `jq` and output blocks; `./scripts/learn.ps1` writes the outputs (§17) | every query gives what the page says, under gojq and real jq |
| query (planned) | corpus `testdata/queries/*.jq` + input + expected output | gojq results and our error hints don't drift |

### 7.1 Regression workflow

1. Something from daily use is wrong.
2. **First a failing test or fixture**: the JSON goes in `testdata/`, the keys or query in a test.
3. Fix, then commit with the wishlist ID.
4. The fixtures only grow, so daily use gradually becomes the test suite.

`./scripts/test.ps1` runs what CI runs: gofmt check, vet, test, a short fuzz pass.

## 8. Tech choices

- **Go**: fast builds, single static binary, trivial cross-compile.
- **TUI**: bubbletea + lipgloss + charmbracelet/x/ansi (width-aware truncation).
- **jq**: `github.com/itchyny/gojq` in-process.
- **Clipboard**: `atotto/clipboard` (native on Windows; xclip/wl-copy on Linux). OSC 52 for
  remote sessions later (T-007).
- **Config** (when needed): TOML, as in hit.

## 9. Finding things (owner's priority, 2026-10-28)

Navigation and finding come before querying. Most of the time the question is "where is it?",
not "compute this".

**The problem with a flat fuzzy filter.** fzf-style filtering treats every row as a line of
text. In a TeamCity project list, typing `elastic` keeps the rows that mention it and wipes
out the projects nested under them, which are what you came for. Typing `orderid` leaves a
column of `orderId: …` lines with nothing to say which order each belongs to. Structure is
the point of JSON, so finding must keep it.

Four tools, from cheapest to richest. Each one is useful without the others.

### 9.1 Search and jump (V-007, T-011)

- `/` forward, `?` back, `n`/`N` repeat, as in vim. Matches keys and scalar values.
- **Smart-case**, as in hit: an all-lower-case query ignores case; any capital makes it exact.
- **Quoted (V-014).** `/"AE"` matches a whole key or string, written the way the tree shows it:
  not TAKE, not `AEX`, and `"2"` is not the number 2. Bare `ad` is inside every `Trade…` on a FIX
  dictionary. While the closing quote is still to come, `"AE` means *starts with*, so incremental
  search has something to follow. Smartcase and `\c` `\C` apply. Only a leading quote is special.
- Landing on a match inside a closed container opens its parents. The status bar shows
  `match 3/17`, and every visible match is highlighted.
- **Incremental (V-013).** The cursor moves as the pattern is typed, from where the prompt
  opened, with the count beside it. Until enter it is only a preview: moving on closes what the
  last look opened (`Tree.Peek` / `Unpeek`), and esc restores the cursor, the scroll, the open
  nodes and the previous search.
- **Cost.** Measured 2026-10-31 (Ryzen 7950X, order-shaped JSON): a walk of the whole document
  is 22 ms at 10 MB and 110 ms at 50 MB. The first character and backspace pay that. A pattern
  that extends the last one filters its hits instead (`Query.Refines`, `find.Filter`), so the
  cost falls with the hit count: 76 ms from `o` to `ol` at 50 MB, the worst case, where nearly
  every record matches, and next to nothing once the pattern is selective. `match n/m` is a
  binary search. Fine for now; if 50 MB feels slow in daily use, the fix is to debounce.
- **Jump labels** (flash.nvim / leap / hop): press the jump key, type one or two characters,
  each visible match gets a one- or two-letter label, press it to land. This only covers
  what is on screen, and gets there in three or four keys.
- Help moves from `?` to `F1` in the same change (T-012).
- **Fold to matches** (`z/`, V-011): after a search, close everything and open only the
  paths down to each match: search `olivia`, press `z/`, and see Olivia and every user with a
  friend called Olivia, everyone else one closed line. Later the matches can come from a jq
  expression instead of text (V-012).

### 9.2 Structure-aware filter (V-008)

A filter hides rows; it never flattens them. For a query `q`, a node is shown when:

1. it matches `q` (key or value), or
2. it is an **ancestor** of a match, so you can see the path down to it, or
3. it is **inside a matching container**, so a matching project keeps its sub-projects.

The same tree widget draws the result, with matches highlighted, so you can open, close, copy
paths and search inside it as usual. Clearing the filter returns to the full tree with the
cursor on the same node.

**OPEN:** whether rule 3 is always on, or a toggle; and whether "dim the rest" is a useful
second mode. Settle both against the real TeamCity fixture.

### 9.3 Finder list (V-009)

Telescope-style: `f`, type a phrase, and get a list of hits, one per line: the path of the
parent, then the row as the tree draws it, so a column of `_name:` lines still says which record
each belongs to. Good for "show me every place this ID appears".

- **Under the tree, full width,** as vim's quickfix window: paths are long, and the tree needs
  its width too. Its height is fixed (two fifths of the body) so the tree does not jump about
  during typing. On a very short terminal the list hides and the tree still follows.
- **The tree follows the selection,** opening the way to each hit and closing it again when the
  selection moves on, so stepping through 20 hits leaves no trail. Enter keeps the last one open.
- **It is the same search as `/`:** same matching, smartcase included, and enter leaves it as
  the last search, so `n` `N` `z/` carry on through it. That also makes it a quickfix list:
  `F` opens the last search, from `/` or `f`, as a list on the match at the cursor. `/` then `F`
  is how to see a search you already ran. Substring, not fuzzy: §9 says why.
- **No cap on hits.** The list draws only what is on screen, so 100,000 hits cost the same to
  show as 20. The cost of many hits is the search itself, and that is the same with a cap.

### 9.4 Knowing where you are, and lifting it (V-010, Q-006, Q-013, Q-014)

Where the cursor is matters more than the exact path:

- **Generalised path.** On `.orders[3].id` the useful path is usually `.orders[].id`, the
  field across every order. The status bar or info panel shows both.
- **Field facts.** For a field inside an array of objects: how many elements have it, how
  many distinct values, a few samples, min/max/sum for numbers. These are computed on demand
  for the cursor's field only, so they are cheap.
- **Lift into a query.** A key puts the generalised path into the query bar (Q-006).
  Selecting several sibling fields (`id`, `symbol`, `qty`) gives
  `.orders[] | {id, symbol, qty}`, shown as a grid (Q-013). On a number, an aggregate
  (`[.orders[].qty] | add`) is shown at once and can be lifted too (Q-014).

The query that comes out is a **starting point**: it's written into the bar to be read and
edited, which is how jq gets learnt.

## 10. The REPL: get close, then edit (direction, 2026-10-28)

Most real work is a handful of operations: pick some fields, filter to a value, flatten
into a grid, maybe sort or count. A typical goal is "the order rows for this order id, as a
grid of id, symbol, qty". Typing that in jq by hand every time is the friction jqv exists
to remove.

- **Verbs, not hand-typing (R-005).** A few one-key operations, each filled from the cursor:
  *pick fields*, *filter where = this*, *sort by*, *group/count*, *flatten*. Each writes
  plain jq into the query bar and appends to what is already there, so verbs chain:
  `.orders[] | select(.id == "ORD-1002") | {id, symbol: .instrument.symbol, qty}`.
- **The output is a grid when it can be** (V-002): an array of flat-ish objects is shown as
  columns by default.
- **Completion knows the document (R-006, Q-007).** Keys valid at this point in the path,
  values seen for a field inside `select(...)`, and verbs listed beside the builtins.
- **jq stays visible.** Nothing is hidden behind a GUI: verbs only write text, and the text
  is what runs. You learn jq by watching what the verbs produce.

Order of work: the navigation layer first (§9.1, §5), then Q-001/Q-002 (the bar and the
engine), then verbs, starting from the cursor (Q-006, Q-013), then completion.

### 10.1 Two modes, and the filter stack first (owner, 2026-11-05)

The REPL has two kinds of work, and they need different results:

1. **Projection**: the data is reshaped. Flatten into a grid, pick fields by navigating to
   them, add aggregates (Q-013, Q-014, V-002, R-005). The output is new data.
2. **Filter**: nothing is reshaped. A **stack of conditions** narrows the document, and the
   result is still the document, shown in the same tree. It's a structural grep for homing
   in on the nodes that matter.

The filter comes first: it's simpler, needs no output pane, and each layer is already a legal
jq `select`.

**Building a layer from the cursor (Q-015).** On `.orders[3].qty`, a key opens a small prompt
pre-filled with the field; type `> 50`. The layer is the generalised path plus the condition,
written as plain jq: `.orders[] | select(.qty > 50)`. The record is the element of the
nearest array around the cursor (as `(` `)` use, T-022); the condition is on the path from
there to the field.

**What is shown.** Each matching record is shown whole, with the path to it from the root.
Non-matching records are hidden, as in the structure-aware filter (§9.2, V-008), so this is
that filter with jq conditions instead of text. Clearing the stack gives the full tree back
with the cursor where it was.

**The stack.** Layers AND together: `qty > 50`, then on `status` add `== "open"`. The stack is
visible, with each layer in jq, and the top layer can be popped. Because every layer is real jq,
the stack can later be lifted whole into the query bar as one `select(... and ...)`.

**Settled (owner, 2026-11-05).** Keep it simple, and keep it jq: this is fragments of jq glued
together, not a language of our own.

- **Show only what is left.** Filtered-out records are hidden; the status bar counts them.
- **You get what you asked for.** `.qty < 50` then `.qty > 50` leaves nothing, with no warning.
- **jq's meaning, exactly.** A layer is a jq condition on one record, and a record stays when it
  says true (not false or null) at least once. Matching strings is jq's own toolkit:
  `== "EUR"` exact, `contains("EU")` substring, `test("^eur"; "i")` regex with flags,
  `startswith` / `endswith`, `length > 20`, `IN("A"; "B")`, `ascii_downcase`.
- **A missing field is null**, so `.instrument.symbol == "EUR"` quietly drops a record with no
  instrument, as wanted.
- **A layer that fails on a record drops it, and is counted** (`3 records failed: cannot
  index string`). jq itself would stop at the first failure; in a grep, a record the condition
  can't apply to is simply not a match. `?` and `//` are jq's way to say so explicitly, and the
  corpus shows both. Note `//` does **not** catch errors, in jq or gojq: `.a.b? // ""` does.
- **A single `=` is refused**, with the `==` form suggested: in jq it assigns, the result is a
  record, which is true, so every record would pass.
- **One array of records per stack**, chosen by the first layer. Later layers are relative to
  the same record, nested objects included (`.instrument.symbol`); for a nested array use
  jq's `any(.parties[]?; .role == "seller")`.
- **Clear all** in one key brings everything back. **`:w! file.json`** writes what is left (V-016).
- **Every stack is one jq program** (`filter.Lift`): `.trades |= map(select(any((L1)?; .)) | …)`,
  the whole document with only the kept records. The corpus runs every case both ways, through
  gojq and real jq, so the stack never means anything jq wouldn't.

**The corpus** is `testdata/filter/`: `trades.json`, built with a trap per record (no instrument,
lower case, a string where an object should be, a qty that is a string), and `cases.toml`:
layers in, the ids kept and the failures counted out, with a line on why. New cases come from
daily use, as fixtures do (§7.1).

**Later: an IDE for jq.** Most stacks will be one or two simple conditions. The same bench can
grow into writing longer queries with completion and help (Q-007, Q-008, R-006), still plain jq.

## 11. Size: knowing our limits (2026-10-29)

jqv must never do what Notepad++ does with a file you didn't check first: eat memory until it
falls over. It knows its own limit and says so before it gets into trouble.

**Measured** (order-shaped JSON, our parser, 2026-10-29):

| Input | Parse | Nodes | Memory |
|---|---|---|---|
| 10 MB | 0.1 s | 0.8 M | 77 MB |
| 50 MB | 0.6 s | 4 M | 350 MB |
| 200 MB | 2.2 s | 16 M | 1.4 GB |

About 11 ms and 7 MB of memory per MB of JSON. Queries will add more (gojq needs `Value()`,
another copy).

**The rule (C-010, done).** A document is loaded whole, up to `--max-size` (default 100 MB, so
about 1 s and 700 MB). A file over the limit is refused before reading a byte; piped input
stops at the limit. Either way the message gives the size, the limit, and what to do. The
full-featured tree stays simple because it never has to cope with a document it can't hold.

**Big files are usually many small documents.** The real large cases are logs: one JSON message
per line, gigabytes in total, as with FlexTrade's drop-copy feed of gRPC messages logged as
JSON. Each message is small; the problem is finding the few you want. So the answer for big
input is not a lazy tree over one giant value but a **lines mode** (C-011):

- Scan once and index the byte offset of each line (fast, little memory).
- Run jq over each line as a stream, never holding the whole file. Matching lines become a
  normal in-memory document (an array), with the whole tree available again.
- Show the first N lines straight away as a preview while the scan runs.

**Following a tree of ids (R-007).** In that feed, a child order names its parent but not the
root, so "every message for this parent order" needs the transitive closure of ids. It is one
streaming pass in jq, since a log has parents before children:

```
jq -c -n --arg root P1 'foreach inputs as $m ({ids: {($root): true}};
    if .ids[$m.orderId] or .ids[$m.parentId // ""] then .ids[$m.orderId] = true | .out = $m
    else .out = null end;
    .out // empty)' feed.jsonl
```

Only the id set is held. This replaced a Python pre-processor plus `grep -E`. In jqv it becomes
a verb: on an id, "follow the tree from here", asking which fields are the id and the parent
(guessed from the shape) and running the pass above.

**One giant value** (a 1 GB single array) is the case we do not chase. OPEN, only if real use
asks: stream the top-level array's elements (`json.Decoder` can) as if they were lines.

## 12. Other formats: translate in, stay JSON (2026-10-29)

jqv is a JSON tool. But the owner's docstore of config is a mix of JSON, YAML and XML, and the
same questions apply to all of it: where is this setting, what's under this node, which
environments differ. So other formats are **translated on load** into the same `doc` tree
(C-012), and from then on nothing knows the difference: tree, search, `z/`, copy path,
queries.

- **One-way.** We read YAML and XML; we never write them back. Output is JSON.
- **Key order kept.** The translators build `doc.Node`s directly (YAML through yaml.v3's node
  tree, XML through `encoding/xml` tokens), so they keep document order, as the JSON parser does.
- **XML has no single right answer.** Attributes, text beside child elements, and repeated
  elements (one `<add>` is an object, two are an array) all need a convention. **OPEN:** follow
  an existing tool's mapping, most likely yq's, so a query written for one works in the other.
  Document the mapping with fixtures, one per awkward case.
- **Say what happened.** The header shows the source format, and a path copied from a
  translated document is a path in the *JSON*, not an XPath.
- Note: .NET's `appsettings.json` is already JSON. The XML is `web.config` / `app.config`,
  `.csproj` and friends.

**A conversion pipeline, not a second tool** (owner, 2026-11-07). jqv stays a JSON tool:
each translator is a front door into the one tree, and `--print-json` (C-015) is the back door
out, so a YAML file can go on into plain jq or sql-cli. Once a format is in, everything works
on it unchanged, including the REPL: `jqv repl manual.yml` runs jq on jq's own manual.

**YAML (C-013, done 2026-11-07).** yaml.v3's node tree is walked into `doc.Node`s
(`doc.ParseYAML`); fixtures in `testdata/yaml/`, one per awkward case, with the JSON each gives.

- Picked by extension (`.yml`, `.yaml`); stdin is JSON. Content sniffing waits for C-012.
- YAML 1.2 types, as yaml.v3 resolves them: `3` a number, `true` a boolean, `~` and an
  empty value null, `yes` a **string**. `0x1F`, `0o17` and `1_000` become JSON numbers;
  decimal numbers keep their digits, so big integers keep their precision.
- What JSON can't hold stays a string as written: timestamps (`2026-11-07`), `.inf`, `.nan`.
- Anchors and aliases are expanded; merge keys (`<<: *base`, or a list) put the merged keys
  where the `<<` stands, less those the mapping sets itself. Expansion is capped (20M values)
  against alias bombs.
- Several documents (`---`) become an array; empty ones, as after a trailing `---`, are
  left out.
- Keys are strings: `1:` is `"1"`. A list or mapping as a key is an error.
- The title says it: `ci.yml · yaml→json`.

## 13. Options and config (agreed 2026-11-05)

Some behaviour is a matter of taste that should survive a restart: row numbers on, compact
rows on. vim settles this with one idea, used here too: **an option is a `:set` name, and the
config file is a list of `:set`s.** There is one table of options, so anything in the config
can be changed for the session with `:set`, and anything `:set` can change can go in the config.

**The table (T-025).** `internal/tui/options.go` lists each option once: long name, short
alias, type (bool or int), default, one line of help. `:set` grows to vim's forms over it:
`nu`, `nonu`, `nu!`, `compactwidth=60`, `nu?` (show the value), and `:set` alone (what differs
from the defaults). F1 lists the options from the same table, as it lists keys.

**The file (C-016).** `config.toml` in the user config directory, as hit does:
`%APPDATA%\jqv\config.toml` on Windows, `~/.config/jqv/config.toml` elsewhere
(`os.UserConfigDir`). `JQV_CONFIG` points somewhere else, which is how tests stay away from the
real file. A missing file is not a problem: most people have none.

```toml
[set]
number       = true
compact      = true   # small objects of scalars on one row (§14)
compactwidth = 60
```

- Keys are the long names; the short aliases are for typing, not for files.
- **A bad config never stops jqv**, as in hit: an unknown option or wrong type is skipped and
  reported on the status line at start-up (`config: unknown option "numbr"`), and the rest
  is used. A typo that silently did nothing would look like a setting that doesn't work.
- Order of precedence: defaults, then the file, then `:set` during the session. `:set` is
  never written back; the file is edited by hand, as a vimrc is.
- `[repl]` is the REPL's (§18): `pipe = "bat -l json"`, what a bare `:!` runs; `lines = 60`,
  where a line's output is cut (0 shows all). The REPL reports
  its problems under its banner and leaves `[set]` to the viewer.
- Later tables, not now: a theme (T-008), the TUI's keys (T-005).
- **`[keys]`, the REPL's (T-005, built 2026-11-19):** assist's keys are defaults
  (`assist.Defaults`: F1 help, F2 `:!`, F3, F5, F8, ctrl+up/down, ctrl+]) and `[keys]` goes
  over them. A value is an action by name (assist's or the editor's: `"layout"`,
  `"kill-to-end"`), a command line run as if typed and the line being typed kept (`":pp"`,
  so F2 is just `f2 = ":!"`), or `""` to take a key away. Key names are Bubble Tea's
  (`f6`, `ctrl+o`, `alt+x`, `shift+up`), checked, so a typo is a problem at start-up, not a
  key that silently does nothing; enter and ctrl+c can't be rebound (the ways to run and to
  get out). A config's binding wins over a default without comment: preferences are the
  point. The starting config lists the defaults commented out (a test holds it to
  `Defaults`). In the REPL, `:keys` lists every key and what it does now, and `:keys show`
  turns `--show-keys` on and off without a restart, to find a key's name or see what a
  terminal sends (the line editor answers both, not the session). The `:help` key list is
  still the defaults' (OPEN: written from the bindings).
- **A new machine (C-017, 2026-11-19):** `jqv config init` writes a starting config, the
  owner's settings with the other options commented out at their defaults
  (`internal/config/template.toml`, embedded). A config already there is never replaced
  silently: init refuses, and `--force` copies it to `config.toml.bak` (`.bak.1`, … when
  taken) before writing. `jqv config` alone prints the path and any problems in the file.

**Built (2026-11-05):** `number`/`nu`, `relativenumber`/`rnu`, `scrolllock` (the same switch
as `zl`) and `depth` (how far the document opens at the start; `:set depth=3` reopens it, as
`z3` does). `compact` and `compactwidth` arrive with V-015. Others join when something earns one.

- `:set nonu` also turns off `rnu`, so it always clears the gutter. That was agreed with T-014
  and is kept, though vim leaves `rnu` on.
- `-d` on the command line beats the config's `depth`.
- `--print` does not read the config, so its output doesn't depend on whose machine it runs on.
- F1 lists the options and the path the config is read from.

## 14. Compact rows (V-015, agreed 2026-11-05)

The FIX dictionary is mostly arrays of tiny objects: `{"_name": "BeginString", "_required": "Y"}`
costs three rows when open and says nothing when closed (`{2}`). A compact row shows it whole:

```
▾ field [27]
│ ▸ [0] {_name: "BeginString", _required: "Y"}
│ ▸ [1] {_name: "BodyLength", _required: "Y"}
```

**A compact row is just a closed container with its contents shown inline.** Nothing new in the
tree's state: open and closed work as now, and only the way a closed row is drawn changes.

- **Small** means: every child is a scalar, and the inline text fits in `compactwidth`
  characters (default 60). A fixed width rather than the terminal's, so the same rows are
  compact whatever the window size, and tests can pin them. A row wider than the screen is cut
  with `…` as any row is.
- **Arrays count too**: `tags: ["a", "b"]`.
- **With `compact` on**, the bulk opens (`zR`, `zo`, `L`, `z1`–`z9`) leave small containers
  closed, so they show inline. Off, they open as today, and closed rows show `{2}`.
- **Expand one** with `l` / enter as usual (it opens to rows), and close it back with `h`.
  That's the "lift it out for a moment" case, with no new keys.
- **Toggle a whole region**: `zi` on a node flips every small container under it between
  inline and open; at the root, the whole document. (vim's `zi` toggles folding as a whole.)
  `:set compact` / `nocompact` does the same for everything and sets the mode for bulk opens.
- **Search** opens a compact row to land on the field inside it, as it opens any closed
  parent. (Rejected: highlighting the match inside the inline row and landing on the row.)
- A closed **large** container stays `{27}`. Previewing those too (`{id: "ORD-1001", …}`) is
  V-006, a separate choice made later by use.

## 15. Where this is going: a pipeline bench (owner, 2026-11-05)

Many iterations from now, jqv is an IDE for jq pipelines. The model is SQL written as a chain of
`WITH a AS (…), b AS (SELECT … FROM a WHERE …)`: a pipeline of small intermediate tables, each
built from the ones before, with the final result at the end and **any stage open to look at**.
The purist's objection (it's inefficient) rarely matters in practice; what matters is that
each piece can be seen, trusted and reused.

How you would work:

1. **Build a stage from fragments**: a filter stack (§10.1), a projection (Q-013), a verb
   (R-005), with the result in front of you as you go.
2. **Lock it in** when you're happy: it becomes a **named stage**, saved as a recipe.
3. **Glue stages together** into a pipeline, and move around it: run up to any stage, see its
   output, change one stage and watch everything after it follow (Q-004).
4. **Reuse**: a saved stage is a component for the next pipeline, with grammar help,
   completion and suggested recipes as you write (Q-005, Q-007, Q-008, R-006).

**It stays plain jq.** jq already has every piece this needs:

| The idea | jq |
|---|---|
| a named stage (a CTE) | `def open_eur: .trades \|= map(select(…));` |
| the pipeline | `open_eur \| by_account \| totals` |
| a value kept for later stages | `. as $all \| …` |
| a library of saved stages | a module: `import "jqv/trading" as t;` then `t::open_eur` |

So a recipe is a `def` in a module file, a pipeline is a jq program, and anything jqv saves runs
with plain jq outside it. jqv's job is the understanding: knowing where the stages are, what each
one gives, and how they fit together. It does not invent a language.

Each step on the way should be useful on its own, which is why the filter stack comes first.
The wishlist items on this path: Q-015 → Q-004 → Q-016 → R-008, with Q-005/Q-007/Q-008/R-006
for the help.

## 16. The expression reader (proposal, 2026-11-05)

The REPL starts small: **the value under the cursor is `.`**, and you write jq against it and
see the answer as you type. On `"  hello  "`, `trim` shows `"hello"`, `trim | length` shows
`5`, and `.[:5]` shows `"  hel"`, which makes it obvious that the trim should have come first.
Everything later (filter layers, projections, stages) is this same line with more context.
It's also how jqv teaches jq: you try a function on a real value and see what it does.

**First use: filtering.** The first job of the reader is building filter layers (§10.1): all the
ways to isolate records. So the first catalogue is the functions that **test** a value (give
true or false) and the ones that **shape** a value so it can be tested.

| On a | Tests | Shapers to test after |
|---|---|---|
| string | `== "x"`, `contains`, `test(re; flags)`, `startswith`, `endswith`, `IN(…)` | `trim`, `ascii_downcase`, `length`, `.[:3]`, `split(",")`, `tonumber` |
| number | `> 50`, `>= 50`, `== 50`, `IN(…)` | `floor`, `fabs`, `tostring` |
| array | `length > 0`, `any(.[]; …)`, `all(.[]; …)`, `index(x)`, `contains([x])` | `length`, `first`, `last`, `map(…)`, `sort` |
| object | `has("k")`, `.k == …` | `keys`, `length`, `to_entries` |
| null / missing | `== null`, `!= null` | `// "default"`, `?` |

**Completion by example, not by inference.** To know what fits after `trim |`, jqv doesn't
work out types from a grammar: it runs the expression up to the `|` on the real value, sees a
string came out, and offers string functions. The answer is always right for this document,
and it costs one evaluation of a short expression on one value. In a filter layer, it runs on
a sample of records instead of one, and offers what fits the types that actually came out.

**The catalogue is data** (Q-008): per function, the input kinds, what it gives, a one-line
explanation, and an example with its result. Names and arity are checked against gojq's own
`builtins`, and every example is run through gojq and real jq in a test, as the filter corpus
is, so the help never lies and the jq/gojq differences show up. The help panel shows each
example **applied to the value under the cursor**: `trim → "hello"`, not just what `trim`
does in general.

**Errors teach** (§2, principle 8): `trim` on a number fails with jq's message plus a hint
(`tostring | trim`); an empty result says which step stopped producing values.

**In a filter layer** the reader has a record around it: the line starts at the field, as
`.instrument.symbol | `, with the caret after it. As you type it shows the result on this record,
plus `kept 12 of 40` across all of them. The jq program the whole stack makes (`filter.Lift`) is
shown under it, so you see real jq as you learn.

**Order of work**, each step useful on its own:

1. **The reader on the cursor** (Q-017): a key opens a line where `.` is the cursor's value;
   the result shows as you type; esc leaves. Proposed key `!`, after vim's "filter this
   through".
2. **The catalogue** (Q-008) for strings and numbers, tests and shapers first, with its
   checked examples.
3. **Completion by example** (Q-018): after `|`, a list of what fits, with each item applied to
   the current value.
4. **Filter layers** (Q-015 TUI): the reader with a record and a kept count, pushed onto the
   stack with enter.

**OPEN:** whether `!` suits the reader; how many records to sample when completing in a
filter layer.

## 17. Lessons: jq worked out on the page (Q-019, 2026-11-06)

The owner wants to learn jq properly while building the reader (§16), and to know exactly what
it should do before building it. Rather than Jupyter (a Python kernel, notebooks that diff
badly, and nothing on a work machine without a laptop), the lessons are **markdown in `learn/`,
checked by `go test`**: an input block, a `jq` block, and the output block jq gives. They read
on GitHub like a notebook, and the test runs every query through gojq and, if on the PATH, real
jq, so a page never drifts from what jq does. It's the filter corpus's idea (§10.1) in a form
you can read.

- `./scripts/learn.ps1` writes each query's output in under it (from real jq when present, so
  key order is jq's). `-Check` doesn't write: it fails where a block says something else, so you
  can write the answer you expect first and see where you were wrong.
- Errors are checked as failing only, since gojq and jq word them differently.
- Each lesson ends with **In jqv**: what the page means for the reader. Questions found there go
  to §16 or §10.1. The first: a filter layer works on one array, but `.[].people[]` reaches
  records spread over several (lesson 3).
- `examples/jq` (R-007) stays as it is: whole real-world programs, one directory each. Lessons
  are short steps with prose around them.
- Later the lessons can feed the catalogue (Q-008), and jqv could open one with its input
  loaded (`jqv learn/02-strings.md`), but neither is built.

## 18. The scratchpad REPL on the command line (Q-020, owner 2026-11-07)

The reader (§16) and the bench (§15) need an engine before they need a screen. `jqv repl
file.json` is that engine's first front end: a plain line REPL in the terminal, used daily
to find out what the reader should do. The TUI's reader (Q-017) is its second front end, over
the same package (`internal/bench`), so nothing here is thrown away.

**Scratch by default: hack, push, hack.** A line is jq run against the current `.`, and its
outputs are printed. Nothing is kept: try `.[1:]`, `.[1:][]`, `.[1:][].people[0]`, fire and
forget. When a line is right, `:push` makes it a **stage**, and from then on `.` is what the
stages give. `:pop` takes the last one back. The stages joined with `|` are one jq program
(`:program` prints it), so what you built runs in plain jq.

```
. ❯ .[1:]
[{"team":"beta",...}]
. ❯ :push
.[1:] ❯ .[].people[0].name
"Cat"
```

- **jq's meaning, exactly.** A line runs as `stages | line` on the whole document, so a stage
  with several outputs feeds each to the line, as `|` does in jq.
- **Values with no input just work.** `[range(1; 11)]` ignores `.`, so there is no `-n` mode.
- **`$root`** is always the whole document, whatever the stages: `.[] | select(.id == $root.x)`.
  `:program` starts with `. as $root |` when a stage uses it, so it still runs in plain jq.
- **`$_`** is the last line's result (an array when it gave several), for scratch work like
  `$_ | length`. A stage can't use it, since it changes with every line.
- **Bounded.** A line runs with a timeout (5 s), and only the first 50 outputs are printed, with
  the count of the rest, so `range(1e9)` or `repeat(1)` can't hang the session.
  What a line shows also stops after 60 lines (Q-039, `[repl] lines`, 0 for all), with
  `… N more lines (M in all): :pp shows it all, :! pages it`, so `.` on a big document doesn't
  scroll 26,000 lines past. Only the display is cut: `$_`, `:pp`, `:!` and `:wq` see the whole
  value, and `:pp` is the way to ask for all of it. 60 so the 50 one-line outputs above fit.
- **Errors teach** (§16): jq's message plus a hint where a common mistake is behind it, such as
  a field asked of an array ("after a slice, add `[]`", lesson 4). A parse error points at the
  place with `^`, and says what's behind it when the line shows it: `. age` is `.` and then
  a stray word, so the hint is "a field is .age, with no space after the dot". `sub("\(.*"; "")` meant a
  literal paren, but `\(` in a string starts an interpolation, so the hint says to write `\\(`.
  `[range(6)] as $i | map(. + 2)` fails on the document, because `as` names a value and
  leaves `.` as it was; when a line with `X as $v | body` fails (and the body doesn't start
  from `$v`), the hint says so with the line's own X and body rewritten:
  `[range(6)] | map(. + 2)`, `$v` in the body becoming `.`. A line that gives only nulls says so and lists the keys of `.` (the first
  20 and the count, Q-042), since a misspelt field (`.nam`) is null in jq, not an error.
  With stages pushed, a line that fails or gives only nulls but works on `$root` was written
  for the whole document: the hint says what `.` is now and gives `$root | line`, or `:pop`
  (Q-041), instead of "check the spelling".
- Output is compact when it fits on a line of 100, pretty otherwise.
- **Key order** (Q-010, owner 2026-11-21): gojq's maps forget the order and it prints keys
  sorted, so `{name, is: .id, did: .department.id}` came out `did, is, name`. jq keeps
  insertion order, so the REPL now prints keys in the order they were written, which is
  what jq would print too. An object whose key set matches an object literal in the program
  (`{…}`, the loaded program's included) takes that literal's order. Otherwise one whose key
  set matches an object in the document takes the document's order. Anything else (a
  `del`, objects added together) goes by where each key first appears, the program's keys
  before the document's, and any key in neither sorted at the end. It is a guess from key
  sets, not jq's own tracking, so `with_entries` or `to_entries | from_entries` can come out
  differently from jq; `:sortkeys` (or `[repl] sort_keys = true`) turns it off and prints
  keys sorted, as `jq -S` does, and then `:wq` and `:ps` hand back `jq -S`. On by default:
  the program's order is what the owner expects to see, and it matches what real jq prints
  for the line `:wq` hands back. Output, `:pp`, `:r`, `:!` and `:try` all use it.
- On a terminal the line is jqv's own editor (below). Piped lines, and `jqv repl --plain`,
  are read whole after enter, with the console's own editing.

**Commands** start with `:` (a line of jq never does): `:push [expr]` (`:p`), `:pop`,
`:reset` (drop every stage), `:stages`, `:program`, `:tree [expr]`, `:pp [expr]`, `:r [expr]`, `:raw`, `:sortkeys`, `:table [expr]`, `:! cmd`,
`:scope [expr]` (§22), `:cls` (`:clear`), `:help [name]`, `:try N [.]`, `:wq [expr]` (`:x`), `:q`.

- **`:table [expr]`** (`:tb`, Q-056, done 2026-11-22): the last result (or expr's) as an
  aligned table, drawn by `internal/table`, which the TUI's output pane takes up later
  (V-002, §25 step 2). Rows are a stream of objects, or the elements of one array of them;
  anything else says which row isn't an object and suggests `.[] | {a, b}`. Columns are the
  keys in the order they were written (Q-010), a key a row lacks is blank, `null` says null,
  nested values show as `{3 keys}` and `[5]`, and a column of numbers is right-aligned. Too
  wide for the terminal, the widest columns give way one at a time, cut with …; rows stop at
  `[repl] lines` with `… n more rows (m in all)`. Drawn by the REPL rather than handed to
  `@tsv`, so it lines up and can be tweaked; `:ps` is the way to a table in pwsh.
- **`:psq [then]`** (Q-063, owner 2026-11-22) is `:ps` and then quit: the same pwsh
  command, printed and copied, and written to `--emit`'s file as `:wq`'s is, so the README's
  `jqr` function puts it in history: quit, press up, run. Like `:wq` it refuses with unsaved
  changes, and stays when there is nothing to hand over. Not `:!psw`: `:!` pipes to a program.
- **`:wq`** (Q-030, done 2026-11-08) quits and hands back what was built: the stages, then
  the last line run since the last `:push` (what `:push` would add) or the expr given, as a
  shell command, `jq '.[] | .people[] | .name' people.json`. Quoted for pwsh on Windows and
  sh elsewhere; a YAML file is `jqv --print-json ci.yml | jq '…'`. It is printed, copied to
  the clipboard when the lines are typed, and with `--emit FILE` written there too. A
  program can't type into its shell's prompt, so the README has a pwsh function that runs
  the REPL with `--emit` and puts the command in PSReadLine's history: quit, press up, run.
  A line that uses `$_` or doesn't parse isn't handed back; the session stays.

- **`:tree`** (Q-005, with Q-004's "output after each piece"): gojq's parse tree, laid out
  with what each step gives on the document. `.[].people[]` is one term with three steps
  (`.[]`, `.people`, `[]`); `a | b` is parts, each run with the parts before it. The first step
  that fails shows the error and its hint, and the steps after it say `not reached`, so the
  tree says where a query breaks. A binding (`. as $x | …`) stays whole. Later: open
  `select(…)`, `map(…)` and operators to show their insides.
- **`:structure [N] [expr]`** (`:st`, Q-040): the shape of `.`, or of expr's outputs, as an
  outline (§21). `N` limits the depth.
- **Output.** Compact when it fits, as before. `:pp` prints the last result (or an
  expression's) as jq does, indented. `:! cmd args` pipes it, indented, into a program:
  `:! bat -l json`, `:! clip`. The command is split on spaces, with no shell, and runs only on
  `:!`, never as you type.
- **Raw** (Q-058, 2026-11-21): `:raw` toggles (or `:raw on`, `:raw off`) printing a string
  result as it is, as `jq -r` does, so `@csv`, `@tsv` and built-up text can be pasted rather
  than unescaped by hand; the prompt says `[raw]` while it is on. `:r [expr]` is the last
  result (or expr's) raw once, as `:pp` is pretty once. Anything not a string is still JSON.
  With raw on, `:wq` hands back `jq -r …` so the shell prints what the REPL showed; `:ps`
  stays `jq -c`, since ConvertFrom-Json needs JSON.
- **`:! ` with no command** runs config.toml's `[repl] pipe` (§13), so the program you always
  reach for (`bat -l json`) is one keystroke: `:!`. A command given still wins (`:! clip`).
- **`:cls`** clears the screen; the stages, `$_` and the console's history stay. (`:clear`
  used to drop the stages; that is `:reset` now, since everyone expects `clear` to clear.)

- **`:help name`** (Q-021, done 2026-11-07) is jq's own manual: `internal/catalog` embeds
  `manual.yml` from jqlang/jq at tag jq-1.8.2 (CC BY 3.0, `internal/catalog/NOTICE`) and
  parses it on the first `:help`. To move to a new jq, replace the file and run the tests.
  - A name is what a title's code spans say: `map(f)` is `map`, and operators as written
    (`:help |`, `:help ?//`, `:help +=`). A title or section works too (`:help math`). Anything
    else is searched for in titles and text, and the hits are listed with what to type.
    `:help jq` lists every section with its names; `:help functions` lists every function.
  - Entries whose titles name nothing (Math, Dates, Convert to/from JSON, SQL-Style
    Operators, Format strings) answer to the names their text puts in backticks and gojq
    defines: `:help sin`, `:help strftime`, `:help tojson`, `:help INDEX`, and `:help @csv`.
  - **jqv's notes** (Q-044, owner 2026-11-12): the manual lists the math functions with no
    examples, so `:help remainder` only found the Math section, and nothing pointed to `%`.
    `internal/catalog/jqv.yml` holds jqv's own entries in the manual's YAML shape, parsed
    after it, so a function they cover gets their entry (`:help pow`, `:help remainder`,
    `:help modf`), and one the manual has keeps its own first (`:help floor` gives the
    manual's, then the notes'). Entries can carry `aliases`, words they are found by that
    aren't jq names and are never offered by Tab (`:help modulo`, `:help sum`). The examples
    run in the same tests as the manual's, under gojq and real jq. The section is titled
    "(jqv's notes)", and `:try` says "as jqv's notes say", so nothing passes as jq's text.
  - **A call with the wrong number of arguments** (Q-043) gets a hint from gojq's
    `builtins` and the titles' forms: `remainder takes 2 arguments, not 1: remainder(x; y).
    It ignores what comes in; to use it, pass . as an argument: remainder(.; 10)`. One that
    works on `.` says to pipe: `sqrt(16)` → `16 | sqrt`. A name gojq doesn't define gets no
    hint yet (spelling suggestions later); nor does a def of the line's own.
  - The entry's text is shown as the manual has it, then its examples numbered:
    `[1] trim, ltrim, rtrim  on " abc "  →  "abc", "abc ", " abc"`.
  - **`:try N`** runs example N on its own input and says whether it gave what the manual
    says. **`:try N .`** runs it as a line on the current `.` instead. Either way it is then
    the last line, so `:push` keeps it: read, try on your data, keep.
  - **It can't lie.** The test runs all 250 examples under gojq and real jq (on the PATH, or
    `$JQ`). Real jq 1.8.2 agrees with every one. gojq differs on 8 (`have_decnum`,
    `$__loc__`, regex flags `x` and `n`, `match`'s array form), listed in `catalog.Differs`
    with why, and shown under the example. Functions the manual has and gojq lacks
    (`keys_unsorted`, `input_filename`, `stderr`, …) are in `catalog.NotInGojq`, shown on
    the entry. Both lists are checked both ways, so a gojq upgrade that closes one shows up.
  - The manual is also just a document: `jqv repl internal/catalog/manual.yml` (§12) runs jq
    on it, and `[.sections[].entries[]?.examples[]?] | length` is 250.

**Tab completion (Q-036, proposal, owner 2026-11-10).** The catalogue behind `:help` already
knows every name jq has, so it's the first source for completion. Tab completes the word
before the cursor; it starts in `:help` and grows into the jq line itself.

- **Where.** `:help comb<Tab>` → `:help combinations`. On a line of jq, `sel<Tab>` →
  `select(`. The lexer (§19) says what the word is, so nothing is offered inside a string or
  a comment, and `.sel<Tab>` (a field) is left for keys (Q-007, R-006).
- **One match** completes. A function that takes arguments gets its `(`, with the cursor
  inside; one that doesn't (`length`, `keys`) doesn't.
- **Several matches** cycle, as PowerShell's Tab does on Windows (PSReadLine
  `TabCompleteNext`), which the owner uses daily: each Tab puts the next candidate in place,
  `shift+tab` goes back, and esc puts back what was typed. The candidates show under the line
  (`3 of 5: combinations · combinations(n) · …`).
- **A hint as it lands**: the signature from the manual's title and the first line of its
  text, on the line under the editor (`combinations, combinations(n): all combinations of the
  arrays' elements`). F1 on the word still opens the whole entry.
- **What's offered, in order of building:** `:` commands and `:help` names; jq's functions
  and keywords (`if`, `reduce`, `as`, `def`, `try`, …) from the catalogue and gojq's builtins;
  then keys at this point in the document (Q-007, R-006); then functions that fit what the line
  so far gives (Q-018); then recipes (R-009), which insert a skeleton:
  `red<Tab>` offers `reduce` and `reduce .[] as $x (0; . + $x)`.
- **Tested as the rest is:** a completer is a pure function of the line and the cursor,
  giving the candidates; the editor's handler is driven with key messages, no terminal.

**OPEN:** whether Tab on an empty line does anything (list the commands?); how many candidates
show under the line before it says `… and 12 more`.

**First step done (2026-11-11).** The editor has a `Completer`: the line and cursor in, a
span to replace and `Candidate`s out (an insert, how it's listed, a hint, and how far back
from its end the cursor lands, for skeletons later). The editor does the cycling and knows no
jq: Tab puts the next candidate in place, shift+tab the one before, esc puts back what was
typed, and any other key keeps the one shown. A single candidate goes straight in, with its
hint under the line until the next key. While cycling, the candidates show under the line,
the one in place reversed, as many as fit the width around it (`… 12 more`), then its hint,
dim. `assist.Complete` offers:
- `:` commands, read from `:help`'s own text, so the two can't drift apart;
- after `:help`, the catalogue's names and sections, any case;
- on a jq line, or in the argument of `:push`, `:pp`, `:tree`, `:lex` and `:fmt`: gojq's
  functions (`sel` → `select(`, `len` → `length`; a function gets its `(` when it can't be
  called bare), keywords, the defs written in the line (`def older(n): …; old` → `older(`),
  and `$ENV`, `$root`, `$_` and the line's own `$variables`. The exact name comes first,
  then alphabetical order. The hint is the manual's title and the first sentence of its
  text. Inside a string, a comment, a `.field` or a module's `a::b`, nothing is offered.

Answers to the OPEN questions, for now: Tab on an empty line or after a space offers nothing,
and the list is as wide as the terminal. The context's defs (§20, Q-037) are the next source,
and keys from what `.` is at the cursor (§22, Q-007) the one after.

**The line editor (Q-025, core done 2026-11-08).** jqv reads the input line itself (inline
Bubble Tea: output scrolls above as before, the line at the bottom is ours), which is what
every key below needs. Piped scripts keep the plain line reader, so the session goldens
don't change, and `--plain` keeps it on a terminal too. The same editor is the TUI's reader
(Q-017).

- **Done: the core** (`internal/editor`, no jq in it): a `Buffer` (runes and a cursor),
  `History` (up/down, no blanks or repeats, the line being typed kept while walking), a
  `Keymap` from Bubble Tea key names to actions, and a `Model` that is a Bubble Tea model.
  `Reader.ReadLine` runs one inline program per line, so output printed between lines
  scrolls as it did. A finished line's view ends in a newline, because Bubble Tea clears
  the line it leaves the cursor on.
- **Keys now**: history on up/down; `ctrl+a`/`ctrl+e`, `home`/`end`; `ctrl+left`/
  `ctrl+right` by word (PSReadLine's; `alt+b`/`alt+f` would hit Zellij's floating panes);
  `ctrl+w`, `ctrl+k`, `ctrl+u`, `ctrl+delete` cut, `ctrl+y` puts the cut back; `esc` empties
  the line, `ctrl+c` abandons it (`^C`, a new prompt, not quit), `ctrl+d` on an empty line
  quits; `ctrl+l` clears; a paste keeps its line breaks (Q-026, §23).
  A word, for moves and cuts, is letters, digits and `_`: `ctrl+w` after `.people[].name`
  leaves `.people[].`.
- **Hosts plug in by action**: a host binds a key to an action of its own and gives a
  `Handler`, which gets the line and the cursor and returns text to print above; the line
  stays. The REPL binds `F1` to `:help` on the word under the cursor (`editor.WordAt` with
  jq's word: letters, digits, `_`, `@`, `$`, so `@csv` and `$ENV` work), or `:help` on none.
  The examples it lists are then `:try`'s.
- **Or by submitting a line of their own**: a `Submitter` gets the line and cursor and gives
  a line to run instead, for what needs the terminal to itself (a handler prints while the
  editor draws). The editor finishes with that line, shown as what ran, not added to
  history, and the line being typed comes back at the next prompt, cursor and all. The REPL
  binds `F2` to a bare `:!`: the last result into `[repl] pipe` (`bat -l json`).
- **History is kept across sessions** (R-001, 2026-11-08) in a file jqv owns, in hit's
  format with hit's own packages (`github.com/TimelordUK/hit/history`, hit's C-044):
  append-only JSONL at `%LOCALAPPDATA%\jqv\history.jsonl` (`$XDG_STATE_HOME/jqv` or
  `~/.local/state/jqv` elsewhere, `JQV_HISTORY` to move it). `internal/history` adapts it.
  - Every line typed is a `cmd` record (`cmd` the line, `cwd` the document's full path,
    `sh` `"jqv"`, a session id) with its `end` (`exit` 0, or 1 for jq that didn't parse or
    run, and the time taken). Nothing typed is lost, broken lines included.
  - Up-arrow recalls up to 1000 lines: the ones that ran, each once, newest first, this
    document's before the others. A broken line from an earlier session doesn't come back
    on up; the current session's do, as typed, so a mistake can be fixed.
  - Only lines typed into the editor are kept; piped scripts, tests and `--plain` neither
    read nor write it. A history that can't be written is said once, never fatal.
  - Not a per-document file: queries travel between documents (`to_entries`, `paths`), and
    the `cwd` field gives "this document's first" without splitting them. The finished
    pipeline also lands in the shell's own history (and hit's) when `:wq`'s command is run.
  - **Up with text on the line searches** (R-011, owner 2026-11-12, as
    zsh-history-substring-search): only the entries containing it, newest first, each press
    one older; down past the newest gives back what was typed. The note under the line says
    where the walk is, `history 1/4 matching "def"` (`history 3/120` on an empty line, `no
    history matching "zzz"`). Changing a recalled line and pressing up searches again on the
    changed text. Substring rather than PSReadLine's prefix, so `def` finds `… | def`.
    Case-sensitive, as jq is. Later: the match highlighted in the line.
  - Next: `ctrl+r`, a search over it ranked by hit's `search` (match × recency × frequency,
    scoped to this document or all), and `:save name` for the ones worth keeping (R-002);
    the enhanced TUI reads the same file.
- A handler can also move the cursor, which is how stepping (below) works.
- Typed keys never put control characters in the line. On Windows, Bubble Tea sends a
  modifier pressed alone (ctrl, before ctrl+up) as a typed NUL; it went into the line
  unseen and broke stepping (found 2026-11-08, `TestBareModifierTypesNothing`).
- `jqv repl --show-keys` prints each key the editor gets and what it is bound to, quoted
  when unprintable, and any sequence Bubble Tea doesn't know: the way to see what Zellij or
  a terminal actually sends before deciding a key doesn't work there.

**Run to the cursor (Q-029, done 2026-11-08, owner from daily use).** A long line that fails
(`.[].people[] | select(.age > 30) | reduce .[] as $item (0; . + $item)`: cannot add number
and string) is looked at stage by stage without retyping it:

- **`F5`** runs the line up to the cursor and prints it above, `▸` and the program run, then
  its output; the line stays. "Up to the cursor" is the text before it, on to the end of the
  part the cursor is in (the next `|`, `,` or `;` at its level, or the bracket it is in
  closing), with whatever is still open closed: on `select` in `[.[].people[] |
  select(.age > 30) | .age] | add` it runs `[.[].people[] | select(.age > 30)]`. On
  `if … then .b` it adds ` end`; in a string's `\(…)` it closes both.
- **`ctrl+up` / `ctrl+down`** step the cursor back and on to the end of each stage (before
  each `|`, at any depth, and before the bracket that ends a bracketed pipeline) and run
  there. With multi-line entries (Q-026), one stage a line, these are just up and down.
- **`ctrl+]`** (owner 2026-11-15, vim's `%` without its modes) goes to the matching
  bracket: on a bracket, or just after a closer, to its partner; elsewhere, back to the
  opener of the innermost bracket around the cursor, so in a half-typed
  `select(.employee.name | len` it goes to `select(`; from an opener still open, to the
  end, where its closer is due. A string's `\(` and its `)` are a pair. `assist.MatchBracket`.
- It runs as a line does, so `:push` keeps the part run, and `$_` is its result. In `:push`,
  `:pp`, `:tree` and `:lex`, the argument is the jq; other commands say F5 runs jq.
- `jqsyntax` finds this structure itself (gojq's AST has no positions; since Q-031, from its
  own lexer, §19): strings and their
  `\(…)`, comments, brackets, `if`/`end`, `|` but not `|=`, and `as $x |`, which is a
  binding's body and not a stage. A cut that doesn't parse (inside `reduce`'s source) runs
  the bracket around it instead; stops that run nothing new are skipped. Fuzzed for panics;
  stepping along a corpus of real queries must always give gojq something it parses.

- **Keys**, the shell's where there is one, and clear of Zellij/tmux/Windows Terminal (§5):
  `ctrl+l` clears (as bash, zsh and PSReadLine), `ctrl+r` searches history (R-001, persisted),
  `F1` on a word gives its help (PSReadLine's F1 does this for a command). Not `ctrl+h`:
  terminals send it as backspace, and it is Zellij's move mode.
- **Help as you type**: on a name the catalogue has, a dim line under the input,
  `trim, ltrim, rtrim: trims leading and trailing whitespace · F1`. `F1` prints the whole
  `:help` above and keeps the line being typed.
- **Tab expands by example** (R-006, Q-018): `.[].people[].` then tab runs `.[].people[]` on the
  document and offers the keys that actually came out (`name`, `age`); after `|`, the functions
  that fit what came out. The AST (`:tree`) says where the expression stops, so the part
  before the cursor is what's run.
- **Several lines** (Q-026): an unfinished entry (an open bracket, a trailing `|`) goes on
  to the next line, as Python's REPL and pwsh's backtick do; `shift+enter` breaks the line on
  purpose (PSReadLine's AddLine). Enter runs the whole entry; jq doesn't care about the line
  breaks, and history keeps the entry as typed. **OPEN:** a key to join an entry back onto one
  line. `ctrl+m` and `ctrl+j` are enter and newline in a terminal, and `alt+hjkl` are Zellij's
  focus keys, so it may be a command (`:join`), or automatic for `:push` and `:program`.
  **Agreed 2026-11-15 (§23):** enter continues an unfinished entry, shift+enter (or a
  trailing `` ` `` if it doesn't reach us) breaks a line, F8 lays the line out in the editor
  and `:join` puts it back.
- **Colour as you type** (Q-027; the plan is §19). The line is redrawn on every key, so each token can be
  styled. gojq keeps its lexer private and its AST has no positions, so jqv gets a small jq
  tokenizer of its own (strings with `\(…)`, numbers, `.field`, `$var`, keywords, `@format`,
  comments, operators), fuzzed against gojq so the two agree on what parses. Beyond syntax,
  colour can say what jqv knows: a function the catalogue has, a name gojq doesn't define
  (red: `keys_unsorted`), a field that isn't there on the document (by example, as tab
  is), the rest of the line after a parse error underlined, matching brackets. bubbles'
  `textarea` draws its text in one style, and bubbline may or may not take a highlighter:
  check before the spike. It likely tips the choice to a small editor model of our own, on
  Bubble Tea, taking ideas from `textarea`.

**Built in pieces, not one editor (proposal, owner 2026-11-07).** This will take a while to get
right, and the REPL is the place to do it, so the TUI gets it later whole. So the editor is
a core that knows nothing about jq, and everything jq-ish plugs into it:

| Piece | Package (proposed) | Knows |
|---|---|---|
| Core: text, cursor, several lines, history, keymap as data (T-005) | `internal/editor` | keys and text, no jq |
| Tokenizer: the line's structure with positions (started: `UpTo`, `Stops`) | `internal/jqsyntax` | jq's lexical grammar |
| Providers, each a small interface the core calls (started: F1, F5, stepping, as Handlers) | `internal/assist` | jq, the catalogue, the document |
| Front ends: the REPL's inline program, the TUI's reader | `cmd/jqv`, `internal/tui` | the screen |

- **Providers**, each optional, each tested alone:
  - **Highlighter**: tokens to styles (Q-027).
  - **Hinter**: the dim line under the input (`:help`'s first sentence).
  - **Completer**: tab, by example (R-006, Q-018).
  - **Checker**: a live parse error, for the underline.
  - **Expander**: snippets with placeholders, which is how recipes (R-002) come in: `group by X
    and count` inserts `group_by(▮X) | map({key: .[0].▮X, count: length})` and tab moves
    between the placeholders; in the TUI, R-003 fills them from the cursor. Q-028.
  - A provider gets the line, the cursor and a way to run jq on the current `.`
    (`bench.Session`). It never gets the screen.
- The core is a Bubble Tea model (`Update`, `View`), so both front ends host the same thing
  and it is tested as the TUI is: key messages in, model out (§7), no terminal.
- Keys come from a table (T-005), so F1, `ctrl+l`, tab and the rest are bindings to
  actions, and config.toml can change them later.
- **Order**, each step useful alone: the core with history and the plain keys (Q-025); the
  Hinter and F1, since the catalogue exists; the tokenizer and the Highlighter (Q-027); the
  Completer (R-006); the Expander and recipes (Q-028).

Planned: filter layers (Q-015) as `:where`, live results as you type, error hints that point at
`:help` (Q-023), and the help applied to the cursor's value in the TUI (Q-008).

**Tested like the TUI**: `bench.Session` takes lines and gives text, with no terminal.
`internal/bench/testdata/*.session` are typed lines (the first names the input in `testdata/`),
checked against `*.golden` transcripts; `-update` re-blesses. A bug from daily use becomes a
session first (§7.1). Piped into `jqv repl`, a script of lines echoes as a transcript too.

## 19. A lexer first, then colour (Q-031, Q-027, agreed 2026-11-08)

Colour doesn't need a parser; it needs a lexer. `jqsyntax`'s `scan` isn't one yet: it finds
what cutting a pipeline needs (pipes, brackets, `if`/`end`, `\(…)`, `as $x |`) and calls the
rest `other`. Names, numbers, operators, `.field`, `$var` and `@csv` are all `other`; spaces and
comments aren't tokens at all; `def`, `reduce`, `foreach`, `try`, `label`, `import`, `include`,
`and` and `or` aren't seen as keywords; and only `|=` is read as a two-character operator. What
it does have, bracket depth and string nesting, is the hard part, and rainbow brackets come
from it nearly free.

So the next piece is a **total lexer**, built and tested on its own. It's also what tab
expansion (R-006), syntax-error hints (Q-003) and, later, a parser with positions for `def`s,
scripts and the debugger stand on.

| Colour | Needs |
|---|---|
| strings, numbers, comments, `.field`, `$var`, `@format`, keywords, the pipe | the lexer |
| a call versus a field (`select` versus `.select`) | the lexer: a name not after `.`, `$` or `@` |
| builtin versus your `def` versus unknown (red: `keys_unsorted`) | the lexer, gojq's names (`catalog.builtins()`), the `def` names in the text |
| rainbow brackets, a mismatched one in red, the one matching the cursor | the lexer's depth |
| a field that isn't on the document | by example: run `UpTo` on the document, as tab will |

What does need a parser, and isn't part of this: a `$var` used outside its scope, a `def`
called with the wrong number of arguments, jumping to a `def`, and stepping into one in a
debugger. gojq's AST has no positions, so that parser will be ours, built on this lexer.

**Order**, each step useful and tested alone:

1. **`jqsyntax.Lex(text) []Token`** (Q-031). Kinds: space, comment, string (its `\(` and `)`
   edges and escapes as their own tokens), number, field (`.foo`, `."foo"`), `.` and `..`,
   variable, format, keyword, name, pipe, operator, bracket, error. Positions in runes.
   - Properties, fuzzed: the tokens joined give the text back exactly; text gojq parses has
     no error tokens; half-typed text always lexes (an unterminated string runs to the end,
     since the line is always mid-typing).
   - A table of traps: `.end` and `{if: 1}` (a field and a key, not keywords), `$__loc__`,
     `@base64d "…\(x)…"`, `?//`, `//=`, `.[`, `..`, `1e3`, `a::b` module names, and jq 1.7+'s
     comment continued after a backslash (check what gojq does).
   - Before writing it, read gojq's own lexer (`lexer.go`) for the exact rules (name
     characters, number forms), so we match it rather than guess.
   - **Done 2026-11-09** (`lex.go`). We can't call gojq's lexer: it's unexported, drops spaces
     and comments, works in bytes and stops at the first error. So ours copies its rules:
     ASCII names, its keyword list, its number states (`1.` and `.5` are numbers; `1a`, `1e`
     and `1.2.` are errors as far as gojq reads them), `a::b`, and a comment carried on by a
     `\` at the end of its line (gojq does this). What we decided along the way:
     - Each token has a **`Depth`**: the brackets open around it, a string's `\(` counted. A
       bracket and its closer share the depth outside them, so rainbow colour reads Depth.
     - A closer that matches nothing open (`[)]`) is an **Error**, so a mismatch shows up
       without a pass of its own.
     - **Key** is a kind of its own: a name just inside `{` or after its comma (`{if: 1}`,
       `{a}`). gojq lexes `if` there as a keyword, and its parser allows it as a key.
     - `."foo"`: the `.` is a Field and the string follows as string tokens.
     - gojq takes a NUL as the end of the text; we call it an Error, as jq does.
     - Non-ASCII outside a string is an Error per rune (`.café` is `.caf` then `é`), as gojq
       won't read it either.

   **`:lex [expr]`** (Q-034) shows how a line is read: the tokens as TestLex's cases are
   written (`[name:select][bracket:(]…`), then each bracket with its depth, then any Error
   with its position. It takes half-typed lines, since they are what it is for, and a
   misread line can be pasted straight into a test.

   Stepping inside a bracket (Q-033, from daily use) needs one more layer, not a parser: a
   bracket tree over these tokens, telling a collect `[` from a call's `(`, an object `{`
   and an interpolation. Then "in" runs the stage the bracket is in, then its inside as a
   stream (`[A | B]` gives `A | B`; `map(f)` gives `… | .[] | f`), where today every stop
   inside a bracket runs it closed.
2. **`scan` rebuilt on `Lex`**, so there is one tokenizer. `TestUpTo`, `TestStops`,
   `TestStopsParse` and `FuzzUpTo` must stay green unchanged.
   - **Done 2026-11-09.** They did. Checked further by fuzzing the old `scan` against the new
     on text gojq parses (138M cases, both `UpTo` and `Stops`). They differed only where the
     old one misread jq, and those are now test cases: `{if: .a} | .b` (the key read as an
     `if`, so the line had no stops at all), `try ..catch` (`.catch` taken as a field),
     `A::as` (a module's name taken as `as`), a comment ending at `\r`, and one carried on by
     a `\`.
3. **A paint hook in the editor**: an optional `Painter` that gives styled spans for the line;
   `View` draws them, cursor still reversed. The editor stays free of jq. The REPL's
   Highlighter (`internal/assist`) maps token kinds to lipgloss styles, a table config.toml
   can override later. Tested through a marker renderer
   (`[fn:select]([field:.age] [op:>] [num:30])`), not ANSI, so the goldens read.
   - **Done 2026-11-10.** `editor.Painter` gives `Span`s, each a run and a style function;
     `editor.Render` draws them, the cursor reversed inside its span's style. A finished
     line keeps its colour in the scrollback. `assist.Highlight(Palette)` is the jq painter:
     the whole line, or the argument of `:push`, `:pp`, `:tree` and `:lex`; other commands
     stay plain. `Colours()` is the tree view's palette (fields and keys as its keys,
     strings and numbers as its values), adaptive for light and dark. Tests use a palette
     that writes markers. lipgloss asks the terminal whether it is dark the first time it
     is used, so `Bind` asks before the editor reads keys, or the answer would arrive as
     typing.
4. **Brackets**: rainbow by depth, a mismatched one in red, the one matching the cursor marked.
   - Rainbow and mismatch done with step 3 (2026-11-10): brackets and a string's `\(…)` take
     three colours in turn by `Depth`; a closer that matches nothing is lexed as an Error
     (red, underlined). Marking the bracket that matches the cursor is still to do.
5. **Colour that knows things**: builtin, your `def`, unknown; fields not on the document come
   with tab (R-006), since both run `UpTo`.
6. **A read-only layout** (Q-035, done 2026-11-10, ahead of Q-033 by the owner's choice):
   `jqsyntax.Layout` lays a line out by its structure, for reading. `:fmt [expr]` prints the
   last line (or expr) laid out and coloured as the line is (`assist.Paint`, the same spans
   as the editor's), and **`F8`** prints the line being typed laid out, keeping the line (since
   2026-11-15 F8 lays it out in the editor and joins it back: §23 step 2). F5
   stays run-to-cursor, and is kept for the debugger later.
   ```
   [.[].people[] | select(.age > 30)] | reduce .[].age as $i (0; . + $i)
   ```
   ```
   [
       .[].people[]
       | select(.age > 30)
   ]
   | reduce .[].age as $i (0; . + $i)
   ```
   - **Taken over 2026-11-18 (§23 step 2, "Layout by width")**: a bracket now opens only when
     it doesn't fit; the rest of these rules hold for an opened one.
   - The rule is one rule: **a bracket with a pipeline anywhere inside it is opened up**, its
     inside indented 4, its closer back on a line of its own at the opener's indent; one
     without stays as written. Every `|` of an opened level starts a line, `as $x |` included.
     Inside an opened `[ ]` or `{ }` each comma ends a line; inside an opened `( )` each `;`
     (reduce's and a call's arguments). A `,` at the top or in `( )` doesn't break, since
     there it's the comma operator, which binds tighter than `|`.
   - `if … end` opens the same way when it has a pipeline in it, an `elif`, or is longer than
     60 characters (owner 2026-11-10: an `elif` of objects stayed on one long line): the
     condition on the `if`'s line, each branch indented under `then`, `elif` and `else`, and
     the brackets around it opened too. A short `if . then 1 else 2 end` stays on its line.
     A string's `\(…)` never opens. A
     `;` outside any bracket ends a `def`, so it ends a line; so does a comment.
   - Spaces are one space, and nothing else is changed: fuzzed so that the layout has the
     same tokens as the text, parses wherever the text does, and laying it out again changes
     nothing. Half-typed text lays out as far as it goes.
   - Known looseness, to settle by use: `map({…})` opens both brackets
     (`map(` / `{` / … / `}` / `)`) where hugging them (`map({` … `})`) would read better;
     a pipeline in an `if`'s condition breaks the condition; a `def`'s body pipes sit at the
     top's indent.
   - Next on this path: the editor showing an entry in this layout as you type (Q-026), and
     Q-033's stepping moving along its lines.

## 20. A script context: working on fragments (proposal, owner 2026-11-11; the plan is now §23)

The REPL so far runs one line at a time and stacks stages. The owner wants it closer to a Lisp
IDE: a program built from small named pieces, each one quick to reach, edit and run alone, then
put together into the pipeline that is the answer. jq already has the pieces (§15): a named
piece is a `def`, and the answer is a program that calls them. So the REPL keeps a program
being built, which we call a **context**, and every line runs inside it.

**Proposed model.** Recommendations until the owner confirms them; the questions are at the end.

- **A context is a jq program in the making**: its `def`s, and a **main** pipeline. There is
  one at the start, `Global`. Written out, it is plain jq: the defs, then main. `:wq` hands it
  back like that, and later `:w file.jq` saves it.
- **A line that is only defs goes into the context.** `def peeps: .[].people[];` replaces any
  `peeps` with the same number of arguments (jq tells `f/0` from `f/1`, so we do too). It is
  also run on `.` and shown in brief, `peeps ▸ 7 outputs (objects)`, so you see straight away
  what it gives.
- **Every other line runs with the context's defs in front of it**, so `peeps | .name` just
  works. The line is still parsed alone first, so a syntax error's caret stays on what you
  typed.
- **Fragments run on the document.** A def with no arguments runs on `.`, the document after
  the stages, as the owner suggested, so each piece can be debugged on its own. Later a def
  can be given an input (`:on peeps` makes `older` run on what `peeps` gives) and its
  arguments (`:run older(30)`), kept in the file as a comment so they survive a save.
- **Main is the stages, grown up.** `:push` stays as it is. `:push as name` keeps the stage as
  `def name: …;` too, and main then calls it by name (`peeps | older(30) | names`). That is
  Q-016's named stages without a new idea: the stages are main, and a named stage is a def.
- **Getting around:** `:defs` lists the defs and what each gives, as `:stages` does. `:e
  peeps` puts `def peeps: .[].people[];` on the line to edit, and enter puts it back. Tab
  completes def names, both after `:e` and in jq. Once on the line, F5, ctrl+up/down, `:fmt`
  and `:tree` work on its body as on any line. A key that steps the line from one def to the
  next is the obvious next ergonomic step; it waits until use shows how often it's wanted.
- **Expanding goes through completion.** Tab replaces a span of the line with a candidate
  (§18, Q-036). The same move covers more than finishing a name: `reduce` expanded into its
  skeleton (R-009), a call expanded into its def's body ("inline"), or a def pulled in by
  name. So the completer is built to take sources, and the context's defs are one of them.
- **Later, refactoring** from the lexer and a bracket tree (Q-033): lift the stage under the
  cursor out into a def (`:lift name`), inline a call, rename a def and its calls, list who
  calls a def.
- **More than one context**, later: `:ctx trading` makes or switches to one. Another
  context's defs are reachable as `trading::f`, through gojq's module loader serving contexts
  from memory, so a saved context is a real jq module (R-008). `Global` is the default and
  needs no prefix.
- **The workbench (Q-032) is this, plus files:** `:load team-report.jq` fills a context from
  a file, and `:w` writes it back.

**Notes from the other laptop (2026-11-10)**, written before this section and folded in:

- **A line of only defs is unambiguous.** jq refuses one as a program ("Top-level program not
  given (try ".")"), so keeping it rather than running it can never take a line that meant
  something else.
- **Replace in place, not at the end.** jq binds a name to the def before it: in
  `def f: 1; def g: f + 1; def f: 10; g`, `g` is still 2. So a def typed again must take the
  old one's place in the context's list, or the defs after it (`ud` calling `peeps`) keep
  the old body. That is the difference between editing here and retyping the text into jq,
  and worth a line in a lesson.
- **The prompt can show the def names** (`[peeps ud] . ❯`) rather than their text, which is
  what happens today when a def is pushed as a stage (`:push def peeps: …; .`). That works
  already, because a def reaches everything after its `;`, but it fills the prompt, and
  `:pop` can't take one def back alone. `:undef name` should say which defs call it.
- **An alternative to editing on the line: focus.** `:focus ud` makes a def's body the
  pipeline being built, so `:push`/`:pop`, F5 and stepping build it a stage at a time
  (prompt `ud: peeps ❯`), and `:focus` alone goes back to main with the stages joined as its
  new body. Only defs without arguments could be focused. `:e` covers most of this more
  simply; focus is worth it if a def's body grows long enough to want stages of its own.

**Order** (taken over by §23's order, 2026-11-15, which puts many-line entries and units
first), each step useful alone:

1. **Tab completion** (Q-036), with sources: commands, `:help` names, jq's functions,
   keywords and variables, and the defs written in the line itself. The context's defs
   plug in at step 2.
2. **The context** (Q-037): def lines kept, the defs put in front of every line, `:defs`,
   `:e name`, `:undef name`, defs as a completion source, and `:wq` writing defs then main.
3. **`:push as name`**: main as named stages (Q-016).
4. **Files** (Q-032): `:load` and `:w` for `.jq`.
5. **Inputs and arguments** for defs (`:on`, `:run`).
6. **Refactoring** (Q-038): lift, inline, rename.

**OPEN:** whether a def line shows only the summary of what it gives or the values too; the
syntax `:push as name` versus `:push name`; a key to step through the defs; what main is when
nothing has been pushed (the last line?); whether `Global::` shows in the prompt.

## 21. Structure: the document's shape (Q-040, 2026-11-12)

Before writing jq against a document you need its shape: which keys sit under which arrays,
what types they hold, which are optional, which hold a handful of codes. `:structure` prints
that, and `internal/shape` keeps it as data for what comes later: key completion (Q-007,
R-006), the schema view (V-005), cursor info (V-010) and suggestions (R-010).

**Types come from the document tree, not the jq lexer.** `jqsyntax` reads jq programs; the
document is `internal/doc`'s ordered tree, where every node already knows its JSON type.
`shape.FromNode` walks it once.

- **A place** is a generalised path: array indices folded to `[]`, so `.orders[3].id` and
  `.orders[7].id` are both `.orders[].id`. Each place keeps how many values it saw and of
  which types, array lengths (fewest..most), number ranges, and up to 1000 distinct scalar
  values with their counts. Keys come in the order first seen.
- **One line per place**, labelled as a jq step (`.orders`, `[]`, `."$id"`) so it can be
  copied. Two folds keep regular documents short. An array that holds only arrays shares its
  line with its elements (`.fills[]  len 0..2  object ×3`). An object with one key, always
  present, shares its line with that key (`.fix.messages.message[]`).
- **What a line says:** the types (`string ×93`, or `array ×90 | object ×2` when mixed);
  `missing in N` when the key is absent from some of the objects that could hold it (it needs
  care in a `select`); array lengths; and for scalars, the values when there are at most 5
  (`"N" ×19 "Y" ×7`, worth a `select` or `group_by`), or else `all distinct` (a key for
  `INDEX`), `N distinct`, the number range, and an example.
- **Null beside one other type is optional, not mixed.** Any other mix gets `⚠ mixed`.
- **Array or single object** gets a note under the outline, with the jq that walks both:
  `⚠ .fix.messages.message[].field is an array or a single object; to walk both: … | if type
  == "array" then .[] else . end`. XML converted to JSON gives a lone child as an object, so
  `.field[]` then walks the child's values. FIX4.4 has five such places.
- **What it runs on.** Bare `:structure`, with no stages, uses the doc tree, so keys come in
  the order written. After stages, or with an expr, it uses gojq's values. A stream is taken
  together (`3 outputs, taken together:`). gojq's maps have no order, so `shape.KeyOrder` puts
  them back. An object that passed through unchanged (`.[]`, a slice, a select) is matched by
  its set of keys and gets them exactly as written. One jq built gets them by where each key
  first appears in the document, then sorted. Ranking by name alone wasn't enough: FIX's
  fields have `_number` before `_name`, but `_name` appears first, in the header.
- **Depth:** `:structure 2 .fix` shows two levels, then `… 14 places below`. A leading
  number is taken as the depth because a number alone has no structure worth asking for.

**Next:** a corpus of real documents (TeamCity's project list, k8s YAML, drop-copy JSON
Lines) as golden outlines in `internal/shape/testdata`; key completion from the shape (Q-007);
suggestions from what a place holds (R-010); the TUI's schema view on the same data (V-005).
OPEN: whether string formats (dates, numeric strings like FIX's `_number`) should be
recognised as kinds of their own. They would help suggestions (`tonumber` before a sort).

## 22. Knowing what `.` is: scope, keys and checks (proposal, owner 2026-11-14)

A SQL editor knows the schema, so it can complete columns and underline a misspelt one. jqv
knows more than a schema, because it has the document. So at any point in a line it can know
what `.` is there. One engine answers that, and three things use it. **Tab** offers the keys
at that place, with their types. **Checks** mark a field that isn't there. **A context
display** shows what `.` is as you type, like a debugger's stack: the dim line in the REPL,
and later a fixed panel beside the TUI's editor (T-027).

The case behind the checks is the owner's own line, on
`testdata/employees_5-level_10-KB_formatted.json`:

```
.[].employee | {"eid": .id, "ename": .name, "epos": .position, "pid": .projects[0].id}
```

`pid` is `null` on all six rows, and jq says nothing, because the key is `projectId`. A
misspelt field in jq is a silent null, never an error. Only something that knows the shape
can say so.

**The question at the cursor has two parts.** The first is the **input**: what `.` is for the
term the cursor is in. The second is the **term**: the path typed so far in that term
(`.projects[0].na`). Tab completes the last step of the term from the shape at the step before
it. The checker asks the same of every field in the line.

**The input is a jq program, derived from the line.** It is made from the lexer's tokens and
a bracket tree (the same one Q-033's stepping needs), by these rules:

| Construct | `.` inside it is |
|---|---|
| `A \| B` | in B: A's outputs |
| `A, B`, `A and B`, `A + B`, `A == B` … | the input of the whole |
| `( … )`, `[ … ]` | the input of the bracket |
| `{k: V}`, `{(K): V}` | the input of the object; `{name}` is `{name: .name}` |
| `map(f)`, `map_values(f)`, `sort_by(f)`, `group_by(f)`, `unique_by(f)`, `min_by(f)`, `max_by(f)`, `any(f)`, `all(f)` | each element: `input \| .[]` |
| `with_entries(f)` | `input \| to_entries[]` |
| `select(f)`, `if C then A else B end`, `first(f)`, `limit(n; f)`, `del(f)` and the rest | the input (the default for an argument) |
| `X as $v \| body` | body: the input; `$v`: `input \| X` |
| `reduce S as $x (I; U)`, `foreach` | I: the input; U: the accumulator, taken as I's output; `$x`: `input \| S` |
| `try A catch B` | in B: the error, a string |
| `def f: body;` | unknown: it depends on the caller |

For the owner's line with the cursor after `.projects[0].`, the input is `.[].employee` and
the term is `.projects[0].`. Inside `select(.status == "Pending")` within `map(…)`, it is
`… | .[]`.

**Walk it when it's a path, run it when it isn't.** When the input is a plain path (`.`,
`.[]`, `.a.b[]`, `.[0]`, slices, `?`), the answer is a walk of the document's shape. That
shape is built once from the doc tree, with keys in the order they were written, and no jq
runs. Otherwise gojq runs the input program on the current `.` (after the stages), in
process, with a short timeout and an output cap. The outputs are shaped (`shape.FromValues`
with `KeyOrder`). Results are cached by the program's text, so cycling Tab, typing more of a
term or rechecking the line doesn't run it again. If the cap or the timeout is hit, the shape
is marked **sampled**, and every claim from it is weakened: "not in the first 1000 values"
rather than "unknown". The term, always a path, is then walked on that shape step by step,
so the shape at every step is known.

- **Why by example, not inferred types.** Static inference would need a type rule for every
  builtin, and still couldn't know which records `select(.status == "Pending")` keeps. gojq
  already knows jq's meaning exactly. The static walk is kept for paths, where it is plainly
  right and saves a run on every keystroke. Inference over the shape is still possible later,
  for places that can't be run (a def's body).
- **Bounded, like a line** (§18): nothing on the keystroke path spawns a process, and a slow
  input (`range(1e9)`) only costs its timeout, and only once, because of the cache.

**Variables.** `$root` is the whole document's shape; `$v` from `X as $v` is `input | X`;
`$x` in `reduce`/`foreach` is `input | S`; `$_` is the last result's; `$ENV` is an object of
strings. A term can start from a variable, so `$e.em<Tab>` works as `.em<Tab>` does.

**Frames: the stack.** Every construct that encloses the cursor is a frame, with a label, its
span in the line, its input program and its shape. `scope.At(line, cursor)` gives the frames
from the outermost in, then the term. For the line above, with the cursor after
`.projects[0].`:

```
$root              array len 6 of object {employee}
.[]                object {employee}
.employee          object {id name position department projects}
{… "pid": ▮}       . is the object's input
.projects[0]       object {projectId projectName startDate tasks}
```

The TUI's panel draws this (T-027), and the REPL prints it on a key. **A frame shows one
level only**: the type, array lengths, then keys up to the width and `… 912 keys`. So FIX4.4
can't flood it, and `:structure` stays the way to see the depth.

**Tab on keys (Q-007).** After `.`, `.na`, `$v.` or `[].`, the candidates are the keys at that
place, matched by prefix. A key that isn't an identifier goes in quoted (`."$id"`). The hint
under the line is the place's `:structure` line, from the same formatter:
`name  string ×6  all distinct  e.g. "Jodi Reyes"`, `projects  array len 1 of object (4
keys)`, `completionDate  string ×8  missing in 4`. That puts the type in the status as each
candidate lands.

**Checks (Q-046).** Every field in the line, not only the one at the cursor, is checked
against its frame. The painter colours it and the dim line says why when the cursor is on it:

- **error:** what jq would refuse on every value seen: `.x` on an array, a string or a number
  (`.projects.x` gives `Cannot index array with "x"`), and `.[]` on a scalar. The hint gives
  the form that works: `.projects[].x` or `.projects[0].x`.
- **warning:** a key never seen at that place, which jq would quietly turn into null. It
  comes with the nearest keys there: same ending or containment first, then spelling
  (`id` → `projectId`). On a sampled shape it says "not in the first 1000 values".
- **indexes past the end** (owner, 2026-11-14): jq gives null for an index out of range,
  positive or negative, as quietly as for a missing key (`.projects[9]`, `.projects[-9]`,
  and `.projects[9].projectId` null down the path; checked against jq 1.8.2). The shape
  keeps each array place's shortest and longest length. An index at or past the longest
  (or below minus it) is a **warning**: `projects has 1 element in all 6 records: [9] is
  always null`. One between the shortest and longest is a **note**: `len 2..4: [3] is null
  where shorter`. To say how many arrays are shorter, the shape would keep a count per
  length. Slices out of range give `[]`, not null, and aren't checked. The REPL's all-null
  note says "a field that isn't there" here too, which is wrong for an index: the check
  names the index instead.
- **A key written twice** (owner 2026-11-21) is a **note**: `"name": .name` can be just
  `name`, and `e: $e` just `$e`, as jq's `{name}` and `{$e}` are short for them (much as
  C# and JS let you leave the name out). The parser finds an entry whose key is a plain
  name, bare or quoted, and whose value is exactly `.name` or `$name`; a keyword key
  (`if: .if`) is left alone, since older jq doesn't take `{if}`. Not drawn; the dim line
  says it when the cursor is on the entry. A key to rewrite it is Q-060.
- Not checked: `.x?`, def bodies, and terms whose input failed to run (that error is the
  line's own hint's job when it runs). When a line run with enter gives only nulls, the
  all-null note (§18) can name the unknown field rather than listing keys.

**The context line (Q-047).** While typing, with nothing else to show, the dim line under the
input shows the type of the term at the cursor:
`.[].employee | .projects[0]  object {projectId projectName startDate tasks}`, and on an
array `array len 1..3 of object`. Completion's candidates and hints replace it while Tab is
cycling. F3 prints the frames above the line, as F8 prints the layout, and keeps the line.

**Where it lives.** `internal/scope` is pure. It takes the line, the cursor and a source (the
document's shape and a runner for jq, bounded) and gives the frames, the term, the shape at
the cursor, and diagnostics with spans. `jqsyntax` supplies tokens and the bracket tree;
`shape` supplies the shapes and the line format; `assist` turns a scope into candidates,
paint spans and the dim line; the TUI's panel reads a scope directly. It is tested from a
table of lines with `▮` for the cursor and the input and term expected, then golden frames on
the employees, FIX4.4 and filebeat documents.

**Order**, each step useful alone:

1. **The input program**: the bracket tree, the rules above, `scope.Input(line, cursor)`, and
   `:scope [line]` in the REPL to print the frames, as `:lex` does (for checking it on real
   lines and turning a misread one into a test).
2. **Shapes for frames**: walk or run, the cache, sampling.
3. **Tab on keys** with type hints (Q-007).
4. **Checks**: colour, the reason on the dim line, the nearest keys.
5. **The context line and F3** (Q-047).
6. **Values** (R-006, owner 2026-11-14): on the other side of a comparison with a field,
   Tab cycles the values seen at that field's place. `.[].employee | select(.name == "Jo<Tab>`
   gives `"Jodi Reyes"`, and `select(.status == <Tab>` cycles `"Completed"`, `"In Progress"`,
   `"Pending"`, the most frequent first, each hint saying how often it was seen
   (`×8 of 12`). The same works after `!=`, `<`, `>`, inside `IN(…)`, and in the string
   argument of `startswith`, `endswith`, `test` and `contains` on that field. **Against
   explosion:** the shape keeps at most 1000 distinct values a place (`shape.MaxDistinct`).
   What has been typed inside the string filters them, by prefix and then by substring, and
   the editor already lists only what fits the width (`… 412 more`). A place with more
   distinct values than the cap says so in the hint (`first 1000 of more`), so a missing
   value isn't taken as absent. A value goes in as JSON text (`"In Progress"`, `47`,
   `true`), so quoting can't break the line. Numbers offer their range in the hint
   (`13..73`) as well as the values.
7. **The TUI panel** (T-027).

**Step 1 done (2026-11-14).** `scope.At(line, cursor)` walks the lexer's tokens once, keeping
a stack of frames (the top, each bracket, and `if` and `def` at the same depth), each with the
stages finished in it. The input at the cursor is the frame's base, then those stages, joined
with `|`. A binding stage (`X as $v`) is kept only while something after it uses `$v`, so
`.[] as $e | .x | .▮` has input `.x`. A `reduce`'s update is the accumulator, taken as
`S as $x | init`. The right side of `|=` runs on its left side's paths; `+=` and the rest
run on the input, as jq does. `findTerm` reads back from the cursor over fields, indexes,
quoted keys and `?` to a head: `.`, `..`, a variable, or a bracket (`(.a | .b).c`,
`first(.[]).x`). After something that isn't a path (`0[1].▮`, a reduce's `(…)`) it gives no
term, rather than a wrong one. `:scope [expr]` (`:sc`) prints the stack, with ▮ for the
cursor. It is tested by a table of lines (`internal/scope`), a `scope.session` golden on the
employees file, and `FuzzAt`. On any line gojq parses, at every cursor, every program it
gives must parse too. The fuzzer found the cases the table missed: a space before a call's
`(` or an index's `[` (`A (0;0)`, `0 [0:]`), a pipe in a slice's bound, a comment inside a
stage (it swallowed the rest once joined onto one line), and a call with thousands of
arguments (labels are now built once, at the end).

**Step 2 done (2026-11-14).** `scope.Shapes.Of(program)` gives what a program yields, as a
shape. It splits the program at its top-level pipes and takes the longest tail that is only
keys and `[]`. With nothing before that tail, it walks the input's shape (the document's,
when there are no stages). Otherwise it runs the head through gojq (150 ms, 1000 outputs,
`bench.ScopeTimeout`/`ScopeMax`) and walks the tail on what came out. Only keys and `[]` on
arrays are walked, because their counts are exactly what jq would give. An index, a slice,
`[]` on objects, a key asked of arrays or nulls, and a path going on past a sometimes-missing
key are all run instead, which also gives jq's own error. A walk says when a key isn't at
its place at all (`Missing`, for the checks) and how many objects lack it (`Absent`, the
nulls jq gives). Runs are kept by program text until the stages or `$_` change, so typing
a term runs each prefix once. `shape.Brief` is one level, as the frames show it:
`array len 6 of object ×6 {employee}`, keys an object sometimes lacks marked `?`, as many
keys as fit and then `… 903 more`. `:scope` now shows it for every frame, the term and each
variable. Measured on FIX4.4: the document's shape takes about 9 ms, once; after that `At`
and every `Of`, run or walked, take well under a millisecond.

**Step 3 done (2026-11-14).** Tab offers keys (`assist.CompleteOn`, bound by the REPL;
`Complete` stays the pure fallback for names). When the cursor is in a field (`.na▮`, `.▮`,
`."na▮`, `$e.▮`), the candidates are the keys of what the term's path gives
(`Scope.Value`, through `Shapes.Of`). In an object's key place (`{na▮`) they are the input's
keys, as shorthand (`{name}` is `{name: .name}`). Matching settles two of the OPEN questions:
first the key typed exactly, then keys starting with it, then keys containing it in any case
(`.id▮` and `.ID▮` give `projectId`). Within each group keys come in the document's order,
not sorted, because `id name position department projects` reads as the record does. A key
that isn't an identifier goes in quoted (`."$id"`); typing inside quotes keeps them. The
hint is the key and its `Brief` (`projects  array ×6  len 1 of object ×6 {…}`), then
`missing in 4 objects` when some lack it, and `(of the first outputs)` after a cut run.
Where the place has no keys (a string, a def's body) nothing is offered, rather than jq's
function names. **At an array** (owner, 2026-11-14, from the root of the employees file),
where a key would be jq's error, Tab offers the array's forms. On `.▮` that is `[]` and
`[0]`, then each element key as `[].key`. On `.em▮` it is the element keys that match, so
`.em<Tab>` at the root gives `.[].employee` in one go. After a path the form takes the dot's
place (`.projects.ta<Tab>` → `.projects[].tasks`); a dot that starts the term stays (`.[]`).
The hints say what the elements are (`[]  each element: object ×6 {employee}`) and how long
the arrays are (`[0]  the first element, [-1] the last; len 6`).

**In an object literal (Q-061, Q-062, owner 2026-11-21, done 2026-11-25).** The keys the
literal already has are not offered again: `{ id, i<Tab> }` gives `position`, not `id`. The
parser's object round the cursor gives them, its entries' keys written as names, `$x` or plain
strings, but not the entry being typed; a key written as an expression (`{(.k): 1}`) can't
be known and is ignored. Tab where a key starts but none is typed yet (`{▮`, `{ id, ▮`)
offers the keys left, one per Tab. The last offer is **every key**: all of them written in at
once as shorthand, in the document's order (`id, name, position, department, projects`). You
then delete what you don't want rather than type what you do. It is last so that the first Tab
is one key, and shift+tab, which starts from the end, takes them all; each key's hint says so
(`· shift+tab: every key`). It was first at first, and one Tab dumped everything (owner). A key that isn't a plain name, or
is a keyword, goes in quoted (`"a b"`, `"if"`), which jq reads as `{"a b": ."a b"}`. It is
cut at 20 keys for wide objects, and the hint says so (`the first 20 of 54 keys …; a comma
and Tab for the rest`), and how many of them some objects lack. It is offered when two or
more keys are left; with one, that key is the offer.

**Carrying on from the last entry (Q-079, owner 2026-11-25).** Flattening a sub-object by hand,
`{id, name, did: .department.id, dn: .department.name, dmn: .department.manager.name}`, means
typing each path. So where a key starts and none is typed, and the entry before the cursor is
a key and a path of plain fields (`did: .department.id`), Tab offers the other keys of that
path's object first, named the way that entry is: `dname: .department.name`,
`dmanager: .department.manager`. The prefix is the entry's key less the field's name, any
case: `did` → `d`, `department_id` → `department_`, `departmentId` → `department` with the
names capitalised. A key that ends in only the first letters of the name is read as
initials, and the others are cut the same: after `dmn: .department.manager.name` comes
`dmc: .department.manager.contact`. Two keys that would get the same initials go in whole.
A key that ends in none of the name gives no prefix, the key's own name, to rename. Paths
and names the literal has already are left out. These come before the input's keys, and the
last offer is the rest of them at once (`… the rest of .department`), which shift+tab
reaches. Every key moves to just before it, and each hint says which one shift+tab takes. A
value with an index or a call (`.projects[0].x`, `(.a.b)`) gives nothing to carry on from. A
path in the key's place to flatten in one go is Q-080; the whole object at every depth, a
recipe, R-016.

**Step 4 done (2026-11-14).** `scope.Check(line, shapes)` checks every field and integer
index in the line. For a field, the scope at its end gives the term, the program for what
it is asked of (`Value`) and that program's shape. For an index, the scope at its `[` gives
the program for the array (`Here`, the term with its key). The findings:

- **error:** a key asked of arrays only (`.x: .projects is an array here; a key is asked of
  its elements: .projects[].x or .projects[0].x`), or of strings or numbers.
- **warning:** a key no object there has, with the nearest keys. Nearest means containing it
  or contained in it in any case, then within a few edits, a swap of neighbours counting as
  one (`nmae` → `name`). An index at or past the longest array there (or below minus it):
  `[9]: … has 1 element in all 6 arrays here, so [9] is always null`. Negative indexes are
  read from `[-` and a number, as the lexer splits them.
- **note:** a key some objects lack (`missing in 4 of the 12 objects`), an index past some
  arrays' ends (`[3] is null in the 6 of 12 arrays that are shorter`, from a count of arrays
  by length the shape now keeps), and a key that starts some keys there. The last is the
  word being typed, so `.na` says `keys starting "na": name` rather than warning at every
  key you type.
- Skipped: `.x?` and `[9]?`; a key after one already wrong (only the first wrong step is
  marked, `.junk` in `.junk.more`); places with only nulls, or mixed types, where jq's answer
  depends on the value; def bodies.

In the REPL, the painter (`assist.Checked`) draws a warning's field underlined in yellow and
an error's in red, in place of its own colour. Notes aren't drawn. The editor has a `Hinter`
now, a dim line under the input whenever Tab's candidates or a completion's hint aren't
showing. `assist.CheckHint` puts the reason there when the cursor is on what a check found
(`⚠ .id: no such key in the 6 objects here, so jq gives null; did you mean .projectId?`). The
painter and the hinter share one `Check` per line. `:scope` lists the line's checks after the
stack, which is how they are tested in a session; `FuzzAt` runs `Check` on every input too.

**Step 5 done (2026-11-14).** The dim line under the REPL's input is now the context line
whenever no check claims the cursor (`assist.Hints(CheckHint, ContextHint)`). It is the
program for what `.` is at the cursor, shortened from the left past 40 runes, and that
program's `Brief` in what is left of about 100. On a key that is there it is what the key
holds (`.[].employee.projects  array ×6  len 1 of object ×6 {…}`), the key joined straight
onto a path rather than piped. While a key is being started (`.projects[0].▮`), or one not
there typed, it is the object picked from. With no term (after `|`, in `select(… == ▮`) it
is `.` itself. A cut run says `(of the first outputs)`, and a failing one gives jq's error.
Nothing shows on a command, in a comment, on an empty line, or in a def's body. A check
claims the cursor only inside its span or at its end, so with the cursor just before a
flagged `.id` the context line shows. Typing the owner's line, the dim line follows each
step (`.[].employee` an object of 5 keys, `.id` strings, `.projects` an array, `.projects[0].`
its object) until `.id`, where the warning takes over. F3 (`assist.Stack`) prints `:scope`
at the cursor above the line and keeps the line; it is in `:help`'s keys. No key of the
three multiplexers' defaults takes F3.

**Step 6 done (2026-11-14).** Tab fills values (`assist.values`, tried after keys and before
names).

- **After a comparison** (`==`, `!=`, `<`, `<=`, `>`, `>=`), with the cursor after the
  operator, in a string or in a number there: the values seen where the left side points.
  The left side is the term's own program when it is one path (`.status`, `$e.position`).
  Otherwise it is the operand's text back to what binds less tightly than a comparison (a
  pipe, a comma, `and`/`or`, a keyword, the bracket it is in), run on the input there. So
  `.name | length > ▮` offers lengths, not names, and `(.projects | length) == ▮` offers 1.
- **In the arguments of `IN`, `startswith`, `endswith`, `test`, `contains`, `ltrimstr`,
  `rtrimstr`, `inside`, `index`:** the argument's `.` is the call's input, so the scope's
  input gives the values (`.status | IN("Pending", "C▮` → `"Completed"`).
- **Order and matching:** most frequent first, ties in the order first seen. What is typed
  inside the string or number keeps the values starting with it, then those containing it in
  any case (`"pend` → `"Pending"`). The span is the whole string, both quotes, or the number.
  Straight after an operator with no space, the value comes with one.
- **Insert and hint:** each goes in as JSON text (a string re-encoded from the shape's text,
  `<`, `>` and `&` left alone), so quoting can't break the line. The hint is
  `"Completed"  ×8 of 12`, plus the numbers' range for numbers, and
  `(the first 1000 distinct values; there are more)` past `shape.MaxDistinct`, or
  `(of the first outputs)` after a cut run.
- Where the place holds no scalars (objects), nothing is offered and the names' completer
  is tried.
- `TestCompleteAnywhere` runs Tab at every cursor position of awkward lines. It found
  `Complete` slicing past the cursor on Tab at position 0 of a `:` command line, now fixed.

**`[] | map(…)`, and checks on enter (2026-11-14, owner, from daily use).** The mistake the
owner makes most: `.projects[0].tasks[] | map(.taskId)`. The `[]` sends each task in alone,
`map` then goes over one task's values, and `.taskId` fails on `"In Progress"`. jq's message
is about strings, and the old hint ("is the field one level up?") pointed the wrong way.

- **The check.** `map`, `sort_by`, `group_by`, `unique_by`, `min_by` and `max_by` take the
  whole array. When what comes into one isn't arrays (from the scope's input, through
  `Shapes`) and the stage before ends in `[]`, the check says so. It gives both ways out in
  the line's own text: hand over the array (`.projects[0].tasks | map(.taskId)`), or, for
  `map`, drop it (`.projects[0].tasks[] | .taskId`). It is a warning on objects (`map` goes
  over their values, so jq may not fail at once) and an error on scalars.
- **Without the `[]`:** `map` on an object is a note (it goes over the values, sometimes
  meant; `map_values` keeps the keys). The `_by` functions on objects, and any of them on
  scalars, are errors, as in jq. Nulls and arrays are left alone.
- **On enter,** the REPL now says what the checks found (warnings and errors, at most three)
  as hints. When a line fails, they come in place of the hint guessed from jq's message,
  since the shape knows better; the `$root` stage hint (Q-041) still comes first, and a
  function written as a field (`.length`) keeps its own hint. When a line gives only nulls,
  they follow the keys note. When some outputs are null they come after the output: the
  owner's `{"eid": .id, "pid": .projects[0].id}` now ends
  `hint: .id: no such key in the 6 objects here, so jq gives null; did you mean .projectId?`.
  `testdata/checks.session` replays the owner's lines.

Not modelled yet: `try … catch` (the catch's `.` is the error), `?//` alternatives, an index
on an `if … end` (`end [0]` is taken as an array), `label` beyond keeping its variable, and
a def's body, which is unknown (its parameters too) until §23's taps.

**OPEN:** whether Tab after a whole key that holds an array (`.projects▮`, no dot yet)
should offer `[]` too, or wait for the dot as now; the run's timeout and sample size (150
ms and 1000 outputs to start, measured on FIX4.4 and filebeat); whether checks run on every
key or after a pause.

## 23. Programs: many lines, units and a focus (agreed 2026-11-15)

The REPL is now good at one line. The next sessions turn to whole programs: the commented,
many-line scripts in `examples/jq` (`team-report`, `fix-message`, `org-tree`), helpers first
and a pipeline at the bottom. Whatever is built here is what the TUI will use, so it is built
once, as models, and the REPL and the TUI only show different amounts of it. This section
takes over §20's order; §20's ideas (`:defs`, `:e`, `:undef`, replace in place, `:push as`,
more contexts) still stand inside it.

**The text is the truth.** A program is its text. `internal/program` reads it into **units**,
which are spans over that text, not a list of defs rebuilt into text:

- the **header**, the comment block at the top;
- each **top-level def**, with the comment just above it (its doc);
- **main**, the pipeline at the bottom, split into stages at its top-level `|`.

Editing a unit replaces its span and nothing else, so `:w` writes a loaded file back exactly
as it was apart from what was edited: comments, layout and rulers (`# ---- helpers ----`)
kept. A def written inside main stays part of main: `org-tree`'s
`INDEX(.id) as $by | def tree: …; $by[$root] | tree` closes over `$by`, so `tree` is not a
unit of its own.

**The focus is a unit and an offset in it.** The two front ends differ only in how much they
show. The REPL puts one unit in its editor (`:e show`) and the prompt names it
(`show($d) ❯`). The TUI shows the whole program, the focus is the unit the cursor is in, and
moving up and down moves it; its panel (T-027) follows like a debugger's stack. Scope, keys,
values, checks, colour, F5 and the context line all take (text, offset) already; they are
made to take the program and an offset in it.

**What `.` is inside a def: found by example, with taps.** On a line, `.` comes from the left
of the cursor. In `def older($age): select(.age > ▮` it comes from whoever calls `older`. As
everywhere else in §22, it is found by running, not inferred: main is run once with each
def's body prefixed by a tap, a function of jqv's own given to gojq (`gojq.WithFunction`),
which records the def's inputs and its `$` arguments, bounded by the scope run's timeout and
cap. That handles recursion (`tree`, `show`), closures over earlier variables (`$by`) and
defs called through `map` or `group_by`, and it gives what a stack panel wants: `older:
called 7 times, inputs 7 objects {name age team}`. When main gives no call, a def without
arguments runs on the document (§20). `:on name` pins an input by hand, kept in the file as a
`# jqv:` comment. Reading call sites statically (the scope engine's input at the call) is the
fallback if taps prove too coarse.

**A program's arguments.** `--arg` values belong to the program (`$min`, `$type`, `$root`).
`:arg name value` keeps them, and a loaded example's `case.json` seeds them. `org-tree`'s
`$root` is a program argument, but `$root` is also the REPL's whole document: an argument
wins, and the document is then reached another way (**OPEN**: which).

### Many lines in the REPL first (Q-026)

A def like `fix-message`'s `show` runs over several lines with comments inside, and a `#`
comment runs to the end of its line, so a unit can't be joined onto one line to edit. The
editor becomes multi-line, and it is the same model the TUI's program editor will be: the REPL
shows one unit in it, the TUI the whole program.

It is less work than it sounds. `editor.Buffer` is runes and a cursor index, and a line break
is one more rune; everything that reads the line works on (text, offset), and jq doesn't care
about line breaks. The fuzzers (`FuzzAt`, the lexer's) get line breaks and comments mixed in.
What changes is the editor:

- **View:** each line drawn and wrapped on its own, continuation prompts (`… ` under
  `. ❯`), the dim hint line under the last line, the cursor on any line.
- **Moving:** up and down move between the entry's lines and reach history only from the
  first or last line, as PSReadLine does. Home and end work on the line the cursor is on.
  ctrl+up/down stay as stepping through stages (Q-029). **Done 2026-11-15:** up and down
  keep the column (or a shorter line's end); a history walk goes on through an entry of
  several lines while it is unchanged, so up again is the entry before, not the line above;
  ctrl+u cuts to the line's start, ctrl+k to its end and at the end the line break, joining
  the next line on, as emacs does. Enter: `editor.Model.Continues` is the host's say
  (`assist.Unfinished` on `jqsyntax.Unfinished`), only at the entry's end, and why shows
  under the line (`open: select( · | at the end · enter on an empty line runs it as it
  is`); the prompt doesn't name it, as first thought, since the line under it does. A
  wrongly closed bracket is a mistake, not unfinished: enter runs it, and its hint says so.
  The trailing `` ` `` and history kept whole are done, the latter checked through the file.
- **Enter** runs a complete entry. On an unfinished one it goes on to a new line, and the
  continuation prompt names what is open (`… select( ❯`); enter on an empty continuation
  line runs it anyway, as Python's REPL does, so a mistake never traps you.
  `jqsyntax.Unfinished` says what is open, from the lexer's tokens: brackets (a call shown
  from its name, `select(`), strings and `\(`, `if` without `end`, `def`/`import` without
  `;`, `reduce`/`foreach` before their body, and a token at the end that wants more (`|`,
  `,`, an operator, `and`, `as $x`, `as [$a, $b]`, `A.`). FuzzUnfinished holds it to gojq:
  text gojq parses leaves nothing open, and text gojq stops on with "unexpected EOF" always
  leaves something, so enter continues on exactly those. **Done 2026-11-15, the first use:**
  a line that fails that way gets a ^ under each opener as well as the end, and a hint in
  place of the bare `unexpected EOF`:
  `hint: | at the end wants a next stage; select( at column 7 is still open: close it with )`.
  A closer that closes the wrong bracket says so (`select( at column 16 is closed by ] at
  column 35: write )`). `testdata/unfinished.session` replays the owner's shapes.
- **Breaking a line on purpose:** the spike (2026-11-15, Bubble Tea v1 on Windows) found no
  key of the enter family that reaches us everywhere. In plain Windows Terminal shift+enter
  and ctrl+enter arrive as `enter`, alt+enter is its fullscreen, and only ctrl+j is its own
  key; inside Zellij (native Windows) ctrl+j is `enter` too. So, not keys: enter continues an
  unfinished entry (above), and a trailing `` ` `` then enter breaks the line, as in pwsh (a
  `` ` `` is never jq at a line's end, so it can't change what a line means). A `[keys]`
  newline binding is there for anyone who makes Windows Terminal send a distinct ctrl+enter
  (`sendInput`). Bubble Tea v2 asks for the kitty keyboard protocol and may make shift+enter
  work in Zellij (T-028).
- **Paste** keeps its line breaks. The spike found a paste arrives as plain keys, its line
  break as `enter`, in both terminals (no bracketed paste), so pasting two lines today runs
  the first. The fix is a burst rule: an enter followed by more keys within ~20 ms is a
  pasted line break, not a run; the editor waits that long (a `tea.Tick`) before running.
  **Done 2026-11-15:** `Model.Burst` (the Reader's is `PasteBurst`, 20 ms; 0 runs at once,
  as tests and hosts without the problem want); a bracketed paste keeps its breaks too;
  lines after the first show under a `… ` prompt as wide as the prompt, the cursor on a
  break as a reversed space; a parse error's caret is on the error's own line.
- **History** keeps an entry whole. The file is hit's JSONL, where `cmd` is a JSON string, so
  line breaks already survive a reload; the walk's substring match works on the whole entry.

**Limit, accepted for now:** the REPL draws inline, so an entry taller than the terminal can't
scroll. A screenful (every example so far) is fine; beyond that is the TUI's job. (Lifted by
buffer mode's window, below: agreed 2026-11-21.)

### Order, each step useful alone

1. **The key spike, `Unfinished` and its hints, then many-line entries** (Q-026): the paste
   burst rule, view, moving, enter continuing an unfinished entry, the trailing `` ` ``,
   history. Tested through the model. **Done 2026-11-15.**
2. **F8 lays the line out in the editor** rather than printing it above (`:fmt`'s layout,
   Q-035), so any long line can be opened up and edited as a script; `:join` puts it back on
   one line, which answers Q-026's open question. **Done 2026-11-15, as a toggle** (owner:
   one key both ways, not `:join`; `ctrl+m` was asked for, but it is enter in a terminal):
   F8 on one line lays it out, F8 on a laid-out entry joins it (`jqsyntax.Join`: a break
   becomes one space, nothing just inside a bracket; a comment keeps its break, so an entry
   with comments joins as far as it can and F8 then lays it out again). The cursor stays on
   its token. On an empty line F8 brings the last line run, laid out. The editor's
   `Rewriter` is the hook: a key that changes the entry, where a `Handler` only prints.
   `:fmt` still prints without touching the line. FuzzLayout holds Join too (same tokens,
   stable, parses); it found a comment carried by a `\` over a lone `\r`, which a `\n`
   after it would carry on again, so the break after one is `\r`.

   **Layout by width (owner 2026-11-18).** `:e main` then F8 on fix-dictionary ran to 132
   lines and past the terminal: every bracket with a `|` in it opened, however short, width
   was never asked, and F8 joined the entry before laying it out, losing its blank lines.
   Now `Layout(text, width)`:
   - **A group opens only when it doesn't fit** from where it starts (its own width, and
     what follows it up to where the line can break, `) as $x`), outermost first. The top
     is still a stage a line, so F8 on a one-liner still does something. A def is a group
     too: one line when it fits, else opened after its colon.
   - **A `(` or `[` holding one group hugs it**: `map({` … `})`, not two levels.
   - **A long line breaks before an operator** (`+ - * / % // and or`) in an opened group,
     a step in from its stage.
   - **The text's own lines count where they can:** a comment after code stays after it, one
     on its own line keeps it (and opens the groups around it), and a blank line is kept.
   - The owner's `if` rules stay: an `elif`, or longer than 60, opens it.
   - **Width is measured as Layout would write it** (the space beside a bracket's inside,
     `|`, `,` or an operator is Layout's, not the text's), else laying out again could
     decide otherwise: FuzzLayout found that, and now checks every input at two widths.
   - **F8 joins only what is laid out already**; anything else, a hand-written program
     included, is laid out from its own text. The width is the terminal's less the prompt,
     at most 100 (`Session.Cols`, `LayoutWidth`); 80 when unknown, as in tests.

   fix-dictionary's main (36 lines as written) is now 89 lines at 80 columns and 74 at 100,
   every code line within the width; team-report's whole file is 42 lines from 38. What
   is left is the author's style rather than waste: closers hung at line ends
   (`| from_entries) as $fields`) and lines to 100. Hanging closers is the next lever, if
   use wants it.
3. **A parser: `jqsyntax.Parse`** (Q-048, below): a tree with spans, over the lexer's
   tokens, that half-typed text still parses into. **Built 2026-11-16** (below, "What was
   built"); the scope engine moves onto it later, a piece at a time.
4. **`program.Parse`** on it: units, a unit replaced, the units joined giving back every
   `examples/jq` file exactly; `scope.At` and `FuzzAt` over many lines. **`program.Parse`
   built 2026-11-17** (`internal/program`): units are found by walking main's spine in the
   tree (`a | b`, `src as $x | body`, `def …; query`), so a bind is a stage (`as $fields`)
   and a def written in main is a stage of main (`def members($depth)`), not a unit of its
   own. Where comments go: a comment starting its own line belongs to the unit below it,
   its doc if just above (`Unit.Doc`), a ruler further up (`# ---- the program ----`) too;
   a comment after code on its line, and the blank lines after, stay with the unit above;
   what is above the first unit's doc is the header. A stage after the first starts at its
   `|`. Units tile the text (`FuzzParse`), `Replace` changes one span only, and
   `testdata/examples.golden` is every example's outline. `scope.At` over many lines is
   still to do.
5. **`:load file.jq`, `:defs`, `:w`, `:arg`** (Q-032, Q-037): the defs in front of every
   line, and what each gives. **`:load`, `:defs`, `:arg` built 2026-11-17** (`bench/load.go`):
   the whole file goes in front of every line, the line after main with `
| ` (after the
   defs with `
` when there is no main), so a line is inside every `as`'s body and sees
   main's variables and the defs written in main (`$fields | length`, `members(0)`), and `.`
   is what main gives; the prompt names the file (`fix-dictionary/query.jq ❯`). Loading drops
   the stages, since `.` changed; `:push` builds on main. A file gojq doesn't parse isn't
   loaded. `:defs` is a unit a line: a def without arguments run on the document, a stage as
   main up to it, an `as` as the value it names (`$fields = object, 912 keys`); one that
   takes arguments waits for taps (step 6). `:arg name value` is `--arg`, a `case.json`
   beside the file seeds them, and an argument called `root` wins over the document's
   `$root` (the document is then reached only as `.` with nothing loaded: still OPEN).
   **`:w` built 2026-11-17** with step 7: `:w` writes the file back, `:w file` a copy (`:w!`
   over a file that is there), and `:q`, `:wq`, `:load` and ctrl+d say when there are
   unsaved edits (`:q!`, `:load!`, ctrl+d again drop them); the prompt marks them
   (`query.jq* ❯`).
6. **Taps:** each def's inputs and arguments, so Tab, checks and the context line work in a
   def's body.
7. **Editing a unit:** `:e name` puts it in the editor, enter puts it back and runs main
   again. **Built 2026-11-17, before taps** (owner: editing first), `bench/edit.go`: `:e`
   takes a def's name (or name with parameters), a bound stage's `$var`, a def in main by
   name, `main` (all its stages) or `header`; Tab after `:e` offers them; `:e` alone was the
   last again, and since 2026-11-21 is the whole program (buffer mode, below). The editor gets `Program.Editable`: the doc comment, the code, and a comment
   after it on its last line; a ruler above and the blank lines after stay put. The prompt
   is `edit name ❯`. Enter splices the text back (`Splice`) if the whole program still
   parses, and shows the unit's `:defs` line and what main now gives; if not, the error and
   the text back in the editor. Enter on an empty line, ctrl+c, or a command leaves the
   program as it was; enter never continues a line while editing (a stage ends in `as $x`).
   A line of only defs goes into the program (§20): a def of the same name and arity is
   replaced where it is, its doc kept; a new one goes after the defs, before main. A file
   with `
` line ends gets them on what is put back.
8. **Stepping** through main's stages and into defs (Q-033, Q-032): the debugger, and the
   TUI's panel (T-027). Then refactoring (Q-038): lift, inline, rename.

### Buffer mode: the whole program in the editor (agreed 2026-11-21, Q-049)

`:e name` edits one unit; buffer mode edits the whole loaded program as one text, the
experiment for how the TUI's code pane (T-029) should feel. Agreed with the owner:

- **`:e` alone opens it.** "The last unit again" goes; Tab after `:e` names the units. The
  prompt is `edit query.jq ❯`, with `*` once the text differs from the program's.
- **A window, not the whole text.** The REPL draws inline and fix-dictionary is 64 lines (89
  laid out), so the editor shows a window of lines around the cursor, sized from the
  terminal's height, with `↑ 12 more` / `↓ 30 more` where lines are hidden. Moving past an
  edge scrolls it. Built in `internal/editor`, so the TUI pane reuses it. Lifts the
  "a screenful" limit above for every entry, not only buffers. **Built 2026-11-21**
  (`editor/window.go`): the window is the terminal's height less 4 rows (the markers, the
  hint line and one spare), wrapped lines counted by the rows they take; the prompt stays on
  the first row (`. ❯ ↑ 24 more`), and an entry that fits, or a terminal of unknown height,
  is drawn whole. A finished entry prints as its window, so the transcript fits too.
  PgUp/PgDn move a window's height, the window with the cursor, as a pager does.
- **F12 dumps state** (owner 2026-11-21, after the window didn't show on first use): the
  editor's (the terminal's size and how many size messages came, lines, cursor, the window,
  history) and the host's (`Session.State`: the program loaded, what is out in the editor,
  the layout width). The editor's own action `state`, rebindable in `[keys]`.
- **Keys.** Up and down move between lines (history isn't reached from a buffer); enter breaks
  a line, as it never ran anything here; F5 runs main up to the stage the cursor's line is in
  and shows what it gives; esc puts the buffer back (spliced if the whole program parses, else
  the error and the buffer kept); ctrl+c leaves the program as it was. All through `[keys]`.
  **Built 2026-11-21** but for F5 (owner, first use: up past the top of `:e main` searched
  history for the whole unit and printed it): the host says what the entry is
  (`editor.EntryKind`: a line, a unit, the whole program). A unit or the program never walks
  history (up on the first line says so); in the program enter breaks a line, esc puts it
  back, and it isn't kept in history. What shows under the entry is cut to one row (`⏎` for
  a line break), since the window counts on it. Piped (`edit-whole.session`), the line after
  `:e` is the whole program; the file's last line break stays.
  **Running while editing** (owner 2026-11-21, org-chain in the buffer): the editor's text is
  the program, not a line after it. `Session.Program` runs the whole buffer alone and a unit
  after the program's defs, both on the document, so the context line and F5 see what the
  text does; F5 and stepping go through `Session.Peek`, never `Do`, which while editing
  takes a line as the edit put back (a step could have spliced its prefix in).
- **The context line names the unit** the cursor is in (`def members · stage 6 of 7`);
  colour, checks and Tab work as on a line, the program re-parsed as you type.
- **The text as written.** Nothing is laid out unless F8 is pressed (Q-053 is about making
  that shorter).

OPEN: whether ctrl+up/down move between units in a buffer (they step stages on a line);
whether a unit spliced back by esc shows `:defs` for every unit or only the ones changed.

### Inflate and deflate: one list of stages (proposal, owner 2026-11-19, Q-050)

Where this is going is the IDE (T-029): the program edited above the document, run up to any
point, opened up and put back. Before that, the REPL has to handle programs well, and three
things in it are each a list of stages without knowing about the others:

- the session's `:push` stages;
- a loaded program's main, split into stages by `program.Parse` (what `:defs` lists, `as $x`
  binds among them);
- the cut points ctrl+up/down step through on one line.

**Agreed: they become one system.** A pipeline is a list of stages, wherever it came from.

- **`:push` stages are main's stages.** `:push` adds a stage to the end of whatever program is
  loaded (a file, an inflated line, or nothing yet, which is an unnamed program of stages);
  `:pop` takes main's last stage back; `:reset` empties main. With nothing loaded this is what
  `:push` does today, so no habit breaks; with a file loaded it is what `:push` already does
  in effect (it builds on main), now as stages that `:defs`, `:e` and `:w` see.
- **`:inflate`** (Tab from `:in`) takes the entry on the line, or the last line run when the
  line is empty, and loads it as an unnamed program: each top-level stage a unit, so `:defs`
  lists them with what each gives, `:e` reaches any of them, and run-to-cursor works. The work
  is naming stages that aren't binds: they get numbers (`:e 3`), shown in `:defs`.
- **`:deflate`** joins main's stages back into one entry (F8's `Join`), puts it on the line
  and in history, and unloads the unnamed program. On a program loaded from a file it is
  refused, `:w` being that file's way back (OPEN: or deflate main into the line anyway, as a
  one-liner to take elsewhere).
- **Running after an edit:** a changed stage runs on the kept output of the stage before it,
  and each later stage runs again in turn; under the editor, a line per stage from there down,
  as `:defs` gives (`3 → 7 objects {name id}`, `4 → 7 strings`), so what the edit did
  downstream shows at once. A stage whose input changed and hasn't run yet is marked stale,
  which matters when a run is slow. Buffer mode (Q-049) uses the same: F5 and ctrl+up/down
  find the stage the cursor's line is in and run main up to it.
- **Only the top level.** Inside `(.[].employee | select(…) | [...])` is one stage. Going in a
  level (inflate this bracket) is Q-033's step inside, on the parser's spans; after the top
  level feels right.

**Keys bound to commands.** Built 2026-11-19 (§13, `[keys]`): any command can have a key in
the config, `f6 = ":inflate"`, without a code change; F2 is itself `f2 = ":!"` now. A
config's binding wins over a default (the proposal had it reported instead: preferences
are the point), and the defaults stay clear of Zellij, tmux and Windows Terminal (§5).

**Order:** `:inflate`/`:deflate` on `:load` from text (small); `:push` as main's stages; then
buffer mode (Q-049), which inflate makes two keystrokes from any one-liner; `[keys]` whenever
a command wants a key. **Changed 2026-11-21 (owner):** buffer mode first, on a `:load`ed
file, since that is where editing's feel is decided; inflate then feeds it one-liners.

### A parser (Q-048, owner 2026-11-15)

Everything so far reads tokens: colour, Tab, F5's cut, layout, the scope engine, and
`Unfinished`. Tokens never fail on half-typed text, which was the right start. But the
scope engine shows the strain: most of its fuzz findings were tokens standing in for
structure (the `reduce (…)` head, a space before `(`, a slice's `:`, a comment swallowing
the stages joined after it). What comes next needs the structure itself:

- **Lift, inline, rename** need what a `$x` or a name refers to: scopes, shadowing, a def's
  parameters. That is a tree with bindings.
- **Running a fragment** needs a sub-expression's exact bounds: `A | B` inside `map(…)`
  inside `{k: …}`. Q-033's bracket tree was half of a parser already.
- **Results up to the cursor** for any node is a cut of the tree; F5 grown up.
- **Taps and `program.Parse`** need the defs, top-level and nested, with their bodies' spans.

**How.** A recursive-descent parser of our own over `jqsyntax` tokens, giving a tree whose
nodes carry spans, and **error-tolerant**: half-typed text gives a tree with missing nodes
where something is still to come. gojq's own parser can't serve: its AST has no positions,
and it fails on anything unfinished. Its grammar (`parser.go.y`) is the reference:
precedence from `|` up through `,`, `//`, the assignments, `or`, `and`, comparisons and
arithmetic; postfix suffixes and `?`; `as` patterns and `?//`; `reduce`, `foreach`, `if`,
`try`, `label`, `def`; objects, string interpolation, formats.

**The oracle.** gojq's AST prints back as normalised text (`Query.String()`). On any text
gojq parses, our tree printed the same way must match it: a fuzz target over the whole
grammar, as `FuzzLex` holds the lexer to gojq. On text it doesn't parse, ours must still
give a tree, and its missing nodes must sit where `Unfinished` says something is open.

**What moves onto it, and what doesn't.** `Unfinished` and colour stay on tokens: they must
work on anything, and they are cheap. The scope engine moves onto the tree a piece at a time,
its table tests and `FuzzAt` holding it to what it does now. F5's cut and Q-033's stepping
are built on the tree from the start.

**What was built (2026-11-16).** `jqsyntax.Parse(text) *Node`, `parse.go`:

- A `Node` is a kind, a span in runes, a `Text` (name, operator, variable, literal) and its
  `Kids` in text order. The kinds follow gojq's grammar: pipe, comma, binary (by operator),
  bind (`as`, with `?//` patterns), defs and def, the terms, and a term's suffixes as one
  `postfix` node (`[term, .a, [0], [], ?]`), so "up to this suffix" is a cut of its kids.
  Patterns, object entries, a string's parts and `\( )` are nodes too; `module`, `import`
  and `include` head a `module` node.
- **Tolerant:** an operand still to come is a zero-width `missing` node (`.a | ` ends in
  one); a closer still to come (bracket, string, `end`, a def's `;`, `as`'s `|`) leaves its
  node `Open`; a token where nothing fits is `bad`, joined to what came before in a
  `broken` node. Inside a bracket, junk before its closer is skipped by the lexer's depths,
  so the tree's brackets are the lexer's.
- **The oracle holds both ways:** `Whole()` (nothing Open, Missing or Bad) is true just
  when gojq parses the text, and then the tree, made into gojq's AST (in the test), prints
  as `Query.String()` does; when gojq says "unexpected EOF", something is Open or Missing.
  Getting "both ways" took the places a parser is easily too lenient: `def` and `label`
  start only a query (`1 + def …` isn't jq), `=` and the comparisons don't chain (a refused
  operator is left for no outer level to take), `{(k)}` wants its value, `module` comes
  first, a meta is a constant, and `mod::f` names only calls and variables. `FuzzParse`
  (in CI), `TestParseWhole` for those cases, and every `examples/jq` program.
- **`:ast [expr]`** in the REPL shows the tree a node a line, with the text each spans,
  what is still to come and what doesn't fit, as `:lex` shows tokens.

**OPEN:** how the document is reached when a
program argument is called `$root`; how `:defs` sums up a def that gives many outputs.
(`:e` brings the doc comment with the def: owner, 2026-11-17.)

## 24. Where the REPL stops and the TUI starts (agreed 2026-11-21)

The REPL is a transcript: what runs scrolls into the terminal's history, newest at the
bottom. That suits its real use, the owner's day to day: quick hacking at a few pipelines
over a document (TeamCity runs, logs, configs), fast turnaround, one line or a few. It is
useful in its own right and stays so. But stepping (ctrl+up/down, F5) is exploring, not
producing: each step printed another result above, and after a few the latest is hard to
find. More debug output in the REPL makes that worse, not better.

**The line.** The REPL is one entry and one result. Anything that needs two things on screen
at once and kept there (the program, its output and the document together; a result for
every stage; a stack panel) is the TUI's, an IDE workflow (T-029 over T-003's split).

- **The REPL keeps:** a line (or a few) with a live preview; stepping and stepping inside a
  bracket (Q-033); F5; `:e name` for a unit; `:e` alone for a small fix to a whole program.
- **The TUI takes:** the code pane (T-029), the split (T-003), the scope panel (T-027),
  Q-050's "each later stage shows what it gives, stale ones marked", stepping into a def with
  taps: the debugger.
- **Buffer mode (Q-049) stops about where it is:** F5 to the cursor's stage, nothing more.
  It was the experiment for how editing feels, and it has answered most of that.
- **Q-050 shrinks** to the REPL's part, a line split into numbered stages for `:e 3`; what
  each stage gives, kept on screen, goes to T-029.
- What was built as models (the editor and its window, the parser, `program`, scope, taps)
  is already apart from the REPL, so the TUI's pane takes it up rather than starting again.

**A preview that replaces itself (Q-054).** Inline Bubble Tea redraws everything under the
prompt on each key, as the hint line already is. Stepping's result goes there, not above:
the stage reached (`stage 2 of 3 → 2 objects {name age}`) and its first lines, in the rows
the window leaves (about 10 at most, `… 412 more`), redrawn as you step. Nothing reaches the
transcript until enter. So the screen shows one current result, never a pile.
**Built 2026-11-21:** the editor's `Previews` are host actions like a Handler whose text
goes under the entry instead of above; assist puts F5 and ctrl+up/down there. The preview
stays while the cursor moves and goes when the text changes (it would be stale) or the entry
is done; it takes a third of the rows less the spare, at most 10 (`… 43 more lines`), each
line cut to one row, and the window gives the entry what is left.

**Order:** the preview (Q-054); stepping inside a bracket on the parser (Q-033); then the
REPL's features freeze, bar what daily use finds; then T-003 and T-029 in the TUI.

## 25. The TUI workbench: a plan before any code (agreed, owner 2026-11-21)

The REPL is done (§24) and in daily use. The TUI is next, and many ideas have piled up since
before the REPL existed: picking fields by moving through the tree, a table of what was
picked, output that is new JSON, the editor (and vid in it, Q-051), help on a symbol, the
pager as it is today, navigation like an LSP's, several documents. Taken one at a time as they
come, that ends in a mess. sql-cli's `ARCHITECTURE_PROBLEM.md` is the warning from the owner's
own work: three paths that change state, never in step. So this section is the plan: the
nouns first, then the rules, then an order where each step is useful alone.

### The nouns

Everything the workbench does is one of these, and each exists already in some form:

| Noun | What it is | There today |
|---|---|---|
| **Document** | a loaded JSON value, its tree, its key order | `doc`, `tree`; one only |
| **Program** | jq text, in units, with arguments | `program`, `bench` (`:load`, `:arg`) |
| **Result** | what a run gives: values, or an error and its hint | `query.Result`; the REPL turns it to text |
| **View** | how a value is looked at: tree, table, raw | tree only (`tui`) |
| **Gesture** | a key on the tree that writes jq: pick, filter, sort | none yet (R-005, Q-013, Q-015) |

### The rules

1. **The text is the truth.** A gesture writes jq into the program; it never keeps state of
   its own. Picking `Job`, `Status` and `DurationSec` in one TeamCity run writes
   `.[] | {Job, Status, DurationSec}`; unpicking edits that text. What runs is what you see,
   and it runs in plain jq (§2, §15).
2. **A result is a document.** The output pane is the same tree (or a table, or raw) over the
   result's values, so everything that works on the document (search, fold, `y`, `(` `)`)
   works on output. Pinning a result makes it a document of its own: §15's named stages,
   without inventing anything.
3. **One owner of state.** A `Workspace` holds the documents, the program, the results and
   which is focused. Panes draw from it and turn keys into requests to it; a pane never
   changes another pane. It is tested as the REPL and the tree are: `Update` with key
   messages, no terminal.
4. **The REPL and the TUI share the engine.** `bench.Session` already knows the program, the
   arguments, running, scope and checks. The TUI drives a Session as the REPL does; nothing
   about jq lives only in a front end. The one change the engine needs is to give results as
   values beside their text (`Reply.Text` is all the REPL needed).
5. **Layouts are presets, not a tiling window manager.** A few arrangements, one key to cycle
   them, any pane zoomed to full screen with one key, side by side or stacked by the
   terminal's width. The pager stays one key away.
6. **`jqv file.json` opens as it does today**: the pager, full screen. The workbench is
   something you open into, never in your way when you only want to look.
7. **Each step is dogfooded before the next** (§2), on TeamCity runs first: a big flat array,
   the commonest work-day document.

### Several documents: in the model from the start, on screen later

The Workspace holds a list of documents from the first step, a list of one at first;
choosing between them on screen comes late. Adding a list afterwards means changing
everything that assumed "the document", while starting with one costs nothing. jq already
says what a second document means: `--slurpfile orders orders.json` binds `$orders`. So the
document in focus is `.`, and every other is `$name`. That stays plain jq, and a program
written here runs with `jq --slurpfile` outside. JSON Lines (C-004) is a document of many
values, the same as a YAML file with several documents.

### Layouts

Three presets; one key cycles them, another zooms the focused pane.

```
Read (as today)                        Pick
┌ teamcity_runs.json ──────── [120] ┐  ┌ teamcity_runs.json ───────────────────────────┐
│ ▾ [120]                           │  │ ▾ [3] {15}          │ ❯ .[] | {Job, Status}   │
│ │ ▸ [0] {15}                      │  │ │ ● Job: "Start…"   │   120 rows · 2 columns  │
│ │ ▾ [3] {15}                      │  │ │ ● Status: "SUCC…" ├─────────────────────────┤
│ │ │ Job: "Start Namespace…"       │  │ │   Agent: "BLD-23" │ Job          Status     │
│ │ │ Status: "SUCCESS"             │  │ │   DurationSec: 61 │ Start Name…  SUCCESS    │
│ .[3].Status         READ   4/120  │  │ .[3].Status       PICK            table 1/120 │
└───────────────────────────────────┘  └───────────────────────────────────────────────┘

Work (the IDE, T-029)
┌ teamcity_runs.json ─────────────────────────────────────────────────────────┐
│ document         │ program: the editor, line numbers (vid later, Q-051)     │
│                  ├──────────────────────────────────────────────────────────┤
│                  │ output: tree | table | raw, a stage's preview while F5   │
├──────────────────┴──────────────────────────────────────────────────────────┤
│ the line under it: checks, the context line, errors with hints              │
└─────────────────────────────────────────────────────────────────────────────┘
```

Help on a symbol (F1), the finder and the scope panel (T-027) are panes too, opened over or
beside these and closed again, not new layouts.

### A day with TeamCity runs (what the steps add up to)

1. `jqv teamcity_runs.json`: the pager. `/FAILURE`, `z/`, `(` `)` as today.
2. On one run, space on `Job`, `Status`, `DurationSec`, `Agent`: Pick opens, the bar reads
   `.[] | {Job, Status, DurationSec, Agent}`, the output is a table of 120 rows.
3. On a `"FAILURE"`, the filter verb: `select(.Status == "FAILURE")` goes into the bar, and
   the table narrows. On the duration, sort: `sort_by(.DurationSec) | reverse`.
4. `y` on the table copies it as TSV for Teams or Excel; `:w fails.csv`; or hand it to sql-cli.
5. Wanting more, Work: the bar becomes the program pane, `group_by(.Agent) | map(…)` is
   added, F5 and stepping show each stage in the output.

All of it is jq on screen at every moment, so step 5 starts from what steps 2 and 3 wrote.

### Order, each step useful alone

0. **Groundwork, nothing new on screen.** The `Workspace` and panes, with today's tree as the
   one pane (its tests unchanged); documents as a list; Session giving results as values.
1. **Query bar and output pane** (Q-002, V-001, V-003): one line of jq, with the REPL's editor
   and everything it knows (colour, Tab, checks, the context line); output as a tree or raw,
   redrawn as you type; Pick's layout. §4's target, and the REPL with the document beside it.
2. **Picks and the table** (Q-013, V-002, V-004): space marks fields, generalised from the
   cursor (Q-006); the bar gets the projection; any flat result (an array or stream of
   objects with scalar values, picked or typed) shows as a table by itself, the tree and raw
   a key away; sort by a column (again for descending) writes `sort_by(.k)` and `| reverse`
   into the bar, so the order on screen is the program's; copy and `:w` as TSV, CSV, JSON.
3. **Gestures** (R-005, Q-015): filter where = this, sort by, group and count, each writing jq
   into the bar; the filter stack (`internal/filter` exists) narrowing the tree in place.
4. **The program pane** (T-029, T-003): the bar grows into the editor, units, `:load` and `:w`,
   F5 and stepping into the output pane, stepping inside brackets (Q-033).
5. **The debugger**: taps (§23 step 6), the scope panel (T-027), stepping into defs.
6. **Several documents on screen**: open a second, switch the tree between them, pin a result
   as one; ids followed across them as an LSP's go-to-definition (`gd` on `"E0005"` lands on
   the record whose id it is; R-007 is the same idea over lines).

Any time, when it earns its place: help as a pane (F1), vid in the editor (Q-051), jump
labels (T-011), compact rows (V-015), mouse (T-006).

**Settled (owner, 2026-11-21):**
- **Layouts and focus are on F-keys**, free in Zellij, tmux and Windows Terminal and never
  in the way of typing in the bar: F6 moves focus to the next pane, F7 cycles the layouts,
  F9 zooms the focused pane (to start; F11 is Windows Terminal's full screen, and F1, F2, F3,
  F5, F8 and F12 are the editor's already). Rebindable in `[keys]`. Not ctrl+w (kill-word in
  the editor), not tab (completion).
- **Pick opens by itself** on the first space on a field; F7 cycles away from it.
- **Output is the current result, with pins**: no back and forward. A pin keeps a result as
  a document of its own (`$name`), which is the several-documents model anyway.
- **Picks and the table come before the program pane**: they are what TeamCity work wants
  every day, and the REPL covers longer programs meanwhile.
- **Revised 2026-11-22 (§26):** picks and the table move ahead of an editable bar. The bar
  shows the jq from the start, but it can't be typed in until the editor arrives.

## 26. Picks, the table and gestures (agreed, owner 2026-11-22)

This works out §25's steps 1–3. GRID.md (2026-10-31) came before the REPL. Where it
disagrees with §25 (a Spec held as state, a read-only bar), §25 wins. Its traps (§5), the
grain (§2–3) and its timings (§8) still stand, and this section refers to them.

### The order, revised

The editor comes later. Until then the bar always **shows** the jq, written by picks and
gestures, so a rough program is built by picking alone, and editing starts from it.

0. **Groundwork** (T-030), as §25.
1. **Picks and the table** (Q-013, V-002, V-017): space lifts fields, the bar shows the jq,
   the result is a windowed table. First dogfooding stop: `teamcity_runs.json`.
2. **Gestures beside the picker** (R-005, V-018): sort, the footer, group by, filter to this
   value, drop and move a column, undo. Second stop: the TeamCity summary.
3. **The bar becomes editable** (Q-002): the REPL's editor, with all it knows. Gestures carry
   on over hand-written text wherever they can read it.
4. Then §25's steps 4–6: the program pane, the debugger, several documents.

### What picks write: one form, read back from the text

Gestures write one form, with every stage optional and the stages always in this order:

```
grain | filters | project  →  group  →  sort
```

```jq
.[] | {Job, Status, DurationSec}                                       # three picks
.[] | select(.Status == "FAILURE") | {Job, Status, DurationSec}        # = on a FAILURE
[.[] | {Job, Status, DurationSec}] | sort_by(.DurationSec) | reverse   # s, s
[.[] | {Agent, DurationSec}] | group_by(.Agent)
| map({Agent: .[0].Agent, count: length, DurationSec: (map(.DurationSec | numbers) | add // 0)})
```

The jq is the smallest that works: a stream while it can be, wrapped in `[…]` only when a
sort or a group needs an array.

**No state beside the text (§25 rule 1).** A gesture reads the bar into the form
(`pick.Read`, over gojq's AST), changes the form, and writes it back (`pick.Write`). Undo is a
stack of program texts. When the bar becomes editable, a hand-edited program still takes
gestures if it reads as the form. If it doesn't, the gesture says so rather than guess (later
it may add a stage at the end). The tests hold this in both directions: `Write(Read(t)) == t`
for every golden text, and `Read(Write(f)) == f` for random forms.

**From the cursor to a column (Q-006).** On `.[3].Job` the grain is `.[]` and the column is
`Job`. `.[3].Stats.Duration` gives `{Duration: .Stats.Duration}`, and a name that clashes takes
its parent's (`"Stats.Duration"`). Names that need quotes get them (GRID trap 18). The first
pick sets the grain to the deepest array on its path (GRID decision 2). For now, these are
refused with a message saying why:

- a pick at another grain;
- a field of an outer record beside an inner array's fields (it waits for flatten, Q-065);
- a field in no array at all ("pick a field inside an array of records").

**Space.** On a scalar field inside an array of objects, space picks it, and again unpicks
it. On a container it opens and closes as today (scalars had nothing to toggle). Picked fields
show `●` in every record, so the tree shows the picks too. The first pick opens the Pick
layout. The last unpick goes back to Read, unless the bar has been edited by hand (step 3 on).
Columns come in pick order, and `<` `>` in the table move one.

### The table: windowed from the start (V-017)

The sweet spot is 10k rows, smooth on every key; 100k should still work. So the table is
built to draw only what is on screen from day one:

- **Rows behind an interface.** `Rows{Len, Row(i)}`, over the result's values today. A paged
  or streaming source can slot in later (huge documents, C-011's lines mode, rows shown as
  they arrive as SSMS does) without touching the drawing.
- **Laid out once per result.** Columns come from the projection's order, or for a typed
  result from the keys in the order first seen (`shape.Order`, Q-010). Each column's kind
  (number, numeric text as in GRID trap 15, text, mixed) and natural width come from a sample:
  the first 1000 rows, the header and the footer, capped at a width set by an option. Widths
  don't change while scrolling.
- **Only visible rows are drawn.** Cells are formatted per frame for the rows on screen, so a
  key costs the same at 10k rows as at a million. The header and footer stay put. There is a
  row cursor and a column cursor; it scrolls sideways a whole column at a time, keeping the
  cursor's column on screen. Long cells are cut with `…`, and the cursor cell's whole value
  is on the status line.
- **Counts stay honest:** `120 rows · 3 columns · 4 ms`, and `PREVIEW` loudly when partial.
- **One table, two front ends.** `table.Render` (the REPL's `:table`) is rebuilt on the same
  layout, so the two can't drift.

Off-the-shelf tables were looked at and passed over. `bubbles/table` has no sort, no
per-column alignment and no sideways scroll. `evertras/bubble-table` sorts in Go, behind the
program's back, which breaks "the order on screen is the program's".

### The footer: one choice per column, used twice (V-018)

On a column, `t` cycles how it folds: sum, avg, min, max, count, distinct, off. The first
offer is sum for real JSON numbers and count for anything else (numeric text such as an id is
not summed by default, GRID §5). The footer is a row that stays at the bottom, and it is jq
like everything else. It runs over the result's rows only, so it never re-runs the extraction
(GRID §7), with GRID's guards against traps 8 and 9:

```jq
{DurationSec: (map(.DurationSec | numbers) | add // 0)}
```

It shows as a dim second line under the bar and is copied by a key of its own.

**Group uses the same choice.** `b` on `Agent` gives one row per agent, with `count`, and
each column folded by its footer choice. Columns with no fold drop out of the grouped rows,
and the status line says which. So `t` on DurationSec and then `b` on Agent is "total
duration per agent": two keys, with the jq on show.

### Gestures beside the picker (R-005)

These keys work when the table has focus. They are provisional, and all are free there.

| Key | What it writes |
|---|---|
| `s` | `sort_by(.c)`, again `\| reverse`, again off |
| `t` | the column's fold, in the footer and in groups |
| `b` | group by the column, again off |
| `=` | `select(.c == v)` on the cell's value; on a tree value too |
| `d` | drop the column (unpick) |
| `<` `>` | move the column |
| `u` | undo: the previous program text |
| `a` | actions: every gesture for this column, each with the jq it would write; also where the rarer ones live (count distinct, a segment of a delimited field Q-021) |

Filters carry GRID's type guards (traps 1, 2, 13, 15). The typed filter prompt (`> 50`, GRID
§6) comes after these.

### Running, off the keystroke path

- Every run is a `tea.Cmd` with a context and a generation number. A newer program cancels
  the older one, a stale result is dropped, and a run that hits the timeout says so. Nothing
  spawns a process.
- `Value()` is built on the first run and kept (GRID §10: about +90% on the tree's memory).
- At 10k rows a run takes a few ms to a few tens of ms. GRID §8 measured 59–302 ms per
  operation on 95k builds, which is fine for a discrete gesture.
- **Huge documents: not decided.** The candidate is GRID §8's preview limit (Q-064):
  `limit(n; …)` in the jq itself, so it is still what ran, with `PREVIEW · first n rows` shown
  loudly whenever a sort, group or footer would be partial. It waits for a real document that
  needs it. What it depends on, the Rows interface and asynchronous runs, is there from
  step 1.

### The screen

Read is unchanged. Pick puts the tree on the left, and on the right the bar (with the footer
line under it once there is one), the run's count and the table. Side by side at 120 columns
or more; below that, stacked with the tree on top. F9 zooms the table.

```
┌ teamcity_runs.json ──────────────────────────────────────────────────────────┐
│ ▾ [3] {15}             │ .[] | {Job, Status, DurationSec}                     │
│ │ ● Job: "Start Nam…"  │ Σ {DurationSec: (map(.DurationSec | numbers) | add)} │
│ │ ● Status: "SUCCESS"  ├─ 120 rows · 3 columns · 2 ms ────────────────────────┤
│ │   Agent: "BLD-23"    │ Job                    Status    DurationSec ▼       │
│ │ ● DurationSec: 61    │ Deploy DEV11           FAILURE         1843          │
│ │   Number: "3299"     │ Start Namespace…       SUCCESS           61          │
│ │                      │ sum                                   48211          │
│ .[3].DurationSec       PICK                                   table 1/120     │
└──────────────────────────────────────────────────────────────────────────────┘
```

### Packages

```
internal/pick    the form; Read and Write over gojq's AST; a cursor path generalised (Q-006). Pure
internal/table   Layout over Rows, windowed drawing; Render (the REPL's :table) on top of it
internal/tui     the Workspace, panes (tree, bar, table), runs as commands
internal/bench   Session gives results as values beside their text (§25 rule 4)
```

**Built 2026-11-22 (step 1, first cut).** Space on a field picks it, with `internal/pick` reading
the program back each time. The table pane (`tablepane.go`) draws a `table.Layout`, and `Model`
(`workbench.go`) arranges the panes: Read, or Pick side by side from 120 columns and stacked
below that. F6 moves focus, F7 hides the table and keeps the program, F9 zooms.

**Arrays inside arrays (owner, 2026-11-22).** A field in a record of an array inside another
array lifts from every one: `id` picked in `.prizes[0].laureates[0]` writes
`.prizes[].laureates[]? | {id}`. The form keeps the outer arrays (`Within`) beside the grain.
Every `[]` but the first is written `[]?`, so a prize with no laureates gives no rows rather
than an error. The outer records' own fields (a prize's `year` beside a laureate's `id`) are
another grain and still refused; they wait for a flatten gesture (Q-065).

**The bar is read only, and pretty (owner, 2026-11-22).** Until the editor (Q-002) the bar
shows the program, laid out by `pick.Pretty`: on one line when it fits, otherwise the grain
on a line and the columns packed under it, up to a third of the pane, ending in `…` past
that. The pretty form is still the program: its lines joined read back as the same form.

Not yet:
colour in the bar, F6 F7 F9 in `[keys]`, and the Work layout.

## 27. Gestures as stages, fitted columns, long text (agreed, owner 2026-11-22)

Picking more than one array (Nobel's prizes and laureates), filtering, and long text in a
table all came out of the first day of use. This section is how each of them is built.

### 27.1 The program is a list of stages (R-012)

The gesture engine reads the bar as stages joined by top-level `|`. Each stage is something
one gesture knows how to read and write:

```
.prizes[]  |  select(.category == "chemistry")  |  .laureates[]?  |  {year: …, id}  |  sort_by(.year)
 grain        filter                               join             project            sort
```

- **Text is still the only state** (§25 rule 1). `pick.Read` splits the bar into stages and
  recognises each one; a gesture changes only its own stage and writes the list back.
- **Freezing is a stage boundary.** A stage the engine doesn't recognise (hand-written jq,
  later from the editor) is kept word for word as an opaque, frozen stage, and new gestures
  add stages after it. "Freeze the picks, then filter" is the pick stages frozen and a
  `select` on the table's columns after them.
- **Where a filter goes depends on where it starts** (R-005). `=` on a value in the tree
  filters before the projection, so the field needn't be a column. `=` on a table cell
  filters the frozen table's rows. Both are plain `select(...)`, so the text shows which.
- **Join and index are different operations** (Q-065, Q-066). A parent's field picked beside
  a child's is a cross join: the parent's fields repeat on each child row,
  `.prizes[] as $p | $p.laureates[]? | {year: $p.year, id}`. Index is its own explicit
  gesture, "pin to [0]": one row per parent, `{year, firstname: .laureates[0].firstname}`.
  It drops the other children, so it is never inferred.

### 27.2 Columns fitted to the pane (V-019)

A fixed cap per column (40) left `id` and `share` with space they didn't use while
`motivation` was cut. `table.Layout.Fit(width)` lays columns out for the pane:

1. Each column records its widest value in the sample (`Natural`) and the width nine values
   in ten fit in (`Typical`), so one long outlier doesn't win.
2. Every column starts at what it needs, up to `Floor` (12). If that is already too wide,
   the rest is horizontal scroll.
3. Spare width is water-filled: the column short by least is made whole first, each taking at
   most an even share of what is left. First up to `Typical`, then up to `Natural`.
4. A column within 4 cells of its widest counts that as typical. Nobel's ids are mostly
   three digits and a few four, and show whole (`1065`, not `10…`).

Fit runs again only when the pane's width or the result changes. The REPL's `:table` keeps
its own `narrow` for now.

### 27.3 Long text: the cursor row opens out (V-020)

Every row is one line, which keeps the windowed table (V-017) simple at any size. The row
under the cursor opens out: each visible cell is wrapped at word boundaries to its column,
keeping newlines in strings, up to 6 lines, ending in `…` past that. Only one row has a
different height, so the window still draws only what is on screen. The status line still
has the whole value. Still to come:

- a key that opens the cell's whole value in a pane, as F9 zooms;
- a "trim quotes" gesture: Nobel's motivations have `"…"` inside the string itself, which is
  data, not JSON quoting, so `:raw` wouldn't remove them.

### 27.4 Order of work

1. Fitted widths and the cursor row opening out (V-019, V-020). **Built 2026-11-22.**
2. The stage engine with the filter gesture: `=` on a value, freezing, undo (R-012, R-005).
3. Join on a mixed pick (Q-065), then index as its own gesture (Q-066).
4. Sort, the footer and group-by as further stage types (V-018).

Steps 2 and 3 are worked out further in §28, whose order (§28.10) replaces them.

## 28. The stage cursor: what goes in, what comes out (agreed, owner 2026-11-23)

§27.1 made the program a list of stages. Using it on Nobel raised the next questions: locking
a stage and filtering after it, putting a stage in between, turning one off while hacking,
and joining a parent's fields onto each child. This section is the model for all of them,
kept small enough that adding a gesture later doesn't mean rethinking it.

### 28.1 Three pieces

1. **A pipeline of typed stages** (R-012). `pick.Form` is replaced by a list:

   ```go
   type Stage struct {
       Text string // as written: the truth
       Kind Kind   // Grain, Join, Filter, Project, Sort, Group, Index… or Opaque
       Off  bool   // turned off (§28.4)
       // the payload its kind's reader parsed
   }
   type Pipeline []Stage
   ```

   Each kind has a reader and a writer and its own round-trip tests (`Write(Read(t)) == t`);
   anything no reader knows is `Opaque`, kept word for word. A wrong or partial engine can
   therefore never lose text, and a new gesture type is a new kind, not a change to a central
   form. A binding (`.prizes[] as $p`) is a stage too; gojq parses its body as the rest of the
   pipe, and the reader flattens that back into stages.

   **Picks are one stage (2026-11-23).** The grain and the columns, `.[] | {Job, Status}`,
   are one stage of kind `Picks` though they hold a pipe: one gesture (space) writes them,
   and on that stage the tree is the document and the table the picked rows, as Pick has
   always been. They can only be the first stage, as they lift from the document.

2. **A stage cursor** (R-013). One stage is the cursor's. The tree shows what goes **into**
   it, the table what comes **out** of it (§28.2).

3. **Gestures as registered pure functions.** A gesture is a name, an `Applies(Ctx)` and an
   `Apply(Ctx) (Pipeline, error)`, where the context is the pipeline, the cursor, the shape
   the cursor's stage receives (`scope.Shapes.Of` on the stages before it, already cached by
   text), the path under the cursor and its value. From one registry come the keys (bound
   by name in `[keys]`), the `a` menu (every gesture that applies here, with the jq it would
   write), and tests with no TUI: build a context, apply, compare the text. While the keys
   are provisional the `a` menu is the main way in; use decides which gestures earn a key.

### 28.2 The cursor and the panes

- The cursor is on a stage, or on the **empty slot** after the last one. The tree shows the
  stage's input, the table its output. At the first stage the input is the document, so
  going to the top always shows the whole thing as loaded; at the slot after the last stage
  the table is the whole program's result.
- **Locking a stage is moving down** (`J`). The stages above the cursor are dim in the bar,
  the tree now browses what they give, and gestures work on that. Moving up (`K`) goes back.
  Nothing is written by moving: the cursor is view state, like the tree's cursor, and the
  program is still only its text.
- The bar shows one stage per line, the cursor's marked, the ones above it dim, ones turned
  off struck through. The status line says where you are:
  `stage 3 of 4 · in 612 laureates · out 612 rows`.

### 28.3 Where a gesture's stage goes

**To start: only on the end (owner, 2026-11-23).** Value comes from adding stages one after
another, so the first cut has no inserting:

- A gesture of the cursor stage's own kind edits it, wherever the cursor is (rule 1 below).
- Any other gesture adds a new stage **on the end**, and only from the empty slot after the
  last stage, where the tree shows the whole program's result. With the cursor further up,
  it says "go to the end to add a stage" rather than guess.
- Moving up is for looking at what each stage takes and gives, and for editing a stage of
  the gesture's kind.

So a filter on the frozen rows works from day one; a filter put before the projection waits
for inserting. The full rules, for when inserting comes (R-015), are three, and nothing else
decides it:

1. **A gesture of the cursor stage's own kind edits it.** Space on a projection picks or
   unpicks a column; `=` on a filter adds a condition with `and`; `s` on a sort cycles it.
2. **A gesture made in the tree goes just before the cursor's stage.** The tree is that
   stage's input, so the gesture shapes what you're looking at; the cursor stays, and the
   table follows. With the cursor on the projection, `=` filters records before projecting;
   with the cursor on the slot after the picks, the tree shows the rows and `=` filters
   them. §27.1's "it depends where it starts" becomes this one rule.
3. **A gesture made in the table goes just after the cursor's stage, and the cursor moves
   onto it.** The table is that stage's output, so the new stage takes it as input, and the
   table now shows the new stage's result. (To check in use: whether moving the tree as well
   feels natural.)

The first pick writes the picks stage, and the cursor lands on it, the tree still the
document. With inserting, `o` and `O` open an empty slot below or
above the cursor explicitly, to put a stage in between; an empty slot has no text and goes
when the cursor leaves it. Undo is still a stack of program texts (§26); after undo the cursor stays where it
was, moved back within the pipeline if the pipeline got shorter.

### 28.4 Turning a stage off (R-014)

While hacking you want a stage out of the pipeline without losing it. `#` on the cursor's
stage turns it off and on, and the text says so, as plain jq comments (gojq and jq both
accept them):

```jq
.prizes[]
| select(.category == "chemistry")
# | select(.year > 2000)
| {year, motivation}
```

- A stage turned off is written as `# | ` and its text; every line of it gets the `#`. The
  marker is `#` then `|`, so an ordinary comment (`# why`) is never mistaken for a stage.
  gojq drops comments, so the reader finds these lines itself before parsing the rest.
- The writer leaves the `|` off the first stage that is on, so turning off the first stage
  doesn't leave a leading `|`. With every stage off, the program is `.`.
- Turning off, like deleting (`D`), is checked (§28.5).

### 28.5 Stages depend on each other

A `select(.year > 2000)` after the projection needs `year` to be a column, and
`.prizes[] as $p` binds `$p` for every stage after it. Rather than each kind declaring what
it reads, a gesture that removes or turns off a stage makes the edit, runs `scope.Check`
over the new text, and if a later stage now breaks it refuses with the diagnostic
(`stage 4 reads .year, which stage 3 no longer gives`). Dropping a column that a later stage
uses is checked the same way. This uses what the REPL already has and costs nothing new per
gesture.

### 28.6 Guidance and bounds from the shape

The shape a stage receives already counts each place's kinds, its smallest and largest
number, and its distinct values with counts (up to a cap). A filter is offered from that
(Q-068):

| The field | The filter offers |
|---|---|
| few distinct values | a list with counts; several chosen write `IN(...)` |
| numbers | min…max shown; `>` `<` between, from the cursor's value |
| strings, many distinct | `contains`, `startswith`, `test` |
| mixed kinds or nulls | GRID's type guards first, and `!= null` |

It is the same data the REPL's completion offers after `select(.x == ` (R-006), so the
gesture prompt now and the editor's completion later read one source and can't disagree.

### 28.7 A mixed pick joins (owner)

Picking a parent's field beside a child's is a cross join by default: the parent's fields
repeat on each child, which is what people expect (an order's id on every fill).
`.prizes[] as $p | $p.laureates[]? | {year: $p.year, id}` (Q-065). Index, "pin to [0]", is
only ever explicit, from the `a` menu (Q-066).

### 28.8 Keys (provisional)

In the tree and in the table alike. alt+arrows are out: Windows Terminal and Zellij both move
between panes with them.

| Key | What it does |
|---|---|
| `J` `K` | the cursor to the next / previous stage; `J` past the last is the empty slot ("lock") |
| `o` `O` | an empty slot below / above the cursor's stage (with inserting, R-015) |
| `#` | turn the cursor's stage off, or on |
| `~` | turn the cursor's filter round, `select((c) \| not)`, or back (Q-073, built 2026-11-26) |
| `D` | delete the cursor's stage |
| `u` | undo (§26) |
| `a` | every gesture that applies here, with the jq it writes |

### 28.9 Towards the editor

One stage per line is already how the program pane will look. When the bar becomes editable
(Q-002) the stage cursor is the editor's line, "run to the cursor" is F5 as in the REPL, and
`#` is the editor's own comment. Gestures keep working on any stage they can read; text they
can't is opaque and they add stages around it. Nothing in this model changes: you just get
to type into it.

Later, an optimiser (Q-067): rewrites that do the same thing for less, offered rather than
made (a `select` that only reads kept columns moved before the projection, `[.[] | f]` as
`map(f)`, a sort whose order nothing after it uses dropped). Each rewrite is one of a fixed
set of laws known to hold in jq, which is what makes it safe; running both versions on the
document and comparing is a check on top, evidence rather than proof.

### 28.10 Order of work

1. `pick.Form` becomes `Pipeline`, bindings included, with today's behaviour and tests
   unchanged (R-012).
2. The cursor: `J` `K`, the tree showing the input and the table the output, the bar one
   stage per line, the status line (R-013).
3. `=` from the slot at the end, editing a filter where the cursor is, and undo (R-005).
4. Stages off and `D`, checked (R-014).
5. A mixed pick joins (Q-065); index from the `a` menu (Q-066).
6. The guided filter prompt (Q-068).
7. Sort, the footer and group-by as further kinds (V-018).
8. Inserting: rules 2 and 3 of §28.3, `o` `O` (R-015). When use asks for it.

**Built 2026-11-23 (steps 1–3, first cut).** `pick.Pipeline` reads the program as stages
(`Picks`, `Filter` for exactly `select(…)`, `Opaque` for the rest). It splits at top-level
pipes with the lexer, and a program it can't split safely (a pipe inside if…end or a def) is
one opaque stage. The Workspace holds the cursor and runs two programs per change, the
cursor stage's input and its output, in one command. The input comes back as a tree
(`doc.FromValues`, keys in the document's order with the picked columns first). The tree pane
swaps to it and keeps the document's tree as it was left. `J` `K` move the cursor, `=` adds
a filter on the end or into the filter under the cursor, `u` undoes, and the header says
which stage the tree is showing. A program set as text puts the cursor on its last stage.

Known gaps: the tree's status line shows a stage input's paths from its own root
(`.[0].Status` is record 0 of the stream, not of the document); unpicking a column a later
filter reads isn't checked yet (R-014); `=` in the table, `#` and `D` are still to come.

## 29. Joins to an array, and or (owner, 2026-11-24)

orgchart.json and employees_5-level_10-KB_formatted.json raised the first two steps past the
first cut of §28. Each adds one rule. The plan is still to add to the rules a little at a
time, towards bigger transformations.

### 29.1 Cross join to an array of values (Q-065, first step)

In orgchart.json each person has `direct_reports`, an array of ids. Pick the parent's fields
first (`id`, `name`), then `x` on the array, or on a value in it:

```jq
.[] | {id, name, direct_reports: .direct_reports[]?}
```

An object literal whose value gives several outputs gives an object for each, so jq does the
cross join itself: a row per report, the manager's fields on every one. It is still one
column in the picks stage, so the stage cursor, `=` and undo work on it unchanged, and the
column reads back from the text like any other (`Column.Join`).

- **Through arrays inside the record.** The join's path may pass through further arrays,
  each written `[]?`: in the employees file, `x` on a task's `technologiesUsed` beside the
  employee's name writes
  `technologiesUsed: .employee.projects[]?.tasks[]?.details.technologiesUsed[]?`, a row for
  each technology of each task of each project.
- **`[]?`, not `[]`.** A record without the array, or with null, gives no rows rather than an
  error.
- **An inner join.** A record with an empty array gives no rows: orgchart's 200 people give
  211 rows, and the people with no reports aren't in them. Keeping them with a null is a
  left join, a gesture of its own when wanted (Q-070).
- **x again** on the joined array, or a value in it, takes the join away. The array shows `●`
  after its fold marker in every record (`▸ ● direct_reports [2]`).
- **With nothing picked**, `x` sets the grain to the outermost array of records above the
  array.
- **Refused, with a reason:** a second join (two would multiply); an array outside the
  records picked. An array of records joins as §29.3 has it.

### 29.2 or in filters (Q-069)

`=` adds a condition to the filter under the cursor with `and`; `|` adds it with `or`. On the
empty slot at the end, both start a new filter. Conditions read left to right as they were
added. jq's `and` binds tighter than `or`, so brackets go in only where that would read them
otherwise:

```jq
select(.Status == "FAILURE")
select(.Status == "FAILURE" or .Status == "UNKNOWN")                      # | on UNKNOWN
select((.Status == "FAILURE" or .Status == "UNKNOWN") and .Job == "Deploy") # = on a Job
```

A run of `or` on one field is `IN(...)` written long; offering to rewrite it is the
optimiser's job (Q-067), not the gesture's.

**From the first day's use (owner, 2026-11-24).** Wanting `Agent == X or Agent == Y` on the
TeamCity runs ended in `select(.Agent == "BLD-23-Agent4") | select(.Agent == "BLD-23-Agent4")`.
At the end the tree is the result, so after one `=` only Agent4's rows could be seen, and a
second `=` wrote the same filter again. Two refusals, each saying where to go instead:

- **`|` on the end slot is refused**: "K onto the filter, where the tree shows every row going
  in". There is nothing to `or` with at the end.
- **A condition that is there already is refused**: the same filter on the end, or a term of
  the filter under the cursor (brackets opened, spacing aside).

`D` deletes the stage under the cursor (R-014), so a mistake is taken out without undoing
everything after it. The picks can't be deleted while stages follow, and deleting a filter is
always safe, as a filter keeps the rows' shape. Checking what later stages read of anything
else still waits for scope.Check (§28.5).

### 29.3 Cross join to an array of records (Q-065, second step, owner 2026-11-24)

In nobel_prize.json each prize has `laureates`, an array of records. Pick the prize's fields
(`year`, `category`), then `x` on `laureates`, or on one laureate. It joins **empty**: a row
for each laureate with only the prize's columns, and nothing of the laureate's until you
pick it (owner's choice over bringing in every field: predictable, and as `x` on values
does). Space on a field inside a laureate then puts it in the inner object; space on a
prize's field still goes in the outer one:

```jq
.prizes[] | {year, category} + (.laureates[]? | {firstname, surname})
```

- **One stage, read back from its text.** `pick.Form` has a `Sub`: the arrays from the record
  to the joined records (as `Column.Join`), and the columns lifted from each. `Read` takes
  `{outer} + (.path[]? | {inner})` and nothing looser, checked by writing it back.
- **Names kept apart.** `+` keeps the right's value for a key both have, so an inner field
  whose name the outer columns have is named with the array in front: an order's `id` and
  a fill's `id` give `{id} + (.fills[]? | {"fills.id": .id, qty})`.
- **Marked as values are.** The array shows `●` in every record, and a picked field in every
  laureate. `x` again on the array, or on a laureate, takes the join and its fields away.
- **Through arrays inside the record**, as §29.1: `x` on an employee's `projects` writes
  `{name: .employee.name} + (.employee.projects[]? | {})`.
- **Still one join at a time**, of either kind. A field in an array inside a laureate (a
  further level) is refused as another grain, as before. A mixed array (records and values)
  and an array of arrays are refused with a reason.
- **Inner, as §29.1:** a prize with no laureates gives no rows (left join is Q-070).

## 30. Where gestures stop and the editor starts (proposal, owner 2026-11-24)

After `=`, `|` and the join, the next asks are not, `<` `>` (a duration, a timestamp), and
"contains". Each could be a gesture, a prompt or the editor, and there is a fine line where a
gesture gets too complex to be worth having. This is the line, to be tried in use.

**The rule: a gesture chooses, it doesn't compose.** A gesture takes its value from the cursor
and at most one key for the operator. Once more than a value would be typed, the gesture
writes the jq around it and hands over that one line to edit.

### 30.1 Pure gestures: the value is the cursor's

| Key on a value | Writes |
|---|---|
| `=` | `.Status == "FAILURE"` (built, §28) |
| `!` | `.Status != "FAILURE"` (Q-071, built 2026-11-26) |
| `>` `<` | `.DurationSec > 61`, the cursor's value the bound (Q-072, built 2026-11-26) |

- **Type guards.** jq orders null < false < true < numbers < strings < arrays < objects, so
  `.DurationSec > 61` lets any string through and `.DurationSec < 61` every null. A
  comparison carries GRID's guard: `select((.DurationSec | type) == "number" and
  .DurationSec > 61)`, and `"string"` for a string value. **Built (2026-11-26) with one
  change:** the guard goes in only where it is needed, when some record going in has
  another kind there or lacks the field. TeamCity's `DurationSec` has nulls, so it gets one;
  `Started` is a string in every run, so `.Started > "…"` stands alone. A second comparison
  on the same filter (K onto it, then `>` on another row's value) makes a range, and the
  guard isn't written twice: `G and .DurationSec < 610.0 and .DurationSec > 12.0`. On a
  boolean or null it says to use `=`. Strictly above and below only; `>=` waits on use.
- **Timestamps** compare as text: ISO-8601 in one format and one offset sorts by time, so
  `.Started > "2026-10-27T05:30:29+00:00"` is right when the values share that form. Mixed
  offsets or formats need `fromdateiso8601` or the like, which is the editor's.
- **`!` is `=` turned round** (built). At the end it adds `select(.Agent != "BLD-24-Agent7")`;
  on a filter stage it adds the value with and, so `!`, then K onto the filter and `!` on
  another agent, leaves out two
  (`.Agent != "a" and .Agent != "b"`). A record without the field passes, as null isn't the
  value. A value and its opposite in one filter (`.Status == "X"` beside `.Status != "X"`)
  is refused, as nothing (or with or, everything) would pass. `!=` needs no type guard, as
  `==` doesn't.
- **Not of a whole filter** is `~` on a filter stage, `select(c)` ↔ `select((c) | not)`
  (Q-073, built 2026-11-26), separate from `!` on a value. Agent = a and Status = finished,
  then `~`, is every run but the finished ones on a: `select((.Agent == "a" and .Status ==
  "finished") | not)`. The brackets go round and and or, which jq doesn't need (the pipe
  binds loosest) but a reader does; one condition gets none (`.a == 1 | not`). `~` again
  takes the not and its brackets off. A condition added after with `=` brackets the negated
  part, since `A | not and B` would read as `A | (not and B)`. Anywhere but on a filter it
  says to K onto one.
- **The key clash.** §26 planned `<` `>` to move a table column. Either they mean "compare" in
  the tree and "move" in the table, or the move goes elsewhere. To settle in use. For now
  they compare in the tree only; the table doesn't bind them.

### 30.2 Gestures that ask for one value: a prefilled line (Q-074)

The gesture writes the whole condition, with the cursor on the literal:

- `>` with a shift (or from the `a` menu) on DurationSec: `.DurationSec > 61`, the `61`
  selected, type `300`;
- contains on a Job: `.Job | contains("Stop Namespace - DEV3-Notifier")`, the text there to
  cut down to `"DEV3"`; startswith and test the same way.

Q-068's guidance goes here: min…max for numbers, the distinct values with counts for codes.
This line is the REPL's editor (`internal/editor`) over one condition, with its colour, Tab
and checks, so the editor arrives a literal at a time before it arrives as the program pane
(Q-002). What the line gives must read back as a condition, or it is kept as an opaque stage.

### 30.3 The editor

Anything with its own structure, such as `test("…"; "i")`, `map`, `reduce`, or a group with
its own fold, is written in Q-002's editable bar. Stages keep working around it: text no
gesture reads is an opaque stage, and gestures add after it (§27.1).

### 30.4 To find out in use

Whether `>` `<` on the cursor's own value ("longer than this run") is enough most of the
time, or the number is nearly always typed. If typed, the prefilled line (30.2) comes before
more pure gestures.

## 31. Gestures without a table: the grain apart from the picks (proposal, owner 2026-11-25)

The owner's ask: open a document and send it through jq steps by gesture, seeing the output
at each stage, with no table, say a `=` next to a field straight away, and edit the code in
the end. Today space must pick fields first, because picks are both the grain (what a record
is) and the columns. A table needs both; transforming a document needs only the first.

### 31.1 What already works without a table

- Stages are generic (§28.1): picks, filter and opaque text.
- On the end slot the tree is the result (§28.2), so the output of each stage is already a
  tree to read and gesture on.
- F7 hides the table and keeps the program.

What ties it to the table is a rule, not the model: picks may only be the first stage, and
`=` on the document is refused ("pick fields first") as nothing has said what a record is.

### 31.2 The proposal: separate the grain from the picks

1. **A path stage** (Q-075): a gesture on an array node says "these are my records" and
   adds `.jobs[]` or `.build.steps[]` as a stage of its own kind. The tree shows those
   records, and every later gesture reads them. `=` already takes its keys from the tree's
   records (`pick.Field`), so it works there without picks.
2. **Picks as an ordinary stage** (Q-077): `{Job, Status}` is a shape on whatever records come
   in, after a path stage or a filter; space picks from the tree the cursor's stage reads.
   Today's `.[] | {Job, Status}` is a path stage and picks written as one.
3. **The table is a view, not a stage** (V-021): a stage's output that is records with columns
   can be shown as a table; anything else is shown as a tree.

### 31.3 `=` straight on the document (Q-076)

With no picks, `=` takes the nearest array of records round the value as the grain and writes
two stages: `.jobs[] | select(.Status == "FAILURE")`. Open a file, `=` next to a value, and
the output is there. A value in an array of scalars writes `select(. == v)`.

### 31.4 To take care over

- **Drilling in or keeping the shape.** `.jobs[] | select(…)` gives the records;
  `.jobs |= map(select(…))` gives the document with fewer jobs (Q-078). Drilling in is the
  default, as with the cross join (§27.1); keeping the shape is a later gesture or the
  editor's.
- **Keys.** The path gesture needs a free key: enter and the arrows are the tree's, `<` `>`
  are taken for compare (Q-072). To settle in use.
- **The editor.** Every stage is a short line of jq, so the read-only colour code panel
  (§26's "colour in the bar", later Q-002) shows these pipelines as it shows table ones, and
  editing starts from text the gestures wrote in a form the user knows.

### 31.5 Order of work

1. The path stage, and `=` on the document working out the grain; the result in the tree.
2. Picks after a path stage.
3. Keeping the shape, if use asks for it.

Waits on the owner's use of §28 to §30 at work first.

## 32. Two tools on one engine: the builder and the IDE (agreed, owner 2026-11-26)

Thinking about §31 brought out a confusion: gestures writing a program, and an editor for a
program written by hand, pull against each other. A gesture that rewrites the line you are
typing gets in the way. They are two tools, not one, and rule 2 of §25 ("a result is a
document; pinning a result makes it a document of its own") is how they meet.

### 32.1 The two tools

| | **The builder** (gestures, the table) | **The IDE** (the editor, T-029) |
|---|---|---|
| For | a question about data you don't know yet | a program you write on purpose, many statements |
| The truth | the text the gestures write | the text you type |
| Does | project, filter, compare, fold, group | edit, take apart into stages, run to the cursor, help, checks |
| Gestures | write the program | never write the program |

The REPL has shown what the IDE should be: colour, checks, Tab, F5 to run to the cursor,
ctrl+up/down through the stages, `:e` on a def, help on a symbol. The editor brings these into
a pane (T-029) over the REPL as its console. Recipes (R-) are the IDE's skeletons, not gestures.

### 32.2 The inspector: the builder on a pinned result (T-031)

In the IDE, a key lifts the output at the cursor (a stage, or run to the cursor) into a
scratch document, and opens the builder on it: tree, table, picks, filters, sorts, folds. The
gestures write the inspector's own program, a micro program on that one value, and nothing
else. Closing the inspector throws it away; the program in the editor is as it was, and no
jqv state has leaked into it. The one way back is deliberate: a key copies the inspector's jq
(to the clipboard, or into the editor at the cursor as text you then own), never applied on
its own.

So it is a debugger's watch window that can slice: look at what stage 4 of a long program
gives, as a table, filtered, summed, then go back to the code.

### 32.3 What they share

- `bench.Session` and the Workspace (§25): running, stages, scope, checks, one owner of state.
- The stage cursor (§28): in the builder it walks gesture stages; in the IDE it is "run to
  here".
- The table as a view, not a stage (V-021): what lets the inspector show any value without a
  picks stage written into anyone's program.

### 32.4 Order of work

1. **The builder goes on** (owner): everything here is the inspector later, so nothing is
   wasted, and none of it must fit round code typed by hand.
   - `<` `>` on the cursor's value with type guards (Q-072); negating a filter (Q-073), which
     gives `!= "agent-1"` as `=` then not, or its own key if use asks.
   - The footer and folds, then group-by (V-018).
   - A running sum (V-022): a cumulative column, per group (a fill's running qty per order).
     It needs an array, not a stream, the question §31 raised; after the folds.
2. **The code pane** (T-029), the IDE.
3. **The inspector** (T-031), the builder opened from the IDE on a pinned result.

**Order changed (owner, 2026-12-01).** The builder answers the questions it was built for,
and the REPL has worked out what the editor should be, so the code pane comes next (§35).
The folds, running sums and deltas (V-018, V-022 to V-024) wait. They are the inspector's
later, so nothing built so far is wasted. Row sources in a gutter (§34) were done first, as
a small fix from use.

§31 (gestures with no table) is still a builder question, and waits on use as it said.

## 33. The tree and the table follow each other (proposal, owner 2026-11-26, T-032)

Like VS Code's "reveal in explorer": moving down the table moves the tree to the record the
row came from, and moving in the tree shows that record's row in the table.

### 33.1 Where a row came from

Row *i* is record *i* only in the simplest case: a filter drops rows, and a cross join gives
one record several. So each row needs its **source path**. The stages make that cheap. The
grain is always a path expression (`.[]`, `.prizes[]`, `.laureates[]?`), so the run that
fills the table binds it once:

```jq
path(.[]) as $src | getpath($src) | {Job, Status} | select(.Status != "SUCCESS") | {row: ., src: $src}
```

A jq variable lives through every later stage that works a row at a time (picks, filters,
joins, opaque text), so each row comes back knowing it came from `.[37]`, or
`.[3].laureates[1]` after a join (the join's own path added to the grain's). Only this run
carries `$src`. The program on show, copied and handed back, is untouched: the text is still
the truth (§25 rule 1).

A stage that gathers rows (`group_by`, `[…]`, `reduce`) leaves them no one source. Tracking
switches off there, and the status line says so.

### 33.2 How it behaves

- **Table → tree.** The tree's cursor goes to the row's record, opening what it must, and
  onto the cell's field when the column is a plain pick (`Status` → `.[37].Status`).
- **Tree → table.** In a record, its row is marked, or its first row after a join. A record a
  filter dropped says so: `.[12]: left out by stage 2`. That is a small "why isn't this row
  here?" debugger. Finding the stage means running the stages one by one on the record, a
  few short runs only when asked.
- **With the stage cursor** (§28.2), the tree shows the stage's input, not the document, and
  the same mapping holds between that input and the stage's output.
- **A key toggles it**, like VS Code's tracking. On by default, to check in use. The key is
  to settle under §5's rules.
- **Cost.** One run gives the paths alongside the rows, so following the cursor is a lookup,
  not a run, and stays off the keystroke path (§26).

### 33.2a Built: table → tree (2026-11-28)

- **The run.** `pick.Pipeline.Tracked(n)` writes the first *n* stages as
  `path(GRAIN) as $__jqv_src | getpath($__jqv_src) | {…} | stage… | {row: ., src: $__jqv_src}`
  and `pick.Untrack` splits the outputs back into rows and sources (`Run.Srcs`). The stages
  are joined unbracketed: `|` binds loosest, so `.a, .b` and a binding stage (`.x as $p`)
  still take the wrapping as theirs, and the variable reaches the end. The workspace runs
  this for both the table's run and the tree's input run; the program on show is untouched.
  On the VWAP document it costs about 0.4 ms over 990 rows.
- **When it is off.** Only a program starting with picks has a grain to bind. Every stage
  after the picks works a row at a time by construction (a pipe can't reach back round the
  rows to gather them), so "a stage that gathers" (§33.1) can only be a program that doesn't
  start with picks. Then the table's status line says `not tracked: the program doesn't
  start with picks`.
- **Only from the table.** The tree follows while the table has focus (and on `f6` into it,
  and on a new result while there), never while picking in the tree, so `space` doesn't
  send the tree to row 1. It peeks as the finder does: what it opened for one row it closes
  on the next, and a key to the tree hands what is open over to the user.
- **Where it lands.** On the document (stage cursor on the picks): the record at the source
  path, then the column's `Path` in it. A joined column, or a sub-join's column, lands on the
  outer record for now (the join's own path is to come, §33.1). With the tree showing a
  stage's input: at the end slot, the rows are the tree's values one for one; on a stage,
  the value going in with the same source, preferring an equal value (a filter keeps rows
  whole), and on it the column's key.
- **The key: `f8`**, beside `f6` `f7` `f9`, the workbench's pane keys; also `:set track` /
  `:set notrack` and `track = false` in config.toml. A flag option may now default on.
- **Still to come:** tree → table (the row marked, or `left out by stage 2`). The join's own
  path in the source was built 2026-12-01 (§34).

### 33.3 The worked example: a VWAP order's fills (owner 2026-11-26)

`testdata/production_vwap_final.json` is 3320 order events in one array: a client order, its
algo parent `ALGO_001` (990 events) and 350 slices (1339 events), linked by
`parent_order_id`. Picks on `order_type`, `snapshot_time`, `event_type`, `filled_quantity`,
`remaining_quantity`, `average_price` and `participation_pct`, then `=` on `ALGO_PARENT`, show
the fills coming in: `filled_quantity` climbing to 1,903,437 of 2,000,000 and
`average_price`, the running VWAP, from about 650.09 to 649.64. (The order_type column has to
be picked, as filters come after the picks.)

With tracking on, `j` down the grid walks the tree through those raw events one by one, and
`l` across onto `average_price` puts the tree on that field of the record. Reading a table
and checking it against the data it came from becomes one movement, not two panes kept in
step by hand.

The same document gives the computations to cross-check (V-018, V-022, V-023, V-024): the
slices' last events summed come to the parent's 1,903,437 exactly, but their VWAP
(Σ qty×price / Σ qty) is 649.63987 against the parent's 649.64085, about 0.15 bp apart. That
is what a check is for, and it is the first test those folds get.

### 33.4 Later

The inspector (§32.2) maps the same way between a stage's output in the IDE and its input.

## 34. Where each row came from: the source gutter (built, owner 2026-12-01, V-028)

From use: after `x` there was no way to tell which record a row came from, or which element
of the joined array. Row numbers on screen don't help, because a filter drops rows and a
join repeats a record. The tracked run (§33.2a) already knows each row's record, so the table
shows it.

### 34.1 The join's own path

A row's source is now two paths (`pick.Source`): `Record`, the record's path in the
document, and `Join`, the path of the joined element inside that record (nil without a
join). The tracked run binds the join's array the way it binds the grain, so both reach the
end of the program:

```jq
# a join to records: .prizes[] | {year} + (.laureates[]? | {firstname})
path(.prizes[]) as $__jqv_src | getpath($__jqv_src) | {year} as $__jqv_out
  | path(.laureates[]?) as $__jqv_join | getpath($__jqv_join) | $__jqv_out + {firstname}
  | {row: ., src: $__jqv_src, join: $__jqv_join}

# a join to values: .[] | {id, direct_reports: .direct_reports[]?}
path(.[]) as $__jqv_src | getpath($__jqv_src)
  | path(.direct_reports[]?) as $__jqv_join | {id, direct_reports: getpath($__jqv_join)}
  | {row: ., src: $__jqv_src, join: $__jqv_join}
```

These give the same rows in the same order as the program on show; the tests check that
against the plain program, after later stages too. The program on show doesn't change
(§25 rule 1).

Tracking uses this: on a joined column the tree lands on the element itself
(`.[0].direct_reports[2]`, `.prizes[0].laureates[1].firstname`). The outer columns still land
on the record's own fields.

### 34.2 The gutter

- **What it shows.** The index into each array on the way down, outermost first, joined by
  `·`: `37` for `.[37]`, `3·1` for `.prizes[3].laureates[1]` or for `.[3].direct_reports[1]`.
  The header is `src`. The labels are dim, so they read as chrome rather than data.
- **No sources.** When a program can't be tracked (it doesn't start with picks), the rows
  are numbered from 1 under the header `row`. The header says which kind of number it is.
- **A view, not a stage.** Nothing goes into the program. For a row number in the output,
  to rank or filter on, use ordinality (V-025), which writes jq.
- **Option.** `:set index` / `:set noindex` and `index = false` in config.toml. On by
  default. The columns are fitted again around the gutter when it changes.

### 34.3 Later

- The cursor row's whole source as a jq path in the status line (`.prizes[3].laureates[1]`),
  for `y` to copy.
- Tree → table (§33.2) can use the same sources to mark the row of a record or element.

## 35. The code pane: first slice (plan, owner 2026-12-01, T-029)

The next session starts on the IDE (§32): the code pane, beside the tree and the table. The
REPL has already tried out most of what it needs (Q-049 buffer mode, F5 and ctrl+up/down to
run to the cursor, checks, Tab, the context line, F8 layout), so this first slice is mostly
putting that into a pane, with little new design.

### 35.1 The Work layout

The third layout from §25, beside Read and Pick: three panes, **code · tree · table**. A
starting arrangement, to settle in use:

```
┌ code (program.jq) ──────┬ tree ───────────────┐
│ def fills: …            │ ▸ [0] {…}           │
│ .[]                     │   [1] {…}           │
│ ▸| select(.type == …)   │                     │
│ | {id, qty}             ├ table ──────────────┤
│                         │ src id    qty       │
│                         │   3 A-17  1200      │
└─────────────────────────┴─────────────────────┘
```

F6 moves focus round all three panes, F7 switches layouts, F9 zooms the pane with focus. F8
stays tracking.

### 35.2 First slice

1. **Load.** `:load file.jq` (as the REPL's) or `jqv -f prog.jq data.json` puts a program in
   the code pane, read into units by `internal/program`. `:w` writes it back. `*` in the
   pane's title until it is written.
2. **Edit.** The `internal/editor` buffer in a pane: line numbers, scrolling, colour from
   `jqsyntax`, the checks' marks. The keys are the REPL's buffer mode for now. Vi mode is
   Q-051's job later.
3. **Run to the cursor.** F5 runs main up to the stage the cursor is in, as the REPL's F5
   does. The result goes to the workspace, the same `Run` the builder gives, so the tree and
   table panes show it with no changes. Inside a def it runs the def on its input (the taps
   of Q-032), or says that isn't done yet.
4. **No gestures write the code.** The builder's keys are off while the code pane is in
   charge (§32.1). The inspector (T-031) comes later.

### 35.3 To find out

- **The tree.** Does it show the document, or the input of the cursor's stage, as the stage
  cursor does (§28.2)? The latter is likely, as it is the debugger's view.
- **The table.** Rows are tracked only when main starts with picks. A hand-written program
  usually doesn't, so the table shows `row` numbers. Could the grain be found from the
  program's first `.xs[]` instead?
- **shift+enter.** Bubble Tea v1 on Windows has no key that breaks a line everywhere (T-028).
  The REPL's buffer mode uses enter. A full pane may make the v2 migration worth doing.
- **The REPL.** Does it sit under the panes as a console (T-029's PowerShell ISE picture),
  or stay its own program for now?

## 36. The viewer: a value read whole (built, owner 2026-12-02, T-009)

From daily use on a Solace message scraper (`testdata/devops-message.json`, redacted): a
message's `payloadBase64` and `payload` are long, and the tree's row and the table's cell cut
them. Wrapping in the tree itself would make one row many and the tree hard to move about, so
the value opens on its own instead.

- **`enter` on a value** in the tree, or on a cell in the table, opens the viewer over the
  panes: a title (`.payloadBase64 · string · 868 chars`), the text, and a status line. `enter`
  did nothing on a value before; on an object or array it still toggles.
- **Wrapped hard** at the width, as base64 has no spaces to wrap at; tabs as four spaces.
  `j` `k` `ctrl+d` `ctrl+u` `ctrl+f` `ctrl+b` `g` `G` scroll, as in the help (T-033). Only the
  lines on screen are drawn; the wrapping is made once for a width.
- **`b` decodes base64, `J` lays JSON out**, each a toggle and one over the other, so
  `payloadBase64` reads as the document it carries: `b` then `J`. JSON is laid out with its
  keys in the order written (§1). Either is refused, with the reason on the status line,
  when the text won't take it: `not base64`, `decodes to 312 bytes that aren't text`,
  `not JSON: …`. On opening, the status line says which would work (`b decodes it · J lays it
  out`), so they are found without the help.
- **`Y` copies what is on show**, decoded and laid out when it is; `y` the path. In the table
  `y` and `Y` work on the cell directly. A cell's path is the document's, found through the
  row's source (§33, §34) when the cell is a value there as it is; a value the program made
  has none, and `y` says so.
- **Later:** a decoded JSON payload opened as a document of its own, tree and picks and all, is
  the inspector's scratch document (T-031). `/` inside the viewer, when a payload is long
  enough to want it.

## 37. The prelude: transforming the document before anything is picked (owner 2026-12-03, Q-082)

Every gesture so far works on rows: picks lift them from the document as loaded, and filters,
joins and sorts follow. Some transformations come before any of that. A message whose body is
JSON in a string (learn/08) has to be decoded before anything in the body can be picked, and
outside jqv that means running jq first and loading its output, which loses the step: the
program no longer reproduces the result from the file.

### 37.1 What a prelude is

A **prelude** is the stages at the head of the program that keep the document a document:
they reshape it, and give exactly one value. They are recognised from the text, like every
other stage kind:

- an update or assignment, `PATH |= f` or `PATH = f`: `.payload |= fromjson`,
  `.[].payload |= (fromjson? // .)`;
- a merge onto the document, `. + {…}`: `. + {payloadJson: (.payload | fromjson)}`;
- a deletion, `del(…)`: `del(.payloadBase64)`.

Only leading stages count: once something else comes, the rest is rows.

### 37.2 How it works

1. **The prelude's output is the document the rest sees.** The workspace runs it once on the
   loaded document, off the keystroke path, and keeps its one value as a derived document.
   The tree shows that, so browsing, search, the viewer and picks all work on the decoded
   body. The stages after it run on it, and row tracking (§33) is relative to it.
2. **The text is still the truth.** The program is the prelude and the stages, joined by
   pipes: `.payload |= fromjson | {type, ping: .payload."<Message>k__BackingField"."$nrbfTypeName"}`.
   Undo goes back through prelude changes as through any other.
3. **One value or it is refused.** A prelude that gives several values, or none, or fails,
   leaves the document as it was and says why.
4. **The header says a prelude is on:** `jqv  devops-message.json  ·  prelude: .payload |= fromjson`.

### 37.3 The first gesture: decode (Q-081)

`@` on a string in the document (not on a stage's input) that reads as JSON writes
`PATH |= fromjson`; on one that is base64 of JSON, `PATH |= (@base64d | fromjson)`. The tree
reloads with the string now the object it held, the cursor on it. `@` on that object again
takes the decode away. The path is the cursor's, with each array index made `[]`: on
`.[3].payload` in a file of messages, `.[].payload |= (fromjson? // .)`, every message's
payload decoded and a payload that isn't JSON left as it was (learn/08). `@` is jq's sign for
its formats (`@base64d`, `@csv`); it is free in the tree.

Decoding in place is the default. Keeping the string beside the decoded body,
`. + {payloadJson: …}`, is a later choice for when use asks for it.

### 37.4 Built (2026-12-03), and its limits

`pick.SplitPrelude` and `pick.IsPrelude` read the prelude from the text, and `pick.Decode`
writes `@`'s stage. The Workspace keeps the prelude apart from the stages: it runs it once on
the loaded document (`preludeMsg`), keeps the one value as the document `Doc()` gives, and
runs the stages on that. The tree pane swaps to it and lands back on the path it was on.
`Text()` is the whole program, prelude first, and undo steps back through prelude changes.
Tested on `devops-message.json` (decode, base64, undo, `@` again) and `devops-messages.json`,
three messages: `@` on one payload decodes all of them, and picks from the decoded bodies give
`.[].payload |= (fromjson? // .) | .[] | {namespace, "$nrbfTypeName": .payload."<Message>k__BackingField"."$nrbfTypeName"}`.

Building it found a bug in key quoting. `encoding/json` escapes `<` `>` `&` for HTML, so the
path to `<Message>k__BackingField` came out as `."\u003cMessage\u003ek__BackingField"`, in the
status line, in `y`, and in what picks wrote. `doc.Quote` writes keys as they are, and paths,
picks, shape briefs and Tab all use it.

- **A lone object isn't records.** `devops-message.json` is one message, and picks want an
  array of records, so on it `@` decodes and the tree shows the body, but space still refuses
  (Q-083).
- **A payload that stays a string beside ones that decoded.** `(fromjson? // .)` leaves a
  payload that isn't JSON as text. A pick through it, `.payload.x`, then fails on that
  message, in jqv as in jq. Picks through a mixed place need a guard or `?` (with GRID's
  traps), later.
- **Key order inside a decoded body** is gojq's, sorted, as the body was a string when the
  document's key order was read.
- **The REPL** reads the same program, so `:wq` hands back the prelude with the rest. The
  REPL has no tree to decode from, so `@` is the TUI's.
- More prelude gestures, such as delete a field, rename and keep beside, are the same mechanism:
  each writes one recognised stage at the head.
