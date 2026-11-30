<script setup lang="ts">
import { ref } from "vue";
import { useRegle } from "@regle/core";
import { minValue } from "@regle/rules";
import { useUserStore } from "../../../pkg/stores/user_store.ts";
import { useToastStore } from "../../../pkg/stores/toast_store.ts";
import ValidationError from "../../../pkg/components/ValidationError.vue";
import vueHelper from "../../../pkg/utils/vue_helper.ts";
import type { StorageLimitForm, User } from "../models.ts";

// GB here are binary, like formatBytes, so a limit of 50 shows as 50 GB again.
const BYTES_PER_GB = 1024 ** 3;

const props = defineProps<{ user: User | null }>();
const visible = defineModel<boolean>("visible", { required: true });
const emit = defineEmits<{ saved: [user: User] }>();

const userStore = useUserStore();
const toastStore = useToastStore();

const loading = ref<boolean>(false);

const form = ref<StorageLimitForm>({
    limit_gb: null,
});

const { r$ } = useRegle(form, {
    limit_gb: {
        minValue: minValue(0, { allowEqual: false }),
    },
});

function reset(): void {
    let limitGB: number | null = null;
    if (props.user?.storage_limit_bytes)
        limitGB = Math.round((props.user.storage_limit_bytes / BYTES_PER_GB) * 100) / 100;
    r$.$reset({ toState: { limit_gb: limitGB } });
}

async function save(): Promise<void> {
    if (loading.value || !props.user?.id) return;
    await r$.$validate();
    if (r$.$invalid) return;

    loading.value = true;
    try {
        let limitBytes: number | null = null;
        if (form.value.limit_gb) limitBytes = Math.round(form.value.limit_gb * BYTES_PER_GB);
        const response = await userStore.setStorageLimit(props.user.id, limitBytes);
        toastStore.successResponseToast(response);
        emit("saved", response.user);
        visible.value = false;
    } catch (error) {
        toastStore.errorResponseToast(error);
    } finally {
        loading.value = false;
    }
}
</script>

<template>
    <Dialog
        v-model:visible="visible"
        modal
        header="Storage limit"
        :draggable="false"
        class="w-[min(420px,calc(100vw-2rem))] rounded-2xl border-edge bg-panel"
        @show="reset"
    >
        <div class="flex flex-col gap-4">
            <p class="text-sm text-fg-muted">
                <span class="font-medium text-fg">{{ props.user?.email }}</span>
                uses {{ vueHelper.formatBytes(props.user?.used_bytes ?? 0) }}, with the trash.
            </p>

            <div class="flex flex-col gap-1">
                <ValidationError :is-required="false" :message="r$.limit_gb.$errors[0]">
                    <label for="storage-limit">Limit</label>
                </ValidationError>
                <InputNumber
                    v-model="form.limit_gb"
                    input-id="storage-limit"
                    suffix=" GB"
                    :min-fraction-digits="0"
                    :max-fraction-digits="2"
                    placeholder="No limit"
                    fluid
                    input-class="rounded-xl"
                    autofocus
                    @keydown.enter="save"
                />
                <span class="text-xs text-fg-subtle">Leave it empty for no limit. Files over the limit stay.</span>
            </div>
        </div>

        <template #footer>
            <Button label="Cancel" severity="secondary" variant="outlined" @click="visible = false" />
            <Button
                :label="loading ? 'Saving...' : 'Save'"
                :icon="loading ? 'pi pi-spin pi-spinner mr-2' : ''"
                :disabled="loading"
                @click="save"
            />
        </template>
    </Dialog>
</template>
