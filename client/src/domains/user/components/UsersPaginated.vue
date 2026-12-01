<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useUserStore } from "../../../pkg/stores/user_store.ts";
import { useToastStore } from "../../../pkg/stores/toast_store.ts";
import vueHelper from "../../../pkg/utils/vue_helper.ts";
import { useCursorPager } from "../../../pkg/utils/use_cursor_pager.ts";
import StorageLimitDialog from "./StorageLimitDialog.vue";
import type { DataTablePageEvent } from "primevue/datatable";
import type { User } from "../models.ts";

const SHARE_FORMAT = new Intl.NumberFormat(undefined, { style: "percent", maximumFractionDigits: 0 });

// The limit text, by whether the user has a limit.
const LIMIT_TEXT_CLASSES: Record<`${boolean}`, string> = {
    true: "text-fg",
    false: "text-fg-subtle",
};

// The bar turns red once the user takes the whole limit or more.
const BAR_CLASSES: Record<`${boolean}`, string> = {
    true: "bg-danger",
    false: "",
};

const emit = defineEmits<{ saved: [user: User] }>();

const userStore = useUserStore();
const toastStore = useToastStore();

const rowOptions = [25, 50, 100];

const items = ref<User[]>([]);
const loading = ref<boolean>(true);
const { pageSize, nextCursor, cursor, first, total, turn } = useCursorPager(rowOptions[1]);

const pagerTotal = computed<number>(() => total(items.value.length));

const editing = ref<User | null>(null);
const dialogVisible = ref<boolean>(false);

// Only the newest request may write the table, so a slow old page cannot replace a new one.
let latestRequest = 0;

async function getData(): Promise<void> {
    const request = ++latestRequest;
    loading.value = true;
    try {
        const response = await userStore.listUsers({ cursor: cursor.value, page_size: pageSize.value });
        if (request !== latestRequest) return;
        items.value = response.data;
        nextCursor.value = response.next_cursor;
    } catch (error) {
        if (request === latestRequest) toastStore.errorResponseToast(error);
    } finally {
        if (request === latestRequest) loading.value = false;
    }
}

async function onPage(event: DataTablePageEvent): Promise<void> {
    if (turn(event)) await getData();
}

function editLimit(user: User): void {
    editing.value = user;
    dialogVisible.value = true;
}

function onSaved(saved: User): void {
    items.value = items.value.map((item) => (item.id === saved.id ? saved : item));
    emit("saved", saved);
}

// The share of the limit the user takes. It can pass 100% when an admin sets a limit below what the user has.
function usedShare(user: User): number {
    if (!user.storage_limit_bytes) return 0;
    return (user.used_bytes ?? 0) / user.storage_limit_bytes;
}

function limitLabel(user: User): string {
    if (!user.storage_limit_bytes) return "No limit";
    return vueHelper.formatBytes(user.storage_limit_bytes);
}

function usageLabel(user: User): string {
    const used = vueHelper.formatBytes(user.used_bytes ?? 0);
    if (!user.storage_limit_bytes) return `${used}, no limit`;
    return `${used} of ${limitLabel(user)}`;
}

onMounted(getData);
</script>

<template>
    <div class="overflow-hidden rounded-2xl border border-edge bg-panel">
        <DataTable
            :value="items"
            data-key="id"
            lazy
            paginator
            :loading="loading"
            :first="first"
            :rows="pageSize"
            :total-records="pagerTotal"
            :rows-per-page-options="rowOptions"
            :paginator-template="{
                '640px': 'PrevPageLink CurrentPageReport NextPageLink',
                default: 'FirstPageLink PrevPageLink CurrentPageReport NextPageLink RowsPerPageDropdown',
            }"
            current-page-report-template="{first}–{last}"
            table-class="table-fixed"
            @page="onPage"
        >
            <template #empty>
                <div class="flex flex-col items-center gap-1 py-8 text-center">
                    <span class="font-medium text-fg">No users yet</span>
                    <span class="text-sm text-fg-muted">People who sign up show here.</span>
                </div>
            </template>

            <Column header="User">
                <template #body="{ data }">
                    <div class="flex min-w-0 flex-col">
                        <span class="truncate text-sm font-medium text-fg" :title="data.email">{{ data.email }}</span>
                        <span class="truncate text-xs text-fg-muted">{{ data.display_name }}</span>
                        <span class="text-xs text-fg-subtle tabular-nums sm:hidden">
                            {{ usageLabel(data as User) }}
                        </span>
                    </div>
                </template>
            </Column>

            <Column header="Space used" header-class="hidden w-56 sm:table-cell" body-class="hidden sm:table-cell">
                <template #body="{ data }">
                    <div class="flex flex-col gap-1.5">
                        <div class="flex items-baseline justify-between gap-3 text-sm tabular-nums">
                            <span class="text-fg">{{ vueHelper.formatBytes(data.used_bytes ?? 0) }}</span>
                            <span v-if="data.storage_limit_bytes" class="text-xs text-fg-subtle">
                                {{ SHARE_FORMAT.format(usedShare(data as User)) }}
                            </span>
                        </div>
                        <ProgressBar
                            v-if="data.storage_limit_bytes"
                            :value="Math.min(usedShare(data as User), 1) * 100"
                            :show-value="false"
                            :aria-label="`${data.email}: ${usageLabel(data as User)}`"
                            class="h-1.5 bg-inset"
                            :pt="{ value: { class: BAR_CLASSES[`${usedShare(data as User) >= 1}`] } }"
                        />
                    </div>
                </template>
            </Column>

            <Column header="Limit" header-class="hidden w-32 sm:table-cell" body-class="hidden sm:table-cell">
                <template #body="{ data }">
                    <span class="text-sm tabular-nums" :class="LIMIT_TEXT_CLASSES[`${!!data.storage_limit_bytes}`]">
                        {{ limitLabel(data as User) }}
                    </span>
                </template>
            </Column>

            <Column header-class="w-14" body-class="text-right">
                <template #body="{ data }">
                    <Button
                        icon="pi pi-pencil"
                        severity="secondary"
                        variant="text"
                        rounded
                        :aria-label="`Edit the storage limit of ${data.email}`"
                        @click="editLimit(data as User)"
                    />
                </template>
            </Column>
        </DataTable>

        <StorageLimitDialog v-model:visible="dialogVisible" :user="editing" @saved="onSaved" />
    </div>
</template>
