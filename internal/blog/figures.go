package blog

// renderFigure returns CSP-safe pure HTML markup for a known article diagram ID.
// All visuals avoid inline style attributes and SVG elements to satisfy Markdown and CSP rules.
func renderFigure(id string) (string, bool) {
	switch id {
	case "perf-pipeline":
		return perfPipelineHTML, true
	case "core-pinning":
		return corePinningHTML, true
	case "ffi-bench":
		return ffiBenchHTML, true
	case "bitwise-shift":
		return bitwiseShiftHTML, true
	case "elf-sections":
		return elfSectionsHTML, true
	case "dwarf-lookup":
		return dwarfLookupHTML, true
	default:
		return "", false
	}
}

const perfPipelineHTML = `<figure class="figure-study figure-pipeline" data-figure="perf-pipeline" data-step="1" aria-label="PR #355 regression to PR #415 optimization workflow">
  <div class="pipe-stage">
    <div class="pipe-card pipe-trace">
      <div class="pipe-head">
        <span class="pipe-title">WORKFLOW</span>
        <span class="pipe-status tabular">
          <span class="s-step s-1">01/04</span>
          <span class="s-step s-2">02/04</span>
          <span class="s-step s-3">03/04</span>
          <span class="s-step s-4">04/04</span>
        </span>
      </div>
      <div class="pipe-body">
        <div class="pipe-row pipe-r1"><span class="pipe-ln">1</span><span class="pipe-code">PR #355 symlink check</span><span class="pipe-eq" aria-hidden="true"><i></i><i></i><i></i></span></div>
        <div class="pipe-row pipe-r2"><span class="pipe-ln">2</span><span class="pipe-code">perf stat -C 0-7</span><span class="pipe-eq" aria-hidden="true"><i></i><i></i><i></i></span></div>
        <div class="pipe-row pipe-r3"><span class="pipe-ln">3</span><span class="pipe-code">perf record + flamegraph</span><span class="pipe-eq" aria-hidden="true"><i></i><i></i><i></i></span></div>
        <div class="pipe-row pipe-r4"><span class="pipe-ln">4</span><span class="pipe-code">PR #415 fix + GCE A/B</span><span class="pipe-eq" aria-hidden="true"><i></i><i></i><i></i></span></div>
      </div>
      <div class="pipe-foot">
        <span class="pipe-foot-left">SYSCALLS <span class="dot-meter meter-syscalls" aria-hidden="true"><i></i><i></i><i></i><i></i><i></i><i></i><i></i><i></i><i></i><i></i><i></i><i></i></span></span>
        <span class="pipe-foot-right">
          <span class="s-step s-1">19 syscalls/miss</span>
          <span class="s-step s-2">18 readlink + 1 statx</span>
          <span class="s-step s-3">44.86% in static</span>
          <span class="s-step s-4">1 statx/miss</span>
        </span>
      </div>
    </div>

    <div class="pipe-link" aria-hidden="true"><span class="pipe-dot"></span></div>

    <div class="pipe-card pipe-visual">
      <div class="vis-panel s-step s-1">
        <div class="pipe-head">
          <span class="pipe-title">THROUGHPUT CLIFF</span>
          <span class="pipe-badge badge-bad tabular">-36.15%</span>
        </div>
        <div class="pipe-body vis-body">
          <div class="chart-down" aria-hidden="true">
            <span class="bar-col"><i></i></span>
            <span class="bar-col"><i></i></span>
            <span class="bar-col"><i></i></span>
            <span class="bar-col"><i></i></span>
            <span class="bar-col"><i></i></span>
            <span class="bar-col"><i></i></span>
            <span class="bar-col"><i></i></span>
          </div>
          <p class="vis-caption tabular">baseline 359,801 -> 229,716 req/s</p>
        </div>
        <div class="pipe-foot">
          <span class="pipe-foot-left">CI · #355</span>
          <span class="pipe-foot-right tabular">p99 3.61 ms</span>
        </div>
      </div>

      <div class="vis-panel s-step s-2">
        <div class="pipe-head">
          <span class="pipe-title">HARDWARE COUNTERS</span>
          <span class="pipe-badge badge-warn tabular">IPC 0.70 -&gt; 0.98</span>
        </div>
        <div class="pipe-body vis-body">
          <div class="chart-counters" aria-hidden="true">
            <div class="ctr-row"><span class="ctr-lbl">cycles/req</span><span class="ctr-track"><i class="ctr-b1"></i></span><span class="ctr-val tabular">+97%</span></div>
            <div class="ctr-row"><span class="ctr-lbl">insns/req</span><span class="ctr-track"><i class="ctr-b2"></i></span><span class="ctr-val tabular">+175%</span></div>
            <div class="ctr-row"><span class="ctr-lbl">branches</span><span class="ctr-track"><i class="ctr-b3"></i></span><span class="ctr-val tabular">+184%</span></div>
          </div>
          <p class="vis-caption tabular">124,394 cyc/req · syscall loop 3x longer</p>
        </div>
        <div class="pipe-foot">
          <span class="pipe-foot-left">PERF STAT</span>
          <span class="pipe-foot-right tabular">cache miss 2.84%</span>
        </div>
      </div>

      <div class="vis-panel s-step s-3">
        <div class="pipe-head">
          <span class="pipe-title">CPU FLAMEGRAPH</span>
          <span class="pipe-badge badge-warn tabular">44.86% STATIC</span>
        </div>
        <div class="pipe-body vis-body">
          <div class="mini-flame" aria-hidden="true">
            <div class="fl-frame fl-5">__x64_sys_readlink · 24.17%</div>
            <div class="fl-frame fl-4">fs::canonicalize · 36.19%</div>
            <div class="fl-frame fl-3">resolve_allowed · 38.13%</div>
            <div class="fl-frame fl-2">StaticFiles::on_request · 44.86%</div>
            <div class="fl-frame fl-1">rapira-io · 100%</div>
          </div>
        </div>
        <div class="pipe-foot">
          <span class="pipe-foot-left">HOT PLATEAU</span>
          <span class="pipe-foot-right tabular">18 readlink/miss</span>
        </div>
      </div>

      <div class="vis-panel s-step s-4">
        <div class="pipe-head">
          <span class="pipe-title">STONKS · PR #415</span>
          <span class="pipe-badge badge-good tabular">↗ +22.44%</span>
        </div>
        <div class="pipe-body vis-body">
          <div class="chart-up" aria-hidden="true">
            <span class="bar-col"><i></i></span>
            <span class="bar-col"><i></i></span>
            <span class="bar-col"><i></i></span>
            <span class="bar-col"><i></i></span>
            <span class="bar-col"><i></i></span>
            <span class="bar-col"><i></i></span>
            <span class="bar-col"><i></i></span>
          </div>
          <p class="vis-caption tabular">451,472 req/s CI · 720k local</p>
        </div>
        <div class="pipe-foot">
          <span class="pipe-foot-left">CI · #415</span>
          <span class="pipe-foot-right tabular">p99 2.80 ms · 0 write locks</span>
        </div>
      </div>
    </div>
  </div>

  <div class="pipe-steps" role="tablist" aria-label="Optimization stages">
    <button type="button" class="pipe-step" role="tab" data-figure-step="1" aria-selected="true"><span class="step-num">1</span><span class="step-label">REGRESSION</span></button>
    <button type="button" class="pipe-step" role="tab" data-figure-step="2" aria-selected="false"><span class="step-num">2</span><span class="step-label">PERF STAT</span></button>
    <button type="button" class="pipe-step" role="tab" data-figure-step="3" aria-selected="false"><span class="step-num">3</span><span class="step-label">FLAMEGRAPH</span></button>
    <button type="button" class="pipe-step" role="tab" data-figure-step="4" aria-selected="false"><span class="step-num">4</span><span class="step-label">FIX PR #415</span></button>
  </div>
</figure>
`

const corePinningHTML = `<figure class="figure-study figure-pinning" data-figure="core-pinning" data-mode="unpinned" aria-label="OpenTelemetry benchmark unpinned versus pinned CPU cores">
  <div class="pin-header">
    <div class="pin-tabs" role="tablist" aria-label="CPU core placement">
      <button type="button" class="pin-tab" role="tab" data-figure-mode="unpinned" aria-selected="true">Unpinned (inverted)</button>
      <button type="button" class="pin-tab" role="tab" data-figure-mode="pinned" aria-selected="false">Pinned (0-7 vs 19,20,25-30)</button>
    </div>
    <p class="pin-caption">
      <span class="m-unpinned">Cross-CCD migration hides tracing cost</span>
      <span class="m-pinned">Disjoint cores restore true cost order</span>
    </p>
  </div>

  <div class="pin-topo" aria-hidden="true">
    <div class="topo-group">
      <span class="topo-label">CCD 0 (0-7)</span>
      <span class="topo-cores ccd-0"><i></i><i></i><i></i><i></i><i></i><i></i><i></i><i></i></span>
    </div>
    <div class="topo-group">
      <span class="topo-label">CCD 1 (19,20,25-30)</span>
      <span class="topo-cores ccd-1"><i></i><i></i><i></i><i></i><i></i><i></i><i></i><i></i></span>
    </div>
    <div class="topo-legend">
      <span><i class="lg-srv"></i>rapira</span>
      <span><i class="lg-cli"></i>wrk</span>
    </div>
  </div>

  <div class="pin-chart" role="table" aria-label="OpenTelemetry tracing benchmark">
    <div class="pin-row pin-head" role="row">
      <span role="columnheader">Mode</span>
      <span role="columnheader">Throughput (req/s)</span>
      <span role="columnheader" class="col-r">Delta</span>
      <span role="columnheader" class="col-r">p99</span>
    </div>
    <div class="pin-row pin-row-a" role="row">
      <span class="pin-lbl" role="cell">OTel disabled</span>
      <span class="pin-track" role="cell"><span class="pin-bar"><span class="pin-fill"></span></span><span class="pin-num tabular"><span class="m-unpinned">382,276</span><span class="m-pinned">575,417</span></span></span>
      <span class="pin-delta tabular col-r" role="cell">0.00%</span>
      <span class="pin-p99 tabular col-r" role="cell"><span class="m-unpinned">n/a</span><span class="m-pinned">484 us</span></span>
    </div>
    <div class="pin-row pin-row-b" role="row">
      <span class="pin-lbl" role="cell">always_off</span>
      <span class="pin-track" role="cell"><span class="pin-bar"><span class="pin-fill"></span></span><span class="pin-num tabular"><span class="m-unpinned">406,691</span><span class="m-pinned">560,268</span></span></span>
      <span class="pin-delta tabular col-r" role="cell"><span class="m-unpinned pin-bad">+6.39%</span><span class="m-pinned">-2.63%</span></span>
      <span class="pin-p99 tabular col-r" role="cell"><span class="m-unpinned">n/a</span><span class="m-pinned">699 us</span></span>
    </div>
    <div class="pin-row pin-row-c" role="row">
      <span class="pin-lbl" role="cell">always_on</span>
      <span class="pin-track" role="cell"><span class="pin-bar"><span class="pin-fill"></span></span><span class="pin-num tabular"><span class="m-unpinned">437,198</span><span class="m-pinned">516,811</span></span></span>
      <span class="pin-delta tabular col-r" role="cell"><span class="m-unpinned pin-bad">+14.37%</span><span class="m-pinned pin-accent">-10.18%</span></span>
      <span class="pin-p99 tabular col-r" role="cell"><span class="m-unpinned">n/a</span><span class="m-pinned">1.01 ms</span></span>
    </div>
  </div>
</figure>
`

const ffiBenchHTML = `<figure class="figure-study figure-ffi" data-figure="ffi-bench" data-mode="time" aria-label="PHP 7.4 FFI benchmark comparing Rust, C++, Go, and native PHP">
  <div class="pin-header">
    <div class="pin-tabs" role="tablist" aria-label="Benchmark metric">
      <button type="button" class="pin-tab" role="tab" data-figure-mode="time" aria-selected="true">Execution time (s)</button>
      <button type="button" class="pin-tab" role="tab" data-figure-mode="speedup" aria-selected="false">Speedup vs PHP</button>
    </div>
    <p class="pin-caption">
      <span class="m-time">1,000,000 calls to Fib(12) · lower is faster</span>
      <span class="m-speedup">Relative throughput vs native PHP 7.4</span>
    </p>
  </div>

  <div class="ffi-lanes" aria-hidden="true">
    <div class="ffi-lane"><span class="ffi-lane-lbl">Direct C ABI</span><span class="ffi-hop">PHP</span><span class="ffi-arrow">-&gt;</span><span class="ffi-hop">libffi</span><span class="ffi-arrow">-&gt;</span><span class="ffi-hop ffi-hop-fast">Rust / C++</span></div>
    <div class="ffi-lane"><span class="ffi-lane-lbl">Runtime hop</span><span class="ffi-hop">PHP</span><span class="ffi-arrow">-&gt;</span><span class="ffi-hop">libffi</span><span class="ffi-arrow">-&gt;</span><span class="ffi-hop ffi-hop-warn">cgocallback</span><span class="ffi-arrow">-&gt;</span><span class="ffi-hop">Go</span></div>
  </div>

  <div class="pin-chart" role="table" aria-label="PHP FFI Fib(12) results">
    <div class="pin-row pin-head ffi-head" role="row">
      <span role="columnheader">Target</span>
      <span role="columnheader"><span class="m-time">Time (s)</span><span class="m-speedup">Speedup</span></span>
      <span role="columnheader" class="col-r">ABI</span>
    </div>
    <div class="pin-row ffi-row-rust" role="row">
      <span class="pin-lbl" role="cell">Rust (cdylib)</span>
      <span class="pin-track" role="cell"><span class="pin-bar"><span class="pin-fill ffi-fill-good"></span></span><span class="pin-num tabular"><span class="m-time">0.32 s</span><span class="m-speedup">27.0x</span></span></span>
      <span class="pin-p99 tabular col-r" role="cell">C ABI</span>
    </div>
    <div class="pin-row ffi-row-cpp" role="row">
      <span class="pin-lbl" role="cell">C++ (-O3)</span>
      <span class="pin-track" role="cell"><span class="pin-bar"><span class="pin-fill ffi-fill-good"></span></span><span class="pin-num tabular"><span class="m-time">0.35 s</span><span class="m-speedup">24.7x</span></span></span>
      <span class="pin-p99 tabular col-r" role="cell">C ABI</span>
    </div>
    <div class="pin-row ffi-row-go" role="row">
      <span class="pin-lbl" role="cell">Go (cgo)</span>
      <span class="pin-track" role="cell"><span class="pin-bar"><span class="pin-fill ffi-fill-warn"></span></span><span class="pin-num tabular"><span class="m-time">5.07 s</span><span class="m-speedup">1.7x</span></span></span>
      <span class="pin-p99 tabular col-r" role="cell">cgocall</span>
    </div>
    <div class="pin-row ffi-row-php" role="row">
      <span class="pin-lbl" role="cell">PHP 7.4</span>
      <span class="pin-track" role="cell"><span class="pin-bar"><span class="pin-fill ffi-fill-muted"></span></span><span class="pin-num tabular"><span class="m-time">8.68 s</span><span class="m-speedup">1.0x</span></span></span>
      <span class="pin-p99 tabular col-r" role="cell">Zend VM</span>
    </div>
  </div>
</figure>
`

const bitwiseShiftHTML = `<figure class="figure-study figure-bitwise" data-figure="bitwise-shift" data-step="1" aria-label="Bitwise AND prefix shift walkthrough for m=9 and n=12">
  <div class="pipe-card bit-card">
    <div class="pipe-head">
      <span class="pipe-title">PREFIX SHIFT · [9, 12]</span>
      <span class="pipe-status tabular">
        <span class="s-step s-1">shift = 0</span>
        <span class="s-step s-2">shift = 1</span>
        <span class="s-step s-3">shift = 2</span>
        <span class="s-step s-4">shift = 3 · MATCH</span>
        <span class="s-step s-5">result = 8</span>
      </span>
    </div>

    <div class="bit-stage">
      <div class="bit-panel s-step s-1">
        <div class="bit-row"><span class="bit-lbl tabular">m = 9</span><span class="bit-cells"><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-keep">1</i><i class="b-drop">0</i><i class="b-drop">0</i><i class="b-drop">1</i></span></div>
        <div class="bit-row"><span class="bit-lbl tabular">n = 12</span><span class="bit-cells"><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-keep">1</i><i class="b-drop">1</i><i class="b-drop">0</i><i class="b-drop">0</i></span></div>
        <p class="vis-caption tabular">mr &lt; nr (9 &lt; 12) · lower 3 bits differ across range</p>
      </div>
      <div class="bit-panel s-step s-2">
        <div class="bit-row"><span class="bit-lbl tabular">mr = 4</span><span class="bit-cells"><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-keep">1</i><i class="b-drop">0</i><i class="b-drop">0</i></span></div>
        <div class="bit-row"><span class="bit-lbl tabular">nr = 6</span><span class="bit-cells"><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-keep">1</i><i class="b-drop">1</i><i class="b-drop">0</i></span></div>
        <p class="vis-caption tabular">mr &gt;&gt;= 1, nr &gt;&gt;= 1 · 4 &lt; 6, shift again</p>
      </div>
      <div class="bit-panel s-step s-3">
        <div class="bit-row"><span class="bit-lbl tabular">mr = 2</span><span class="bit-cells"><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-keep">1</i><i class="b-drop">0</i></span></div>
        <div class="bit-row"><span class="bit-lbl tabular">nr = 3</span><span class="bit-cells"><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-keep">1</i><i class="b-drop">1</i></span></div>
        <p class="vis-caption tabular">mr &gt;&gt;= 1, nr &gt;&gt;= 1 · 2 &lt; 3, one bit left</p>
      </div>
      <div class="bit-panel s-step s-4">
        <div class="bit-row"><span class="bit-lbl tabular">mr = 1</span><span class="bit-cells"><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-match">1</i></span></div>
        <div class="bit-row"><span class="bit-lbl tabular">nr = 1</span><span class="bit-cells"><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-match">1</i></span></div>
        <p class="vis-caption tabular">mr == nr (1 == 1) · stop loop, common prefix found</p>
      </div>
      <div class="bit-panel s-step s-5">
        <div class="bit-row"><span class="bit-lbl tabular">1 &lt;&lt; 3</span><span class="bit-cells"><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-dim">0</i><i class="b-match">1</i><i class="b-zero">0</i><i class="b-zero">0</i><i class="b-zero">0</i></span></div>
        <p class="vis-caption tabular">9 &amp; 10 &amp; 11 &amp; 12 = 8 (binary 00001000)</p>
      </div>
    </div>

    <div class="pipe-foot">
      <span class="pipe-foot-left">COMPLEXITY</span>
      <span class="pipe-foot-right tabular">O(log n) · 3 shifts</span>
    </div>
  </div>

  <div class="pipe-steps bit-steps" role="tablist" aria-label="Bit shift steps">
    <button type="button" class="pipe-step" role="tab" data-figure-step="1" aria-selected="true"><span class="step-num">1</span><span class="step-label">START</span></button>
    <button type="button" class="pipe-step" role="tab" data-figure-step="2" aria-selected="false"><span class="step-num">2</span><span class="step-label">&gt;&gt; 1</span></button>
    <button type="button" class="pipe-step" role="tab" data-figure-step="3" aria-selected="false"><span class="step-num">3</span><span class="step-label">&gt;&gt; 2</span></button>
    <button type="button" class="pipe-step" role="tab" data-figure-step="4" aria-selected="false"><span class="step-num">4</span><span class="step-label">&gt;&gt; 3</span></button>
    <button type="button" class="pipe-step" role="tab" data-figure-step="5" aria-selected="false"><span class="step-num">5</span><span class="step-label">&lt;&lt; 3 = 8</span></button>
  </div>
</figure>
`

const elfSectionsHTML = `<figure class="figure-study figure-elf" data-figure="elf-sections" data-mode="default" aria-label="Go ELF binary sections across default, -w, and -s ldflags">
  <div class="pin-header">
    <div class="pin-tabs" role="tablist" aria-label="Linker flag preset">
      <button type="button" class="pin-tab" role="tab" data-figure-mode="default" aria-selected="true">Default (24.82 MiB)</button>
      <button type="button" class="pin-tab" role="tab" data-figure-mode="w" aria-selected="false">-ldflags=&quot;-w&quot; (21.00 MiB)</button>
      <button type="button" class="pin-tab" role="tab" data-figure-mode="s" aria-selected="false">-ldflags=&quot;-s&quot; (19.10 MiB)</button>
    </div>
    <p class="pin-caption tabular">
      <span class="m-default">37 sections · full debug &amp; symbols</span>
      <span class="m-w">-3.82 MiB (-4.01 MB) · DWARF stripped</span>
      <span class="m-s">-5.72 MiB (-6.00 MB) · DWARF + symtab stripped</span>
    </p>
  </div>

  <div class="elf-bar" aria-hidden="true">
    <span class="elf-seg seg-text">.text</span>
    <span class="elf-seg seg-rodata">.rodata</span>
    <span class="elf-seg seg-pcln">.gopclntab</span>
    <span class="elf-seg seg-dwarf">.zdebug_*</span>
    <span class="elf-seg seg-sym">.sym</span>
  </div>

  <div class="elf-statuses">
    <span class="elf-badge">Delve: <strong class="m-default badge-txt-good">OK</strong><strong class="m-w badge-txt-bad">No DWARF</strong><strong class="m-s badge-txt-bad">No DWARF</strong></span>
    <span class="elf-badge">Go stack traces: <strong class="badge-txt-good">OK (.gopclntab)</strong></span>
    <span class="elf-badge">ELF .symtab: <strong class="m-default badge-txt-good">Kept</strong><strong class="m-w badge-txt-good">Kept</strong><strong class="m-s badge-txt-bad">Stripped</strong></span>
  </div>

  <div class="pin-chart elf-table" role="table" aria-label="ELF section breakdown">
    <div class="pin-row pin-head" role="row">
      <span role="columnheader">Section group</span>
      <span role="columnheader" class="col-r">Size</span>
      <span role="columnheader" class="col-r">Status</span>
    </div>
    <div class="pin-row" role="row">
      <span class="pin-lbl" role="cell">[1] .text + [3] .rodata</span>
      <span class="tabular col-r" role="cell">13.32 MiB</span>
      <span class="col-r badge-txt-good" role="cell">Kept</span>
    </div>
    <div class="pin-row" role="row">
      <span class="pin-lbl" role="cell">[15] .gopclntab</span>
      <span class="tabular col-r" role="cell">5.46 MiB</span>
      <span class="col-r badge-txt-good" role="cell">Kept</span>
    </div>
    <div class="pin-row elf-row-dwarf" role="row">
      <span class="pin-lbl" role="cell">[24]-[32] .zdebug_* + gdb</span>
      <span class="tabular col-r" role="cell">3.82 MiB</span>
      <span class="col-r" role="cell"><span class="m-default badge-txt-good">Kept</span><span class="m-w badge-txt-bad">Removed</span><span class="m-s badge-txt-bad">Removed</span></span>
    </div>
    <div class="pin-row elf-row-sym" role="row">
      <span class="pin-lbl" role="cell">[35] .symtab + [36] .strtab</span>
      <span class="tabular col-r" role="cell">1.90 MiB</span>
      <span class="col-r" role="cell"><span class="m-default badge-txt-good">Kept</span><span class="m-w badge-txt-good">Kept</span><span class="m-s badge-txt-bad">Removed</span></span>
    </div>
  </div>
</figure>
`

const dwarfLookupHTML = `<figure class="figure-study figure-dwarf" data-figure="dwarf-lookup" aria-label="Mapping DWARF DW_AT_low_pc address 0x44f930 to objdump disassembly">
  <div class="pipe-stage">
    <div class="pipe-card pipe-trace">
      <div class="pipe-head">
        <span class="pipe-title">DWARF · DW_TAG_subprogram</span>
        <span class="pipe-status tabular">go1.12.6</span>
      </div>
      <div class="pipe-body dwarf-body">
        <div class="dwarf-line"><span class="dwarf-k">DW_AT_name</span><span class="dwarf-v">main.main</span></div>
        <div class="dwarf-line dwarf-hi"><span class="dwarf-k">DW_AT_low_pc</span><span class="dwarf-v tabular">0x44f930</span></div>
        <div class="dwarf-line"><span class="dwarf-k">DW_AT_high_pc</span><span class="dwarf-v tabular">0x44f932</span></div>
        <div class="dwarf-line"><span class="dwarf-k">DW_AT_frame_base</span><span class="dwarf-v">call_frame_cfa</span></div>
      </div>
      <div class="pipe-foot">
        <span class="pipe-foot-left">.zdebug_info</span>
        <span class="pipe-foot-right tabular">external: 1</span>
      </div>
    </div>

    <div class="pipe-link" aria-hidden="true"><span class="pipe-dot"></span></div>

    <div class="pipe-card pipe-trace">
      <div class="pipe-head">
        <span class="pipe-title">OBJDUMP -D · x86_64</span>
        <span class="pipe-status tabular">RIP</span>
      </div>
      <div class="pipe-body dwarf-body">
        <div class="dwarf-line"><span class="dwarf-k tabular">0044f930</span><span class="dwarf-v">&lt;main.main&gt;:</span></div>
        <div class="dwarf-line dwarf-hi"><span class="dwarf-k tabular">44f930</span><span class="dwarf-v">90 nop</span></div>
        <div class="dwarf-line dwarf-hi"><span class="dwarf-k tabular">44f931</span><span class="dwarf-v">c3 retq</span></div>
        <div class="dwarf-line"><span class="dwarf-k tabular">44f932..3f</span><span class="dwarf-v">cc int3 (padding)</span></div>
      </div>
      <div class="pipe-foot">
        <span class="pipe-foot-left">.text</span>
        <span class="pipe-foot-right tabular">2 bytes body</span>
      </div>
    </div>
  </div>
</figure>
`
