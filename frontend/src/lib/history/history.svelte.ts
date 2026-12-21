import { ApiError, deleteResult, getResults, PAGE_SIZE, type Result } from "../api";

type Cursor = number | undefined;

export class History {
  results = $state.raw<Result[]>([]);
  total = $state(0);

  #cursors = $state.raw<Cursor[]>([undefined]);
  #latest = 0;

  readonly skipped = $derived((this.#cursors.length - 1) * PAGE_SIZE);
  readonly hasNewer = $derived(this.#cursors.length > 1);
  readonly hasOlder = $derived(this.skipped + this.results.length < this.total);

  load(): Promise<void> {
    return this.#show([undefined]);
  }

  async showOlder(): Promise<void> {
    if (this.hasOlder) await this.#show([...this.#cursors, this.results.at(-1)?.id]);
  }

  async showNewer(): Promise<void> {
    if (this.hasNewer) await this.#show(this.#cursors.slice(0, -1));
  }

  async remove(result: Result): Promise<void> {
    try {
      await deleteResult(result.id);
    } catch (error) {
      const alreadyGone = error instanceof ApiError && error.status === 404;
      if (!alreadyGone) throw error;
    }
    this.results = this.results.filter(({ id }) => id !== result.id);
    await this.#show(this.#cursors);
  }

  async #show(cursors: Cursor[]): Promise<void> {
    const request = ++this.#latest;
    const { results, total } = await getResults(cursors.at(-1));
    if (request !== this.#latest) return;
    if (results.length === 0 && cursors.length > 1) {
      await this.#show(cursors.slice(0, -1));
      return;
    }
    this.results = results;
    this.total = total;
    this.#cursors = cursors;
  }
}
