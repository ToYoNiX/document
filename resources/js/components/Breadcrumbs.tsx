import { Link } from '@inertiajs/react';
import { Fragment } from 'react';

export default function Breadcrumbs({ links, current }: { links: [href: string, label?: string][]; current?: string }) {
    return (
        <nav className="mb-3 text-xs text-zinc-500">
            {links.map(([href, label]) => (
                <Fragment key={href}>
                    <Link href={href} className="text-indigo-600 hover:underline dark:text-indigo-400">
                        {label}
                    </Link>
                    {' / '}
                </Fragment>
            ))}
            {current}
        </nav>
    );
}
