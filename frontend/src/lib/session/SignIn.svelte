<script lang="ts">
  import { ApiError, signIn } from "../api";
  import { t } from "../i18n";

  interface Props {
    onsignedin: () => void;
  }

  const { onsignedin }: Props = $props();

  let dialog: HTMLDialogElement;
  let username = $state("");
  let password = $state("");
  let failure = $state("");

  function explain(error: unknown): string {
    if (!(error instanceof ApiError)) return t.requestFailed;
    if (error.status === 401) return t.wrongCredentials;
    if (error.status === 429) return t.tooManyAttempts;
    return t.requestFailed;
  }

  async function submit(event: SubmitEvent): Promise<void> {
    event.preventDefault();
    try {
      await signIn(username, password);
    } catch (error) {
      failure = explain(error);
      return;
    }
    dialog.close();
    onsignedin();
  }

  function reset(): void {
    password = "";
    failure = "";
  }
</script>

<button
  class="link"
  onclick={() => {
    dialog.showModal();
  }}
>
  {t.signIn}
</button>

<dialog bind:this={dialog} onclose={reset} aria-labelledby="sign-in">
  <form onsubmit={submit}>
    <h2 id="sign-in">{t.signIn}</h2>
    <label>
      {t.username}
      <input bind:value={username} autocomplete="username" required />
    </label>
    <label>
      {t.password}
      <input
        type="password"
        bind:value={password}
        autocomplete="current-password"
        required
      />
    </label>
    {#if failure}
      <p class="failure" role="alert">{failure}</p>
    {/if}
    <div class="actions">
      <button class="primary">{t.signIn}</button>
      <button
        class="link"
        type="button"
        onclick={() => {
          dialog.close();
        }}
      >
        {t.cancel}
      </button>
    </div>
  </form>
</dialog>

<style>
  dialog {
    width: min(24rem, calc(100vw - 2rem));
    padding: 1.75rem;
    border: 0;
    border-radius: 18px;
    background: var(--panel);
    color: var(--ink);
  }

  dialog::backdrop {
    background: rgb(8 10 24 / 70%);
  }

  form {
    display: grid;
    gap: 1.125rem;
  }

  h2 {
    font-size: 1.3125rem;
    font-weight: 650;
  }

  label {
    display: grid;
    gap: 0.375rem;
  }

  input {
    padding: 0.625rem 0.875rem;
    border: 1px solid var(--line);
    border-radius: 10px;
    background: var(--surface);
  }

  .actions {
    display: flex;
    align-items: center;
    gap: 1.25rem;
  }

  .primary {
    padding: 0.625rem 1.25rem;
    border-radius: 999px;
    background: var(--ink);
    color: var(--surface);
    font-weight: 600;
  }
</style>
