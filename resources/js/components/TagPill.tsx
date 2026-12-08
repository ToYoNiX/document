import { Link } from '@inertiajs/react';

export const pillStyle =
    'rounded-full bg-indigo-50 px-2.5 py-0.5 text-xs font-semibold text-indigo-700 dark:bg-indigo-500/15 dark:text-indigo-300';

export default function TagPill({ name, link = false }: { name: string; link?: boolean }) {
    if (!link) {
        return <span className={pillStyle}>{name}</span>;
    }

    return (
        <Link
            href={`/documents?tag=${encodeURIComponent(name)}`}
            className={`${pillStyle} hover:bg-indigo-100 dark:hover:bg-indigo-500/25`}
        >
            {name}
        </Link>
    );
}
