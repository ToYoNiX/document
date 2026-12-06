import type { User } from '@/types';

const colors = ['bg-violet-600', 'bg-pink-700', 'bg-emerald-700', 'bg-amber-700', 'bg-cyan-700', 'bg-indigo-600'];

export function initials(name: string) {
    return name
        .split(/\s+/)
        .slice(0, 2)
        .map((part) => part[0]?.toUpperCase())
        .join('');
}

export default function Avatar({
    user,
    size = 'sm',
}: {
    user: Pick<User, 'id' | 'name' | 'deactivated_at'>;
    size?: 'sm' | 'md';
}) {
    const color = user.deactivated_at ? 'bg-zinc-400 dark:bg-zinc-600' : colors[user.id % colors.length];
    const dimensions = size === 'sm' ? 'size-6 text-[10px]' : 'size-8 text-xs';

    return (
        <span
            className={`inline-flex shrink-0 items-center justify-center rounded-full font-bold text-white ${color} ${dimensions}`}
        >
            {initials(user.name)}
        </span>
    );
}
