import { defineStore } from "pinia";
import apiClient from "../api/api_client.ts";
import type { Page } from "../api/api_models.ts";
import type { Storage, StorageLimitResponse, User, UserQuery } from "../../domains/user/models.ts";

// The users page of an admin. The server answers 403 to a user without the manage_users permission.
export const useUserStore = defineStore("user", {
    state: () => ({
        apiPrefix: "users",
    }),
    actions: {
        async listUsers(query: UserQuery): Promise<Page<User>> {
            const response = await apiClient.get<Page<User>>(this.apiPrefix, { params: { ...query } });
            return response.data;
        },

        async getStorage(): Promise<Storage> {
            const response = await apiClient.get<Storage>(`${this.apiPrefix}/storage`);
            return response.data;
        },

        // A null limit removes it.
        async setStorageLimit(id: number, limitBytes: number | null): Promise<StorageLimitResponse> {
            const response = await apiClient.put<StorageLimitResponse>(`${this.apiPrefix}/${id}/storage-limit`, {
                storage_limit_bytes: limitBytes,
            });
            return response.data;
        },
    },
});
