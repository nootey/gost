export interface User {
    id?: number;
    display_name: string;
    email: string;
    email_confirmed?: Date | null;
    role_id?: number;
    // The names of the permissions the user's role has. Only the signed-in user's own data has them.
    permissions?: string[] | null;
    // The most bytes the user's files and trash may take. Null means no limit.
    storage_limit_bytes?: number | null;
    // What the user's files and trash take, as the limit counts it. Only the users list has it.
    used_bytes?: number;
    deleted_at?: Date | null;
}

export interface UserQuery {
    cursor: string | null;
    page_size: number;
}

// The limit in GB, as the admin types it. Empty means no limit.
export interface StorageLimitForm {
    limit_gb: number | null;
}

export interface StorageLimitResponse {
    title: string;
    message: string;
    user: User;
}

// The user's own settings for the file lists and how times show. The server keeps them, so every device shares them.
export interface Settings {
    sort_favorites_first: boolean;
    sort_folders_first: boolean;
    show_hidden: boolean;
    show_extensions: boolean;
    use_24_hour_clock: boolean;
}
