<script lang="ts">
  import { t } from "../i18n";
  import { roundUp } from "./plot";
  import type { Trace } from "./trace";
  import TracePanel from "./TracePanel.svelte";

  interface Props {
    trace: Partial<Trace>;
  }

  const { trace }: Props = $props();

  const maxPing = $derived(
    roundUp(
      Math.max(0, ...(trace.download?.ping ?? []), ...(trace.upload?.ping ?? [])),
    ),
  );
</script>

<div class="panels">
  <TracePanel direction="download" curves={trace.download} {maxPing} />
  <TracePanel direction="upload" curves={trace.upload} {maxPing} />
</div>
<p>{t.trace.warmup}</p>

<style>
  .panels {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 1.5rem;
  }

  p {
    margin-top: 0.5rem;
    font-size: 0.8125rem;
    color: var(--muted);
  }

  @media (max-width: 40rem) {
    .panels {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
