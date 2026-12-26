import type { Root } from "$lib/types/web/root"

export const root = $state<Root>({
    view: {
        name: "",
        ondone() {
            return {}
        },
    },
    type: "",
    swapping: false,
})
