<script lang="ts">
  import { EXPORT_URL, type Result } from "../api";
  import { t } from "../i18n";
  import type { History } from "./history.svelte";
  import ResultRow from "./ResultRow.svelte";

  interface Props {
    history: History;
  }

  const { history }: Props = $props();

  let failed = $state(false);

  async function attempt(action: Promise<void>): Promise<void> {
    try {
      await action;
      failed = false;
    } catch {
      failed = true;
    }
  }
</script>

<section aria-labelledby="history">
  <header>
    <h2 id="history">{t.history}</h2>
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
  {#if history.hasOlder}
    <button class="link older" onclick={() => attempt(history.loadOlder())}>
      {t.showOlder}
    </button>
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

  .older {
    display: block;
    margin: 1.25rem auto 0;
  }
</style>
