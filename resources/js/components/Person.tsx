import type { ReactNode } from 'react';
import Avatar from '@/components/Avatar';
import type { User } from '@/types';

export const role = (user: Pick<User, 'is_admin'>) => (user.is_admin ? 'admin' : 'member');

export default function Person({ user, children }: { user: User; children?: ReactNode }) {
    return (
        <div className={`flex items-center gap-2 text-sm ${user.deactivated_at ? 'text-zinc-500' : ''}`}>
            <Avatar user={user} />
            <span className="truncate">{user.name}</span>
            {user.deactivated_at && (
                <span className="rounded-full bg-zinc-100 px-2 text-xs text-zinc-500 dark:bg-zinc-800">former</span>
            )}
            {children}
        </div>
    );
}
