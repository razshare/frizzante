/**
 * A debounce function.
 *
 * When callback is `false`, debounce is cancelled.
 */
export type DebounceFunction = (callback: false | ((signal: AbortSignal) => void | Promise<void>)) => void
