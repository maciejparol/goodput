<script lang="ts">
  import { tick } from "svelte";
  import { EXPORT_URL, type Result } from "../api";
  import { formatRange } from "../format";
  import { t } from "../i18n";
  import type { History } from "./history.svelte";
  import ResultRow from "./ResultRow.svelte";

  interface Props {
    history: History;
  }

  const { history }: Props = $props();

  let heading = $state<HTMLElement>();
  let failed = $state(false);

  async function attempt(action: Promise<void>): Promise<void> {
    try {
      await action;
      failed = false;
    } catch {
      failed = true;
    }
  }

  async function turn(page: Promise<void>): Promise<void> {
    await attempt(page);
    await tick();
    heading?.scrollIntoView({ block: "nearest" });
  }
</script>

<section aria-labelledby="history">
  <header>
    <h2 id="history" bind:this={heading}>{t.history}</h2>
    {#if history.results.length > 0}
      <a class="link" href={EXPORT_URL} download>{t.exportCsv}</a>
    {/if}
  </header>

  {#if failed}
    <p class="failure" role="alert">{t.requestFailed}</p>
  {/if}
  {#if history.results.length > 0}
    <div class="columns" aria-hidden="true">
      <span class="device">{t.device}</span>
      <span>{t.download}</span>
      <span>{t.upload}</span>
      <span>{t.ping}</span>
    </div>
  {/if}
  <ul>
    {#each history.results as result (result.id)}
      <li>
        <ResultRow
          {result}
          onremove={(removed: Result) => attempt(history.remove(removed))}
        />
      </li>
    {:else}
      <li class="empty">{t.historyEmpty}</li>
    {/each}
  </ul>
  {#if history.hasNewer || history.hasOlder}
    <nav aria-label={t.history}>
      <button
        class="link"
        disabled={!history.hasNewer}
        onclick={() => turn(history.showNewer())}
      >
        ← {t.newer}
      </button>
      <span>
        {formatRange(
          history.skipped + 1,
          history.skipped + history.results.length,
          history.total,
        )}
      </span>
      <button
        class="link"
        disabled={!history.hasOlder}
        onclick={() => turn(history.showOlder())}
      >
        {t.older} →
      </button>
    </nav>
  {/if}
</section>

<style>
  section {
    --columns: 1.5rem minmax(0, 1fr) repeat(2, 6.5rem) 5rem;

    width: min(47.5rem, 100%);
    margin-inline: auto;
  }

  header {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    margin-bottom: 0.875rem;
  }

  h2 {
    font-size: 1.3125rem;
    font-weight: 650;
  }

  ul {
    display: grid;
    gap: 0.5rem;
  }

  .columns {
    position: sticky;
    top: 0;
    z-index: 1;
    display: grid;
    grid-template-columns: var(--columns);
    gap: 0 1rem;
    padding: 0.5rem 1.25rem;
    background: var(--surface);
    font-size: 0.875rem;
    color: var(--muted);
    text-align: right;
  }

  .device {
    grid-column: 2;
    text-align: left;
  }

  @media (max-width: 40rem) {
    .columns {
      display: none;
    }
  }

  .empty {
    color: var(--muted);
  }

  .failure {
    margin-bottom: 0.875rem;
  }

  nav {
    display: flex;
    justify-content: space-between;
    margin-top: 1.25rem;
    color: var(--muted);
    font-variant-numeric: tabular-nums;
  }

  nav button:disabled {
    visibility: hidden;
  }
</style>
