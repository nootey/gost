<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useFileStore } from "../../../pkg/stores/file_store.ts";
import { useSettingsStore } from "../../../pkg/stores/settings_store.ts";
import { useToastStore } from "../../../pkg/stores/toast_store.ts";
import vueHelper from "../../../pkg/utils/vue_helper.ts";
import { dirLabel, folderRoute, namesDir } from "../../../pkg/utils/folder_route.ts";
import { isViewable, shownName } from "../../../pkg/utils/item_view.ts";
import { useCountUp } from "../../../pkg/utils/use_count_up.ts";
import { useViewRoute } from "../../../pkg/utils/use_view_route.ts";
import FileViewer from "../components/FileViewer.vue";
import ItemIcon from "../components/ItemIcon.vue";
import type { MeterItem } from "primevue/metergroup";
import type { RouteLocationRaw } from "vue-router";
import type { Dashboard, FileKind, ItemTotals, LargestFile } from "../models.ts";

interface KindView {
    label: string;
    icon: string;
    fill: string;
    stroke: string;
}

// A part of the disk: a block on the storage bar and a row in the list under it.
interface StoragePart {
    label: string;
    color: string;
    swatch: string;
    bytes: number;
    detail: string;
}

interface KindRow extends KindView {
    kind: FileKind;
    files: string;
    size: string;
    share: number;
    shareLabel: string;
}

// A slice of the donut. Length and offset are percents of the ring.
interface Slice {
    kind: FileKind;
    stroke: string;
    length: number;
    offset: number;
    tooltip: string;
}

const KIND_VIEW: Record<FileKind, KindView> = {
    pictures: { label: "Pictures", icon: "pi pi-image", fill: "bg-kind-pictures", stroke: "stroke-kind-pictures" },
    videos: { label: "Videos", icon: "pi pi-video", fill: "bg-kind-videos", stroke: "stroke-kind-videos" },
    audio: { label: "Audio", icon: "pi pi-volume-up", fill: "bg-kind-audio", stroke: "stroke-kind-audio" },
    documents: { label: "Documents", icon: "pi pi-file", fill: "bg-kind-documents", stroke: "stroke-kind-documents" },
    archives: { label: "Archives", icon: "pi pi-box", fill: "bg-kind-archives", stroke: "stroke-kind-archives" },
    other: { label: "Other", icon: "pi pi-ellipsis-h", fill: "bg-kind-other", stroke: "stroke-kind-other" },
};

// The gap between two slices, in percent of the ring: about 2px of panel color on the drawn ring.
const SLICE_GAP = 0.35;

const COUNT_FORMAT = new Intl.NumberFormat();
const SHARE_FORMAT = new Intl.NumberFormat(undefined, { style: "percent", maximumFractionDigits: 0 });

// What the storage card measures, by whether the user has a storage limit.
const CAPACITY_LABELS: Record<`${boolean}`, (size: string) => string> = {
    true: (size) => `of your ${size} limit`,
    false: (size) => `of ${size} total space`,
};

const fileStore = useFileStore();
const toastStore = useToastStore();
const settingsStore = useSettingsStore();
const { viewRoute } = useViewRoute();

const dashboard = ref<Dashboard | null>(null);
const loading = ref<boolean>(true);

const totalBytes = computed<number>(() => dashboard.value?.disk.total_bytes ?? 0);
const freeBytes = computed<number>(() => dashboard.value?.disk.free_bytes ?? 0);
const limitBytes = computed<number | null>(() => dashboard.value?.storage_limit_bytes ?? null);
const usedBytes = computed<number>(
    () => (dashboard.value?.files.size_bytes ?? 0) + (dashboard.value?.trash.size_bytes ?? 0),
);

// With a storage limit the card measures the limit, not the disk. The disk can still fill up first, so the space left
// is the smaller of the two.
const capacityBytes = computed<number>(() => limitBytes.value ?? totalBytes.value);
const availableBytes = computed<number>(() => {
    if (limitBytes.value === null) return freeBytes.value;
    return Math.max(0, Math.min(limitBytes.value - usedBytes.value, freeBytes.value));
});
const shownAvailable = useCountUp(() => availableBytes.value);
const shownFiles = useCountUp(() => dashboard.value?.files.size_bytes ?? 0);
const takenBytes = computed<number>(() => {
    if (limitBytes.value === null) return totalBytes.value - freeBytes.value;
    return usedBytes.value;
});
const capacityLabel = computed<string>(() =>
    CAPACITY_LABELS[`${limitBytes.value !== null}`](vueHelper.formatBytes(capacityBytes.value)),
);

// The free space is the empty track of the bar, so the blocks are the used parts only. Other data is what the disk
// holds besides this user's files and trash, and the space it keeps for root. A limit counts only the user's own
// bytes, so other data stays off the bar then.
const usedParts = computed<StoragePart[]>(() => {
    const data = dashboard.value;
    if (!data) return [];
    const parts: StoragePart[] = [
        {
            label: "Your files",
            color: "var(--chart-files)",
            swatch: "bg-chart-files",
            bytes: data.files.size_bytes,
            detail: itemsLabel(data.files),
        },
        {
            label: "Trash",
            color: "var(--chart-trash)",
            swatch: "bg-chart-trash",
            bytes: data.trash.size_bytes,
            detail: itemsLabel(data.trash),
        },
    ];
    if (limitBytes.value === null) {
        parts.push({
            label: "Other data",
            color: "var(--chart-other)",
            swatch: "bg-chart-other",
            bytes: Math.max(0, totalBytes.value - freeBytes.value - usedBytes.value),
            detail: "Everything else on this disk",
        });
    }
    return parts;
});

const meterValues = computed<MeterItem[]>(() =>
    usedParts.value.map((part) => ({ label: part.label, color: part.color, value: part.bytes })),
);

const usedLabel = computed<string>(() => shareLabel(takenBytes.value, capacityBytes.value));

const kindRows = computed<KindRow[]>(() => {
    const data = dashboard.value;
    if (!data) return [];
    return data.kinds.map((item) => {
        const share = data.files.size_bytes > 0 ? item.size_bytes / data.files.size_bytes : 0;
        return {
            ...KIND_VIEW[item.kind],
            kind: item.kind,
            files: countLabel(item.files, "file"),
            size: vueHelper.formatBytes(item.size_bytes),
            share: share * 100,
            shareLabel: shareLabel(item.size_bytes, data.files.size_bytes),
        };
    });
});

// The ring has a path length of 100, so each slice is drawn with its percent. A slice too small to give up a whole gap
// gives up half of itself, so it still shows as a sliver.
const slices = computed<Slice[]>(() => {
    const rows = kindRows.value.filter((row) => row.share > 0);
    const gap = rows.length > 1 ? SLICE_GAP : 0;
    let offset = 0;
    const list: Slice[] = [];
    for (const row of rows) {
        list.push({
            kind: row.kind,
            stroke: row.stroke,
            length: row.share > 2 * gap ? row.share - gap : row.share / 2,
            offset,
            tooltip: `${row.label}: ${row.size}, ${row.shareLabel}`,
        });
        offset += row.share;
    }
    return list;
});

const donutLabel = computed<string>(
    () => `Space by type: ${kindRows.value.map((row) => `${row.label} ${row.shareLabel}`).join(", ")}`,
);

const largest = computed<LargestFile[]>(() => dashboard.value?.largest ?? []);

function parentRoute(item: LargestFile): RouteLocationRaw {
    return folderRoute(namesDir(item.path));
}

// A file opens in the viewer over this page. A copying file has no bytes yet, so it does not open.
function openRoute(item: LargestFile): RouteLocationRaw | null {
    return isViewable(item) ? viewRoute(item.id) : null;
}

function countLabel(count: number, noun: string): string {
    return `${COUNT_FORMAT.format(count)} ${count === 1 ? noun : `${noun}s`}`;
}

function itemsLabel(totals: ItemTotals): string {
    return `${countLabel(totals.folders, "folder")} · ${countLabel(totals.files, "file")}`;
}

// A part too small to show as a whole percent reads "<1%", so it never looks like nothing.
function shareLabel(part: number, whole: number): string {
    if (whole <= 0) return SHARE_FORMAT.format(0);
    const share = part / whole;
    return share > 0 && share < 0.005 ? "<1%" : SHARE_FORMAT.format(share);
}

async function getData(): Promise<void> {
    loading.value = true;
    try {
        dashboard.value = await fileStore.getDashboard();
    } catch (error) {
        toastStore.errorResponseToast(error);
    } finally {
        loading.value = false;
    }
}

onMounted(getData);
</script>

<template>
    <div class="flex flex-col gap-8">
        <div class="flex flex-col gap-1">
            <h1 class="text-xl font-semibold tracking-tight text-fg sm:text-2xl">Dash</h1>
            <p class="text-sm text-fg-muted">
                How much of this server's disk your files take, and what kinds of files they are.
            </p>
        </div>

        <div class="grid grid-cols-1 gap-6 lg:grid-cols-2">
            <section
                class="flex animate-rise flex-col gap-6 rounded-2xl border border-edge bg-panel p-5 motion-reduce:animate-none sm:p-6"
                aria-labelledby="storage-title"
            >
                <div class="flex flex-col gap-1">
                    <h2 id="storage-title" class="text-sm font-medium text-fg-muted">Storage</h2>
                    <template v-if="dashboard">
                        <p class="flex flex-wrap items-baseline gap-x-2">
                            <span class="text-4xl font-semibold tracking-tight text-fg tabular-nums">
                                {{ vueHelper.formatBytes(Math.round(shownAvailable)) }}
                            </span>
                            <span class="text-base font-medium text-fg-muted">available</span>
                        </p>
                        <p class="text-sm text-fg-muted">{{ capacityLabel }} · {{ usedLabel }} used</p>
                    </template>
                    <div v-else-if="loading" class="flex flex-col gap-2 pt-1">
                        <Skeleton width="10rem" height="2.5rem" />
                        <Skeleton width="14rem" height="1rem" />
                    </div>
                </div>

                <template v-if="dashboard">
                    <MeterGroup
                        :value="meterValues"
                        :max="Math.max(capacityBytes, 1)"
                        aria-label="Storage use"
                        :pt="{
                            meters: { class: 'gap-0.5 overflow-hidden rounded-full bg-inset' },
                            meter: { class: 'animate-fill motion-reduce:animate-none' },
                        }"
                    >
                        <template #label>
                            <ul class="flex flex-col divide-y divide-edge">
                                <li
                                    v-for="part in usedParts"
                                    :key="part.label"
                                    class="flex items-center justify-between gap-4 py-3 first:pt-0"
                                >
                                    <span class="flex min-w-0 items-center gap-3">
                                        <span class="size-2.5 shrink-0 rounded-full" :class="part.swatch" />
                                        <span class="flex min-w-0 flex-col">
                                            <span class="text-sm font-medium text-fg">{{ part.label }}</span>
                                            <span class="truncate text-xs text-fg-subtle">{{ part.detail }}</span>
                                        </span>
                                    </span>
                                    <span class="flex shrink-0 flex-col items-end">
                                        <span class="text-sm font-medium tabular-nums text-fg">
                                            {{ vueHelper.formatBytes(part.bytes) }}
                                        </span>
                                        <span class="text-xs tabular-nums text-fg-subtle">
                                            {{ shareLabel(part.bytes, capacityBytes) }}
                                        </span>
                                    </span>
                                </li>
                                <li class="flex items-center justify-between gap-4 pt-3">
                                    <span class="flex items-center gap-3">
                                        <span
                                            class="size-2.5 shrink-0 rounded-full bg-inset ring-1 ring-fg-subtle/60 ring-inset"
                                        />
                                        <span class="text-sm font-medium text-fg">Available</span>
                                    </span>
                                    <span class="flex shrink-0 flex-col items-end">
                                        <span class="text-sm font-medium tabular-nums text-fg">
                                            {{ vueHelper.formatBytes(availableBytes) }}
                                        </span>
                                        <span class="text-xs tabular-nums text-fg-subtle">
                                            {{ shareLabel(availableBytes, capacityBytes) }}
                                        </span>
                                    </span>
                                </li>
                            </ul>
                        </template>
                    </MeterGroup>
                </template>
                <div v-else-if="loading" class="flex flex-col gap-4">
                    <Skeleton height="0.5rem" border-radius="9999px" />
                    <Skeleton v-for="row in 4" :key="row" height="2.25rem" />
                </div>
            </section>

            <section
                class="flex animate-rise flex-col gap-6 rounded-2xl border border-edge bg-panel p-5 [animation-delay:80ms] motion-reduce:animate-none sm:p-6"
                aria-labelledby="kinds-title"
            >
                <div class="flex flex-col gap-1">
                    <h2 id="kinds-title" class="text-sm font-medium text-fg-muted">File types</h2>
                    <p class="text-sm text-fg-subtle">Your files by size, largest first. The trash does not count.</p>
                </div>

                <ul v-if="kindRows.length > 0" class="flex flex-col gap-5">
                    <li v-for="row in kindRows" :key="row.kind" class="flex flex-col gap-2">
                        <div class="flex items-center justify-between gap-4 text-sm">
                            <span class="flex min-w-0 items-center gap-2">
                                <i :class="row.icon" class="text-sm text-fg-muted" />
                                <span class="font-medium text-fg">{{ row.label }}</span>
                                <span class="truncate text-fg-subtle">· {{ row.files }}</span>
                            </span>
                            <span class="flex shrink-0 items-baseline gap-2 tabular-nums">
                                <span class="font-medium text-fg">{{ row.size }}</span>
                                <span class="w-10 text-right text-xs text-fg-subtle">{{ row.shareLabel }}</span>
                            </span>
                        </div>
                        <ProgressBar
                            :value="row.share"
                            :show-value="false"
                            :aria-label="`${row.label}: ${row.size}, ${row.shareLabel} of your files`"
                            class="h-2 bg-inset"
                            :pt="{ value: { class: [row.fill, 'animate-fill motion-reduce:animate-none'] } }"
                        />
                    </li>
                </ul>
                <div v-else-if="loading" class="flex flex-col gap-5">
                    <Skeleton v-for="row in 4" :key="row" height="2.25rem" />
                </div>
                <div v-else-if="dashboard" class="flex flex-col items-center gap-1 py-8 text-center">
                    <span class="font-medium text-fg">No files yet</span>
                    <span class="text-sm text-fg-muted">Upload files in Files to see their types here.</span>
                </div>
            </section>

            <section
                v-if="kindRows.length > 0 || (loading && !dashboard)"
                class="flex animate-rise flex-col gap-6 rounded-2xl border border-edge bg-panel p-5 [animation-delay:160ms] motion-reduce:animate-none sm:p-6 lg:col-span-2"
                aria-labelledby="split-title"
            >
                <div class="flex flex-col gap-1">
                    <h2 id="split-title" class="text-sm font-medium text-fg-muted">Space by type</h2>
                    <p class="text-sm text-fg-subtle">How the space your files take splits by type.</p>
                </div>

                <div v-if="dashboard" class="grid grid-cols-1 items-center gap-8 md:grid-cols-2">
                    <div class="relative mx-auto size-64 sm:size-72">
                        <svg viewBox="0 0 200 200" class="size-full -rotate-90" role="img" :aria-label="donutLabel">
                            <circle
                                v-for="slice in slices"
                                :key="slice.kind"
                                v-tooltip.top="slice.tooltip"
                                cx="100"
                                cy="100"
                                r="80"
                                fill="none"
                                stroke-width="28"
                                pathLength="100"
                                :stroke-dasharray="`${slice.length} ${100 - slice.length}`"
                                :stroke-dashoffset="-slice.offset"
                                class="animate-sweep transition-opacity hover:opacity-80 motion-reduce:animate-none"
                                :class="slice.stroke"
                            />
                        </svg>
                        <div class="pointer-events-none absolute inset-0 flex flex-col items-center justify-center">
                            <span class="text-3xl font-semibold tracking-tight text-fg tabular-nums">
                                {{ vueHelper.formatBytes(Math.round(shownFiles)) }}
                            </span>
                            <span class="text-sm text-fg-subtle">{{ countLabel(dashboard.files.files, "file") }}</span>
                        </div>
                    </div>

                    <ul class="flex flex-col divide-y divide-edge">
                        <li
                            v-for="row in kindRows"
                            :key="row.kind"
                            class="flex items-center justify-between gap-4 py-3 first:pt-0 last:pb-0"
                        >
                            <span class="flex min-w-0 items-center gap-3">
                                <span class="size-2.5 shrink-0 rounded-full" :class="row.fill" />
                                <span class="flex min-w-0 flex-col">
                                    <span class="text-sm font-medium text-fg">{{ row.label }}</span>
                                    <span class="truncate text-xs text-fg-subtle">{{ row.files }}</span>
                                </span>
                            </span>
                            <span class="flex shrink-0 flex-col items-end">
                                <span class="text-sm font-medium tabular-nums text-fg">{{ row.size }}</span>
                                <span class="text-xs tabular-nums text-fg-subtle">{{ row.shareLabel }}</span>
                            </span>
                        </li>
                    </ul>
                </div>
                <div v-else class="grid grid-cols-1 items-center gap-8 md:grid-cols-2">
                    <Skeleton shape="circle" size="18rem" class="mx-auto" />
                    <div class="flex flex-col gap-4">
                        <Skeleton v-for="row in 3" :key="row" height="2.25rem" />
                    </div>
                </div>
            </section>

            <section
                v-if="largest.length > 0 || (loading && !dashboard)"
                class="flex animate-rise flex-col gap-6 rounded-2xl border border-edge bg-panel p-5 [animation-delay:240ms] motion-reduce:animate-none sm:p-6 lg:col-span-2"
                aria-labelledby="largest-title"
            >
                <div class="flex flex-col gap-1">
                    <h2 id="largest-title" class="text-sm font-medium text-fg-muted">Largest files</h2>
                    <p class="text-sm text-fg-subtle">
                        The 10 files that take the most space, from all folders. Hidden files and the trash do not show.
                    </p>
                </div>

                <ol v-if="dashboard" class="flex flex-col divide-y divide-edge">
                    <li
                        v-for="(item, index) in largest"
                        :key="item.id"
                        class="flex items-center gap-3 py-3 first:pt-0 last:pb-0"
                        :class="{ 'opacity-60': item.is_copying }"
                    >
                        <span class="w-5 shrink-0 text-right text-sm tabular-nums text-fg-subtle" aria-hidden="true">
                            {{ index + 1 }}
                        </span>
                        <ItemIcon :item="item" :to="openRoute(item)" />
                        <div class="flex min-w-0 flex-1 flex-col">
                            <router-link
                                v-if="openRoute(item)"
                                :to="openRoute(item)!"
                                class="truncate rounded-sm text-sm font-medium text-fg no-underline hover:underline"
                                :title="item.name"
                            >
                                {{ shownName(item, settingsStore.settings.show_extensions) }}
                            </router-link>
                            <span v-else class="truncate text-sm font-medium text-fg" :title="item.name">
                                {{ shownName(item, settingsStore.settings.show_extensions) }}
                            </span>
                            <router-link
                                :to="parentRoute(item)"
                                class="truncate text-xs text-fg-subtle no-underline hover:underline md:hidden"
                                :title="dirLabel(namesDir(item.path))"
                            >
                                {{ dirLabel(namesDir(item.path)) }}
                            </router-link>
                        </div>
                        <router-link
                            :to="parentRoute(item)"
                            class="hidden w-56 min-w-0 shrink-0 items-center gap-1.5 rounded-sm text-sm text-fg-muted no-underline hover:text-fg hover:underline md:flex"
                            :title="`Show in ${dirLabel(namesDir(item.path))}`"
                        >
                            <i class="pi pi-folder-open shrink-0 text-xs" />
                            <span class="truncate">{{ dirLabel(namesDir(item.path)) }}</span>
                        </router-link>
                        <span class="flex w-20 shrink-0 flex-col items-end">
                            <span class="text-sm font-medium tabular-nums text-fg">
                                {{ vueHelper.formatBytes(item.size_bytes) }}
                            </span>
                            <span class="text-xs tabular-nums text-fg-subtle">
                                {{ shareLabel(item.size_bytes, dashboard.files.size_bytes) }}
                            </span>
                        </span>
                    </li>
                </ol>
                <div v-else class="flex flex-col gap-4">
                    <Skeleton v-for="row in 4" :key="row" height="2.25rem" />
                </div>
            </section>
        </div>

        <FileViewer :items="largest" />
    </div>
</template>
