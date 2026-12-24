package blog

// renderFigure returns CSP-safe pure HTML markup for a known article diagram ID.
// All visuals avoid inline style attributes and SVG elements to satisfy Markdown and CSP rules.
func renderFigure(id string) (string, bool) {
	switch id {
	case "perf-pipeline":
		return perfPipelineHTML, true
	case "core-pinning":
		return corePinningHTML, true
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
      <button type="button" class="pin-tab" role="tab" data-figure-mode="pinned" aria-selected="false">Pinned (0-7 vs 19-30)</button>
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
      <span class="topo-label">CCD 1 (19-30)</span>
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
      <span class="pin-delta tabular col-r">0.00%</span>
      <span class="pin-p99 tabular col-r"><span class="m-unpinned">n/a</span><span class="m-pinned">484 us</span></span>
    </div>
    <div class="pin-row pin-row-b" role="row">
      <span class="pin-lbl" role="cell">always_off</span>
      <span class="pin-track" role="cell"><span class="pin-bar"><span class="pin-fill"></span></span><span class="pin-num tabular"><span class="m-unpinned">406,691</span><span class="m-pinned">560,268</span></span></span>
      <span class="pin-delta tabular col-r"><span class="m-unpinned pin-bad">+6.39%</span><span class="m-pinned">-2.63%</span></span>
      <span class="pin-p99 tabular col-r"><span class="m-unpinned">n/a</span><span class="m-pinned">699 us</span></span>
    </div>
    <div class="pin-row pin-row-c" role="row">
      <span class="pin-lbl" role="cell">always_on</span>
      <span class="pin-track" role="cell"><span class="pin-bar"><span class="pin-fill"></span></span><span class="pin-num tabular"><span class="m-unpinned">437,198</span><span class="m-pinned">516,811</span></span></span>
      <span class="pin-delta tabular col-r"><span class="m-unpinned pin-bad">+14.37%</span><span class="m-pinned pin-accent">-10.18%</span></span>
      <span class="pin-p99 tabular col-r"><span class="m-unpinned">n/a</span><span class="m-pinned">1.01 ms</span></span>
    </div>
  </div>
</figure>
`
