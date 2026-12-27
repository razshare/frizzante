import type { DebounceFunction } from "$lib/types/web/debounce_function"

/**
 * Creates a new debounce function.
 * @param {number} delayInMilliseconds Delay in milliseconds.
 * @returns {DebounceFunction}
 */
function create(delayInMilliseconds: number): DebounceFunction {
    let id: unknown
    let controller: AbortController
    return function debounce(callback: false | ((signal: AbortSignal) => void | Promise<void>)) {
        if (id) {
            clearTimeout(id as number)
            if (controller) {
                controller.abort("")
            }
        }
        if (!callback) {
            return
        }
        controller = new AbortController()
        id = setTimeout(function run() {
            callback(controller.signal)
        }, delayInMilliseconds)
    }
}

export const debounce = { create }
