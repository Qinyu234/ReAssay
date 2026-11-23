interface CacheStats {
  hits: number;
  misses: number;
  evictions: number;
}

type Maybe<T> = T | undefined;
type Reducer<S, A> = (state: S, action: A) => S;

class LRU<K, V> {
  #capacity: number;
  #items: Map<K, V> = new Map<K, V>();
  #stats: CacheStats = { hits: 0, misses: 0, evictions: 0 };

  constructor(capacity: number) {
    if (!Number.isInteger(capacity) || capacity < 1) {
      throw new Error("capacity must be a positive integer");
    }
    this.#capacity = capacity;
  }

  get(key: K): Maybe<V> {
    if (!this.#items.has(key)) {
      this.#stats.misses += 1;
      return undefined;
    }
    const value = this.#items.get(key) as V;
    this.#items.delete(key);
    this.#items.set(key, value);
    this.#stats.hits += 1;
    return value;
  }

  set(key: K, value: V): void {
    if (this.#items.has(key)) {
      this.#items.delete(key);
    } else if (this.#items.size >= this.#capacity) {
      const oldest = this.#items.keys().next().value as Maybe<K>;
      if (oldest !== undefined) {
        this.#items.delete(oldest);
        this.#stats.evictions += 1;
      }
    }
    this.#items.set(key, value);
  }

  stats(): CacheStats {
    return { ...this.#stats };
  }

  entries(): Array<[K, V]> {
    return Array.from(this.#items.entries());
  }
}

interface Counter {
  value: number;
  steps: number;
}

type CounterAction =
  | { type: "increment"; by: number }
  | { type: "reset" };

const reduce: Reducer<Counter, CounterAction> = (state, action) => {
  if (action.type === "reset") {
    return { value: 0, steps: state.steps + 1 };
  }
  return { value: state.value + action.by, steps: state.steps + 1 };
};

const cache = new LRU<string, number>(2);
cache.set("a", 1);
cache.set("b", 2);
cache.get("a");
cache.set("c", 3);
cache.get("b");
let state: Counter = { value: 0, steps: 0 };
state = reduce(state, { type: "increment", by: 2 });
state = reduce(state, { type: "increment", by: 3 });
const stats = cache.stats();
const keys = cache.entries().map(([key]) => key).join(",");
console.log("TS_OK hits=" + stats.hits + " misses=" + stats.misses + " evictions=" + stats.evictions + " keys=" + keys + " total=" + state.value);
