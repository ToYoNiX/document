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
