<script setup lang="ts">
import { computed } from "vue";
import { folderRoute, joinDir } from "../../../pkg/utils/folder_route.ts";
import { HOME_FOLDER } from "../../../pkg/utils/use_item_drag.ts";
import type { MenuItem } from "primevue/menuitem";
import type { PathEntry } from "../models.ts";

const props = defineProps<{ path: PathEntry[] }>();

// The last item is the open folder, so it shows as text instead of a link. Each link is a drop target for dragged
// items, so they can move up to a parent folder or Home.
const home = computed<MenuItem>(() => ({
    label: "Home",
    icon: "pi pi-home",
    route: folderRoute(""),
    current: props.path.length === 0,
    dropFolder: HOME_FOLDER,
}));

const items = computed<MenuItem[]>(() => {
    let dir = "";
    return props.path.map((entry, i) => {
        dir = joinDir(dir, entry.name);
        return {
            label: entry.name,
            route: folderRoute(dir),
            current: i === props.path.length - 1,
            dropFolder: entry.id,
        };
    });
});
</script>

<template>
    <!-- The breadcrumb clips what overflows it. The left padding gives the Home link's drop highlight room, and the
         negative margin keeps the text where it was. -->
    <Breadcrumb :home="home" :model="items" class="-ml-1.5 min-w-0 bg-transparent py-0 pr-0 pl-1.5">
        <template #item="{ item }">
            <span
                v-if="item.current"
                aria-current="page"
                class="flex max-w-60 items-center gap-1.5 text-xs font-semibold text-fg"
                :title="String(item.label)"
            >
                <i v-if="item.icon" :class="item.icon" />
                <span class="truncate">{{ item.label }}</span>
            </span>
            <router-link
                v-else
                :to="item.route"
                :data-drop-folder="item.dropFolder"
                class="-mx-1.5 flex max-w-43 items-center gap-1.5 rounded-md px-1.5 py-1 text-xs text-fg-muted no-underline hover:text-fg data-drop-over:bg-accent-soft data-drop-over:text-fg data-drop-over:outline-2 data-drop-over:-outline-offset-2 data-drop-over:outline-accent"
                :title="String(item.label)"
            >
                <i v-if="item.icon" :class="item.icon" />
                <span class="truncate">{{ item.label }}</span>
            </router-link>
        </template>
    </Breadcrumb>
</template>
