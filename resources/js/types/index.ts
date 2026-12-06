export interface User {
    id: number;
    name: string;
    email: string;
    is_admin: boolean;
    deactivated_at: string | null;
}

export interface Tag {
    id: number;
    name: string;
}

export interface Revision {
    id: number;
    document_id: number;
    user_id: number;
    title: string;
    body: string;
    created_at: string;
    user?: User;
}

export interface Document {
    id: number;
    user_id: number;
    created_at: string;
    updated_at: string;
    user?: User;
    co_authors?: User[];
    tags?: Tag[];
    latest_revision?: Revision;
}

export interface Comment {
    id: number;
    document_id: number;
    user_id: number;
    parent_id: number | null;
    body: string;
    edited_at: string | null;
    deleted_at: string | null;
    created_at: string;
    user?: User;
}

export interface Paginated<T> {
    data: T[];
    current_page: number;
    last_page: number;
    total: number;
    links: { url: string | null; label: string; active: boolean }[];
}

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        sharedPageProps: {
            name: string;
            status: string | null;
            user: User | null;
            tags?: Tag[];
        };
    }
}
