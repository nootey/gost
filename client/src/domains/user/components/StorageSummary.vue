<script setup lang="ts">
import { computed } from "vue";
import vueHelper from "../../../pkg/utils/vue_helper.ts";
import type { Storage } from "../models.ts";

// One figure in the summary: a label, the number and a short line under it.
interface Stat {
    label: string;
    value: string;
    detail: string;
}

// The limits figure, by whether any user has a limit.
const LIMIT_STATS: Record<`${boolean}`, (data: Storage) => Stat> = {
    true: (data) => ({
        label: "Left in limits",
        value: vueHelper.formatBytes(data.limit_left_bytes),
        detail: `of ${vueHelper.formatBytes(data.limit_bytes)} set`,
    }),
    false: () => ({ label: "Left in limits", value: "None", detail: "No user has a limit" }),
};

const props = defineProps<{ storage: Storage | null; loading: boolean }>();

const stats = computed<Stat[]>(() => {
    const data = props.storage;
    if (!data) return [];
    return [
        { label: "Disk size", value: vueHelper.formatBytes(data.disk_total_bytes), detail: "Holds every user's files" },
        { label: "Free", value: vueHelper.formatBytes(data.disk_free_bytes), detail: "Not taken by anyone" },
        LIMIT_STATS[`${data.limit_bytes > 0}`](data),
    ];
});

// A limit holds no space back, so users with a limit can run out of disk before they reach it.
const overcommitted = computed<boolean>(
    () => !!props.storage && props.storage.limit_left_bytes > props.storage.disk_free_bytes,
);
</script>

<template>
    <section
        class="flex flex-col gap-5 rounded-2xl border border-edge bg-panel p-5 sm:p-6"
        aria-labelledby="storage-limits-title"
    >
        <h2 id="storage-limits-title" class="text-sm font-medium text-fg-muted">Storage limits</h2>

        <dl v-if="storage" class="grid grid-cols-3 gap-4">
            <div v-for="stat in stats" :key="stat.label" class="flex min-w-0 flex-col gap-0.5">
                <dt class="text-xs text-fg-subtle">{{ stat.label }}</dt>
                <dd class="text-lg font-semibold tracking-tight text-fg tabular-nums sm:text-2xl">{{ stat.value }}</dd>
                <dd class="text-xs text-fg-muted">{{ stat.detail }}</dd>
            </div>
        </dl>
        <div v-else-if="loading" class="grid grid-cols-3 gap-4">
            <div v-for="n in 3" :key="n" class="flex flex-col gap-2">
                <Skeleton width="4rem" height="0.75rem" />
                <Skeleton width="5rem" height="1.75rem" />
            </div>
        </div>

        <Message v-if="storage && overcommitted" severity="warn" size="small" icon="pi pi-exclamation-triangle">
            Users with a limit can still add {{ vueHelper.formatBytes(storage.limit_left_bytes) }}, but the disk has
            only {{ vueHelper.formatBytes(storage.disk_free_bytes) }} free. A limit holds no space back, so the disk can
            fill up before they reach it.
        </Message>
    </section>
</template>
