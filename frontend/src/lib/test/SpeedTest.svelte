<script lang="ts">
  import { saveResult } from "../api";
  import { splitMs, splitSpeed, type Quantity } from "../format";
  import { t } from "../i18n";
  import { runSpeedTest, SpeedTestError, type Progress } from "../measure/speedtest";
  import TraceChart from "../trace/TraceChart.svelte";
  import type { Trace } from "../trace/trace";
  import Dial from "./Dial.svelte";

  interface Props {
    onsaved: () => void;
  }

  const { onsaved }: Props = $props();

  type Results = Partial<Record<Progress["phase"], Quantity>>;

  let running = $state<AbortController>();
  let progress = $state<Progress>();
  let results = $state<Results>({});
  let trace = $state.raw<Partial<Trace>>();
  let failure = $state("");

  const reading = $derived(progress && quantity(progress));
  const finished = $derived(results.upload !== undefined);

  const cells = [
    { phase: "latency", label: t.ping },
    { phase: "download", label: t.download },
    { phase: "upload", label: t.upload },
  ] as const;

  function quantity({ phase, speed, ping }: Progress): Quantity {
    return phase === "latency" ? splitMs(ping) : splitSpeed(speed);
  }

  function show(next: Progress): void {
    progress = next;
    trace = next.trace;
    if (next.finished) results[next.phase] = quantity(next);
  }

  async function start(): Promise<void> {
    const controller = new AbortController();
    running = controller;
    results = {};
    trace = {};
    failure = "";
    try {
      const test = await runSpeedTest(show, controller.signal);
      await saveResult(test).then(onsaved, () => {
        failure = t.notSaved;
      });
    } catch (error) {
      results = {};
      trace = undefined;
      if (error instanceof SpeedTestError) failure = t.failures[error.failure];
      else if (!controller.signal.aborted) throw error;
    } finally {
      running = undefined;
      progress = undefined;
    }
  }
</script>

<section aria-label={t.test}>
  <div class="dial {progress?.phase}">
    <Dial speed={progress?.speed ?? 0}>
      {#if running}
        <p class="reading">{reading?.value ?? "0"}</p>
        <p class="unit">{reading?.unit}</p>
        <button class="link stop" onclick={() => running?.abort()}>{t.stop}</button>
      {:else}
        <button class="start" onclick={start}>{finished ? t.again : t.start}</button>
      {/if}
    </Dial>
  </div>

  <dl>
    {#each cells as { phase, label } (phase)}
      {const result = $derived(results[phase])}
      <div class={[phase, { current: progress?.phase === phase }]}>
        <dt>{label}</dt>
        <dd>
          {#if result}
            {result.value} <span class="unit">{result.unit}</span>
          {:else}
            <span class="pending">–</span>
          {/if}
        </dd>
      </div>
    {/each}
  </dl>

  {#if trace}
    <div class="trace"><TraceChart {trace} /></div>
  {/if}

  {#if failure}
    <p class="failure" role="alert">{failure}</p>
  {/if}
</section>

<style>
  section {
    width: min(47.5rem, 100%);
    margin-inline: auto;
  }

  .dial {
    width: min(31.25rem, 100%);
    margin-inline: auto;
  }

  .download {
    color: var(--download);
  }

  .upload {
    color: var(--upload);
  }

  .start {
    width: min(12rem, 38vw);
    aspect-ratio: 1;
    padding: 1rem;
    border-radius: 50%;
    background: var(--ink);
    color: var(--surface);
    font-size: clamp(1.2rem, 6vw, 2rem);
    font-weight: 700;
    line-height: 1.15;
    transition: scale 250ms;
  }

  .start:hover {
    scale: 1.04;
  }

  .reading {
    font-size: clamp(3.5rem, 15vw, 6.5rem);
    font-weight: 650;
    font-variant-numeric: tabular-nums;
    letter-spacing: -0.035em;
    line-height: 1;
  }

  .stop {
    margin-top: 1.25rem;
    padding: 0.25rem 0.75rem;
  }

  dl {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    margin-top: -0.5rem;
    text-align: center;
  }

  dt {
    color: var(--muted);
    transition: color 300ms;
  }

  .current dt {
    color: var(--ink);
  }

  dd {
    font-size: clamp(1.6rem, 5.4vw, 2.9rem);
    font-weight: 650;
    letter-spacing: -0.02em;
    white-space: nowrap;
  }

  dd .unit {
    font-size: 0.4em;
  }

  .pending {
    color: var(--line);
  }

  .trace {
    margin-top: 2rem;
  }

  .failure {
    max-width: 36rem;
    margin: 1.5rem auto 0;
    text-align: center;
  }
</style>
