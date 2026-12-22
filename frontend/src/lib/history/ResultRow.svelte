<script lang="ts">
  import { ApiError, getTrace, type Result } from "../api";
  import { formatMs, formatTime, splitMs, splitSpeed, type Quantity } from "../format";
  import { t } from "../i18n";
  import type { Trace } from "../trace/trace";
  import TraceChart from "../trace/TraceChart.svelte";

  interface Props {
    result: Result;
    onremove: (result: Result) => void;
  }

  const { result, onremove }: Props = $props();

  const isTerminal = $derived(result.browser === "Goodput");
  const isHandheld = $derived(["iPhone", "iPad", "Android"].includes(result.system));
  const device = $derived(
    [result.system, result.browser].filter(Boolean).join(", ") || t.unknownDevice,
  );

  const details = $derived([
    ...(result.name ? [[t.device, device] as const] : []),
    [t.address, result.address],
    [t.jitter, formatMs(result.jitter)],
    [t.pingDownload, formatMs(result.downloadPing)],
    [t.pingUpload, formatMs(result.uploadPing)],
  ]);

  let trace = $state.raw<Partial<Trace>>();
  let failed = $state(false);

  async function showTrace(open: boolean): Promise<void> {
    if (!open || !result.hasTrace || trace) return;
    trace = {};
    failed = false;
    try {
      trace = await getTrace(result.id);
    } catch (error) {
      trace = undefined;
      failed = !(error instanceof ApiError && error.status === 404);
    }
  }

  function remove(): void {
    if (confirm(t.confirmRemove)) onremove(result);
  }
</script>

{#snippet figure(label: string, kind: string, { value, unit }: Quantity)}
  <span class="figure {kind}" title={label}>
    <span class="visually-hidden">{label}</span>
    {value} <span class="unit">{unit}</span>
  </span>
{/snippet}

<details ontoggle={(event) => showTrace(event.currentTarget.open)}>
  <summary>
    <svg viewBox="0 0 24 24" aria-hidden="true">
      {#if isTerminal}
        <rect x="3" y="4.5" width="18" height="15" rx="2" />
        <path d="m7 9.5 3 2.5-3 2.5M12.5 15h4" />
      {:else if isHandheld}
        <rect x="7" y="2.5" width="10" height="19" rx="2.5" />
        <path d="M11 18.5h2" />
      {:else}
        <rect x="4" y="5" width="16" height="11" rx="1.5" />
        <path d="M2 19.5h20" />
      {/if}
    </svg>
    <span class="who">
      <span class="name">{result.name || device}</span>
      <span class="time">{formatTime(result.createdAt)}</span>
    </span>
    {@render figure(t.download, "download", splitSpeed(result.download))}
    {@render figure(t.upload, "upload", splitSpeed(result.upload))}
    {@render figure(t.ping, "ping", splitMs(result.ping))}
  </summary>
  <dl>
    {#each details as [label, value] (label)}
      <div>
        <dt>{label}</dt>
        <dd>{value}</dd>
      </div>
    {/each}
  </dl>
  {#if trace}
    <div class="trace"><TraceChart {trace} /></div>
  {:else if failed}
    <p class="failure" role="alert">{t.requestFailed}</p>
  {/if}
  <button class="link" onclick={remove}>{t.remove}</button>
</details>

<style>
  details {
    border-radius: 14px;
    background: var(--panel);
  }

  summary {
    display: grid;
    grid-template-columns: var(--columns);
    align-items: center;
    gap: 0 1rem;
    padding: 0.875rem 1.25rem;
    border-radius: inherit;
    cursor: pointer;
    list-style: none;
  }

  summary::-webkit-details-marker {
    display: none;
  }

  summary:hover .name {
    text-decoration: underline;
    text-underline-offset: 0.25em;
  }

  summary svg {
    width: 1.5rem;
    fill: none;
    stroke: var(--muted);
    stroke-width: 1.75;
    stroke-linecap: round;
    stroke-linejoin: round;
  }

  .who {
    display: grid;
  }

  .name {
    font-weight: 600;
  }

  .time {
    font-size: 0.875rem;
    color: var(--muted);
  }

  .figure {
    font-size: 1.125rem;
    font-weight: 600;
    font-variant-numeric: tabular-nums;
    text-align: right;
    white-space: nowrap;
  }

  .figure .unit {
    font-size: 0.8125rem;
  }

  .download {
    color: var(--download);
  }

  .upload {
    color: var(--upload);
  }

  dl {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(7rem, 1fr));
    gap: 0.75rem 1.5rem;
  }

  dl,
  .trace,
  .failure,
  details > button {
    margin: 0.25rem 1.25rem 1rem 3.75rem;
  }

  dt {
    font-size: 0.875rem;
    color: var(--muted);
  }

  dd {
    font-weight: 500;
    overflow-wrap: anywhere;
  }

  .visually-hidden {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
  }

  @media (max-width: 40rem) {
    summary {
      grid-template-columns: 1.5rem minmax(0, 1fr) auto;
      padding-inline: 1rem;
    }

    svg,
    .who {
      grid-row: span 2;
    }

    .upload {
      grid-column: 3;
    }

    .figure.download::before {
      content: "↓ " / "";
    }

    .figure.upload::before {
      content: "↑ " / "";
    }

    .ping {
      display: none;
    }

    dl,
    details > button {
      margin-inline: 3.5rem 1rem;
    }

    .trace,
    .failure {
      margin-inline: 1rem;
    }
  }
</style>
