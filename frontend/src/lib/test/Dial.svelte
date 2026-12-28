<script lang="ts">
  import type { Snippet } from "svelte";
  import { formatMark } from "../format";
  import { arcPath, fill, HEIGHT, labelPosition, marks, WIDTH } from "./dial";

  interface Props {
    speed: number;
    children: Snippet;
  }

  const { speed, children }: Props = $props();

  const filled = $derived(fill(speed));
</script>

<div class="dial">
  <svg viewBox="0 0 {WIDTH} {HEIGHT}" aria-hidden="true">
    <path class="track" d={arcPath()} />
    <path
      class={["value", { empty: filled === 0 }]}
      d={arcPath()}
      pathLength="1"
      stroke-dashoffset={1 - filled}
    />
    {#each marks as mark (mark)}
      {const { x, y } = $derived(labelPosition(mark))}
      <text {x} {y}>{formatMark(mark)}</text>
    {/each}
  </svg>
  <div class="middle">{@render children()}</div>
</div>

<style>
  .dial {
    position: relative;
  }

  svg {
    display: block;
    width: 100%;
  }

  path {
    fill: none;
    stroke-width: 26;
    stroke-linecap: round;
  }

  .track {
    stroke: var(--panel);
  }

  .value {
    stroke: currentcolor;
    stroke-dasharray: 1;
    transition:
      stroke-dashoffset 150ms linear,
      stroke 300ms;
  }

  .empty {
    visibility: hidden;
  }

  text {
    fill: var(--muted);
    font-size: 15px;
    font-weight: 500;
    text-anchor: middle;
    dominant-baseline: middle;
  }

  .middle {
    position: absolute;
    inset: 0 0 -11.4%;
    display: grid;
    place-content: center;
    justify-items: center;
    text-align: center;
    color: var(--ink);
  }
</style>
