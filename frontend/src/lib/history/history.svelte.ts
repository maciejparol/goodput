import { ApiError, deleteResult, getResults, PAGE_SIZE, type Result } from "../api";

export class History {
  results = $state.raw<Result[]>([]);
  hasOlder = $state(false);

  async load(): Promise<void> {
    this.results = await getResults();
    this.hasOlder = this.results.length === PAGE_SIZE;
  }

  async loadOlder(): Promise<void> {
    const shown = this.results;
    const older = await getResults(shown.at(-1)?.id);
    if (this.results !== shown) return;
    this.results = [...shown, ...older];
    this.hasOlder = older.length === PAGE_SIZE;
  }

  async remove(result: Result): Promise<void> {
    try {
      await deleteResult(result.id);
    } catch (error) {
      const alreadyGone = error instanceof ApiError && error.status === 404;
      if (!alreadyGone) throw error;
    }
    this.results = this.results.filter(({ id }) => id !== result.id);
  }
}
