import { useAuthStore } from "../stores/auth_store.ts";

const ROOT_PERMISSION = "root_access";
export const MANAGE_USERS = "manage_users";

export function usePermissions() {
    const auth = useAuthStore();

    // The root permission passes every check, like on the server.
    const hasPermission = (perms: string | string[]): boolean => {
        const need = Array.isArray(perms) ? perms : [perms];
        const granted = auth.user?.permissions ?? [];
        if (granted.includes(ROOT_PERMISSION)) return true;
        return need.every((n) => granted.includes(n));
    };

    return { hasPermission };
}
