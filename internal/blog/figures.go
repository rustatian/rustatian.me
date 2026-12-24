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
        <span class="pipe-title">PIPELINE TRACE</span>
        <span class="pipe-status">
          <span class="s-step s-1">REGRESSION</span>
          <span class="s-step s-2">PERF STAT</span>
          <span class="s-step s-3">FLAMEGRAPH</span>
          <span class="s-step s-4">FIXED</span>
        </span>
      </div>
      <div class="pipe-body">
        <div class="pipe-row pipe-r1"><span class="pipe-ln">1</span><span class="pipe-code">PR #355 symlink containment</span><span class="pipe-eq" aria-hidden="true"><i></i><i></i><i></i></span></div>
        <div class="pipe-row pipe-r2"><span class="pipe-ln">2</span><span class="pipe-code">perf stat -C 0-7 cycles/req +97%</span><span class="pipe-eq" aria-hidden="true"><i></i><i></i><i></i></span></div>
        <div class="pipe-row pipe-r3"><span class="pipe-ln">3</span><span class="pipe-code">StaticFiles::on_request 44.86%</span><span class="pipe-eq" aria-hidden="true"><i></i><i></i><i></i></span></div>
        <div class="pipe-row pipe-r4"><span class="pipe-ln">4</span><span class="pipe-code">canonicalize -&gt; 18 readlink/miss</span><span class="pipe-eq" aria-hidden="true"><i></i><i></i><i></i></span></div>
        <div class="pipe-row pipe-r5"><span class="pipe-ln">5</span><span class="pipe-code">PR #415 metadata probe + cached root</span><span class="pipe-eq" aria-hidden="true"><i></i><i></i><i></i></span></div>
      </div>
      <div class="pipe-foot">
        <span class="pipe-foot-left">SYSCALLS <span class="dot-meter meter-syscalls" aria-hidden="true"><i></i><i></i><i></i><i></i><i></i><i></i><i></i><i></i><i></i><i></i><i></i><i></i></span></span>
        <span class="pipe-foot-right">
          <span class="s-step s-1">19 syscalls/miss</span>
          <span class="s-step s-2">18 readlink + 1 statx</span>
          <span class="s-step s-3">44.86% CPU share</span>
          <span class="s-step s-4">1 statx/miss</span>
        </span>
      </div>
    </div>

    <div class="pipe-link" aria-hidden="true"><span class="pipe-dot"></span></div>

    <div class="pipe-card pipe-node">
      <div class="pipe-head">
        <span class="pipe-title">RAPIRA DISPATCHER</span>
        <span class="pipe-sub">c3d-highcpu-16</span>
      </div>
      <div class="pipe-body pipe-node-body">
        <div class="s-step s-1">
          <p class="pipe-state"><span class="state-dot state-bad" aria-hidden="true"></span>229,716 req/s</p>
          <p class="pipe-detail">p99 3.61 ms · cache miss path</p>
        </div>
        <div class="s-step s-2">
          <p class="pipe-state"><span class="state-dot state-warn" aria-hidden="true"></span>260,093 req/s</p>
          <p class="pipe-detail">124,394 cyc/req · +175% insns</p>
        </div>
        <div class="s-step s-3">
          <p class="pipe-state"><span class="state-dot state-warn" aria-hidden="true"></span>38.13% resolve_allowed</p>
          <p class="pipe-detail">RwLock write + Box::pin on miss</p>
        </div>
        <div class="s-step s-4">
          <p class="pipe-state"><span class="state-dot state-ok" aria-hidden="true"></span>451,472 req/s</p>
          <p class="pipe-detail">p99 2.80 ms · PR #415 verified</p>
        </div>
      </div>
      <div class="pipe-foot">
        <span class="pipe-foot-left">DELTA <span class="dot-meter meter-delta" aria-hidden="true"><i></i><i></i><i></i><i></i><i></i><i></i><i></i><i></i><i></i><i></i><i></i><i></i></span></span>
        <span class="pipe-foot-right">
          <span class="s-step s-1">-36.15%</span>
          <span class="s-step s-2">-38.9% local</span>
          <span class="s-step s-3">3 extra costs</span>
          <span class="s-step s-4">+22.44%</span>
        </span>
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
