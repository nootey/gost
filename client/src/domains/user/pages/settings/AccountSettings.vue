<script setup lang="ts">
import { ref } from "vue";
import { useRegle } from "@regle/core";
import { minLength, required, sameAs } from "@regle/rules";
import { useAuthStore } from "../../../../pkg/stores/auth_store.ts";
import { useToastStore } from "../../../../pkg/stores/toast_store.ts";
import ValidationError from "../../../../pkg/components/ValidationError.vue";
import type { ChangePasswordForm } from "../../../auth/models.ts";

const authStore = useAuthStore();
const toastStore = useToastStore();

const loading = ref<boolean>(false);

const form = ref<ChangePasswordForm>({
    current_password: "",
    password: "",
    password_confirmation: "",
});

const { r$ } = useRegle(form, {
    current_password: {
        required,
    },
    password: {
        required,
        minLength: minLength(8),
    },
    password_confirmation: {
        required,
        sameAs: sameAs(() => form.value.password),
    },
});

async function changePassword(): Promise<void> {
    if (loading.value) return;
    await r$.$validate();
    if (r$.$invalid) return;

    loading.value = true;
    try {
        const response = await authStore.changePassword(form.value);
        toastStore.successResponseToast(response);
        r$.$reset({ toState: { current_password: "", password: "", password_confirmation: "" } });
    } catch (error) {
        toastStore.errorResponseToast(error);
    } finally {
        loading.value = false;
    }
}
</script>

<template>
    <div class="mx-auto flex max-w-2xl flex-col gap-6">
        <section class="flex flex-col gap-2">
            <h2 class="px-1 text-xs font-semibold tracking-wide text-fg-muted uppercase">Password</h2>
            <div class="flex flex-col gap-4 rounded-2xl border border-edge bg-panel p-4 sm:p-5">
                <p class="text-sm text-fg-muted">
                    After the change, your other devices and browsers are signed out. This one stays signed in.
                </p>

                <div class="flex flex-col gap-1">
                    <ValidationError :is-required="true" :message="r$.current_password.$errors[0]">
                        <label for="current_password">Current password</label>
                    </ValidationError>
                    <InputText
                        id="current_password"
                        v-model="form.current_password"
                        type="password"
                        autocomplete="current-password"
                        :disabled="loading"
                        class="w-full rounded-xl"
                    />
                </div>

                <div class="flex flex-col gap-1">
                    <ValidationError :is-required="true" :message="r$.password.$errors[0]">
                        <label for="password">New password</label>
                    </ValidationError>
                    <InputText
                        id="password"
                        v-model="form.password"
                        type="password"
                        autocomplete="new-password"
                        :disabled="loading"
                        class="w-full rounded-xl"
                    />
                </div>

                <div class="flex flex-col gap-1">
                    <ValidationError :is-required="true" :message="r$.password_confirmation.$errors[0]">
                        <label for="password_confirmation">Confirm new password</label>
                    </ValidationError>
                    <InputText
                        id="password_confirmation"
                        v-model="form.password_confirmation"
                        type="password"
                        autocomplete="new-password"
                        :disabled="loading"
                        class="w-full rounded-xl"
                        @keydown.enter="changePassword"
                    />
                </div>

                <div class="flex justify-end">
                    <Button
                        :label="loading ? 'Changing...' : 'Change password'"
                        :icon="loading ? 'pi pi-spin pi-spinner mr-2' : ''"
                        :disabled="loading"
                        class="w-full sm:w-auto"
                        @click="changePassword"
                    />
                </div>
            </div>
        </section>
    </div>
</template>
