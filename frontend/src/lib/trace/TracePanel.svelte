<script lang="ts">
  import { formatMs, formatRoundSpeed, formatSeconds, formatSpeed } from "../format";
  import { t } from "../i18n";
  import { THROUGHPUT_MS, WARMUP_MS } from "../measure/speedtest";
  import { areaPath, indexAt, linePath, roundUp, xOf, yOf, type Plot } from "./plot";
  import { TRACE_INTERVAL_MS, type Curves } from "./trace";

  interface Props {
    direction: "download" | "upload";
    curves: Curves | undefined;
    maxPing: number;
  }

  const { direction, curves, maxPing }: Props = $props();

  const HEIGHT = 196;
  const POINTS = THROUGHPUT_MS / TRACE_INTERVAL_MS;
  const WARMUP = WARMUP_MS / TRACE_INTERVAL_MS;
  const TICKS = [0, THROUGHPUT_MS / 2, THROUGHPUT_MS];

  let width = $state(0);
  let pointed = $state<number>();

  const speeds = $derived(curves?.speed ?? []);
  const pings = $derived(curves?.ping ?? []);
  const speedPlot = $derived<Plot>({
    width,
    top: 18,
    bottom: 110,
    points: POINTS,
    max: roundUp(Math.max(0, ...speeds)),
  });
  const pingPlot = $derived<Plot>({
    width,
    top: 138,
    bottom: 172,
    points: POINTS,
    max: maxPing,
  });
  const warmup = $derived(speeds.slice(0, WARMUP + 1));
  const measured = $derived(speeds.slice(WARMUP));

  const length = $derived(Math.max(speeds.length, pings.length));
  const index = $derived(
    pointed === undefined || length === 0
      ? undefined
      : indexAt(pointed, speedPlot, length),
  );
  const readout = $derived.by(() => {
    if (index === undefined) return "";
    const speed = speeds[index];
    const ping = pings[index];
    return [
      formatSeconds((index + 0.5) * TRACE_INTERVAL_MS),
      speed !== undefined && formatSpeed(speed),
      ping !== undefined && formatMs(ping),
    ]
      .filter(Boolean)
      .join(" · ");
  });

  function anchor(tick: number): "start" | "middle" | "end" {
    if (tick === 0) return "start";
    return tick === THROUGHPUT_MS ? "end" : "middle";
  }
</script>

<figure class={direction}>
  <figcaption>
    <span>{t[direction]}</span>
    <span class="readout">{readout}</span>
  </figcaption>
  <div bind:clientWidth={width}>
    <svg
      {width}
      height={HEIGHT}
      role="img"
      aria-label={t.trace[direction]}
      onpointermove={(event) => (pointed = event.offsetX)}
      onpointerdown={(event) => (pointed = event.offsetX)}
      onpointerleave={() => (pointed = undefined)}
    >
      {#each [speedPlot, pingPlot] as { top, bottom } (top)}
        <path class="grid" d="M0 {top}H{width}M0 {bottom}H{width}" />
      {/each}

      <g class="warmup">
        <path class="area" d={areaPath(warmup, speedPlot)} />
        <path class="line" d={linePath(warmup, speedPlot)} />
      </g>
      <path class="area" d={areaPath(measured, speedPlot, WARMUP)} />
      <path class="line" d={linePath(measured, speedPlot, WARMUP)} />
      <path class="line ping" d={linePath(pings, pingPlot)} />

      {#if speedPlot.max > 0}
        <text x="0" y={speedPlot.top - 6}>{formatRoundSpeed(speedPlot.max)}</text>
      {/if}
      <text x="0" y={pingPlot.top - 6}>
        {t.ping}{pingPlot.max > 0 ? `, ${formatMs(pingPlot.max)}` : ""}
      </text>
      {#each TICKS as tick (tick)}
        <text
          x={(tick / THROUGHPUT_MS) * width}
          y={HEIGHT - 6}
          text-anchor={anchor(tick)}
        >
          {tick / 1000} s
        </text>
      {/each}

      {#if index !== undefined}
        {const x = $derived(xOf(index, speedPlot))}
        {const speed = $derived(speeds[index])}
        {const ping = $derived(pings[index])}
        <path class="cursor" d="M{x} {speedPlot.top}V{pingPlot.bottom}" />
        {#if speed !== undefined}
          <circle cx={x} cy={yOf(speed, speedPlot)} r="4" />
        {/if}
        {#if ping !== undefined}
          <circle class="ping" cx={x} cy={yOf(ping, pingPlot)} r="4" />
        {/if}
      {/if}
    </svg>
  </div>
</figure>

<style>
  figure {
    min-width: 0;
    margin: 0;
  }

  figcaption {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: 0 0.75rem;
    margin-bottom: 0.25rem;
    font-size: 0.875rem;
  }

  .readout {
    color: var(--muted);
    font-variant-numeric: tabular-nums;
  }

  .download {
    --curve: var(--download);
  }

  .upload {
    --curve: var(--upload);
  }

  svg {
    display: block;
    touch-action: pan-y;
  }

  path {
    fill: none;
  }

  .grid {
    stroke: var(--line);
  }

  .line {
    stroke: var(--curve);
    stroke-width: 2;
    stroke-linejoin: round;
    stroke-linecap: round;
  }

  .area {
    fill: var(--curve);
    opacity: 0.15;
  }

  .warmup {
    opacity: 0.4;
  }

  .line.ping {
    stroke: var(--ink);
    stroke-width: 1.5;
  }

  .cursor {
    stroke: var(--muted);
  }

  circle {
    fill: var(--curve);
  }

  circle.ping {
    fill: var(--ink);
  }

  text {
    fill: var(--muted);
    font-size: 12px;
  }
</style>
