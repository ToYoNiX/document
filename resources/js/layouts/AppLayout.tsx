import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import Avatar from '@/components/Avatar';
import ThemeToggle from '@/components/ThemeToggle';

function NavLink({ href, active, children }: { href: string; active: boolean; children: ReactNode }) {
    const state = active
        ? 'bg-indigo-50 font-semibold text-indigo-700 dark:bg-indigo-500/15 dark:text-indigo-300'
        : 'hover:bg-zinc-100 dark:hover:bg-zinc-800';

    return (
        <Link href={href} className={`flex items-center gap-2 rounded-lg px-3 py-2 text-sm ${state}`}>
            {children}
        </Link>
    );
}

export default function AppLayout({ children }: { children: ReactNode }) {
    const { url, props } = usePage();
    const { name, user, canManageUsers, tags = [] } = props;
    const path = url.split('?')[0];
    const activeTag = new URLSearchParams(url.split('?')[1]).get('tag');

    return (
        <div className="flex min-h-screen">
            <aside className="sticky top-0 flex h-screen w-60 shrink-0 flex-col gap-1 border-r border-zinc-200 bg-white p-3 dark:border-zinc-800 dark:bg-zinc-900">
                <Link href="/documents" className="mb-4 flex items-center gap-2 px-3 pt-2 font-bold">
                    <span className="flex size-6 items-center justify-center rounded-md bg-indigo-600 text-xs text-white">
                        D
                    </span>
                    {name}
                </Link>
                <NavLink href="/documents" active={path === '/documents' && !activeTag}>
                    Documents
                </NavLink>
                <NavLink href="/documents/create" active={path === '/documents/create'}>
                    New document
                </NavLink>
                <NavLink href="/access-tokens" active={path === '/access-tokens'}>
                    MCP tokens
                </NavLink>
                {canManageUsers && (
                    <NavLink href="/users" active={path === '/users'}>
                        Users
                    </NavLink>
                )}

                <p className="mt-5 mb-1 px-3 text-xs font-semibold tracking-wide text-zinc-500 uppercase">Tags</p>
                <nav className="flex flex-col gap-0.5 overflow-y-auto">
                    {tags.map((tag) => (
                        <NavLink
                            key={tag.id}
                            href={`/documents?tag=${encodeURIComponent(tag.name)}`}
                            active={activeTag === tag.name}
                        >
                            <span className="size-1.5 rounded-full bg-indigo-400" />
                            {tag.name}
                        </NavLink>
                    ))}
                </nav>

                {user && (
                    <div className="mt-auto flex items-center gap-2 border-t border-zinc-200 px-1 pt-3 dark:border-zinc-800">
                        <Avatar user={user} size="md" />
                        <div className="min-w-0 flex-1 text-sm leading-tight">
                            <p className="truncate font-semibold">{user.name}</p>
                            <p className="text-xs text-zinc-500">{user.is_admin ? 'admin' : 'member'}</p>
                        </div>
                        <ThemeToggle />
                        <Link
                            href="/logout"
                            method="post"
                            as="button"
                            className="btn border-0 bg-transparent px-2 dark:bg-transparent"
                            title="Log out"
                        >
                            ⎋
                        </Link>
                    </div>
                )}
            </aside>
            <main className="min-w-0 flex-1 px-10 py-8">
                <div className="mx-auto max-w-6xl">{children}</div>
            </main>
        </div>
    );
}
