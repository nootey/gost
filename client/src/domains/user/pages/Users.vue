<script setup lang="ts">
import { onMounted, ref } from "vue";
import { useUserStore } from "../../../pkg/stores/user_store.ts";
import { useToastStore } from "../../../pkg/stores/toast_store.ts";
import StorageSummary from "../components/StorageSummary.vue";
import UsersPaginated from "../components/UsersPaginated.vue";
import type { Storage } from "../models.ts";

const userStore = useUserStore();
const toastStore = useToastStore();

const storage = ref<Storage | null>(null);
const loading = ref<boolean>(true);

// Only the newest request may write the summary, so a slow old answer cannot replace a new one.
let latestRequest = 0;

// A saved limit changes the sums, so the page reads them again after each save.
async function getStorage(): Promise<void> {
    const request = ++latestRequest;
    loading.value = true;
    try {
        const response = await userStore.getStorage();
        if (request === latestRequest) storage.value = response;
    } catch (error) {
        if (request === latestRequest) toastStore.errorResponseToast(error);
    } finally {
        if (request === latestRequest) loading.value = false;
    }
}

onMounted(getStorage);
</script>

<template>
    <div class="flex flex-col gap-8">
        <div class="flex flex-col gap-1">
            <h1 class="text-xl font-semibold tracking-tight text-fg sm:text-2xl">Users</h1>
            <p class="text-sm text-fg-muted">Everyone on this server, newest first, and the space each one takes.</p>
        </div>

        <StorageSummary :storage="storage" :loading="loading" />

        <UsersPaginated @saved="getStorage" />
    </div>
</template>
