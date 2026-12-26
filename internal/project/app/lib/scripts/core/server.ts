import ServerRouter from "$lib/components/web/server_router.svelte"
import type { ClientRouterProps } from "$lib/types/web/client_router_props"
import { render as ssr } from "svelte/server"
export async function render(props: ClientRouterProps) {
    return ssr(ServerRouter, { props })
}
