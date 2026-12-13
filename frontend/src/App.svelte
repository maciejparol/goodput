<script lang="ts">
  import { onMount } from "svelte";
  import { getSession, signOut, type Session } from "./lib/api";
  import { History } from "./lib/history/history.svelte";
  import HistoryList from "./lib/history/HistoryList.svelte";
  import { t } from "./lib/i18n";
  import SignIn from "./lib/session/SignIn.svelte";
  import SpeedTest from "./lib/test/SpeedTest.svelte";

  const history = new History();
  let session = $state<Session>();
  let unreachable = $state(false);

  async function load(): Promise<void> {
    try {
      session = await getSession();
      await history.load();
      unreachable = false;
    } catch {
      unreachable = true;
    }
  }

  async function leave(): Promise<void> {
    try {
      await signOut();
    } catch {
      unreachable = true;
      return;
    }
    await load();
  }

  onMount(load);
</script>

<header>
  <h1><img src="icon.svg" alt="" />Goodput</h1>
  {#if session?.hasPassword}
    {#if session.signedIn}
      <button class="link" onclick={leave}>{t.signOut}</button>
    {:else}
      <SignIn onsignedin={load} />
    {/if}
  {/if}
</header>

<main>
  <SpeedTest onsaved={load} />
  {#if unreachable}
    <p class="failure" role="alert">{t.requestFailed}</p>
  {:else if session}
    <HistoryList {history} />
  {/if}
</main>

<style>
  header,
  main {
    max-width: 63.75rem;
    margin-inline: auto;
    padding-inline: 1.25rem;
  }

  header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding-block: 1.625rem;
  }

  h1 {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-size: 1.25rem;
    font-weight: 700;
  }

  h1 img {
    width: 2.75rem;
    margin: -0.5rem 0 -0.5rem -0.25rem;
  }

  main {
    display: grid;
    gap: 4rem;
    padding-bottom: 4rem;
  }

  .failure {
    text-align: center;
  }
</style>
