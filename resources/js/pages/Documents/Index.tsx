import { Head, Link } from '@inertiajs/react';
import Avatar from '@/components/Avatar';
import TagPill from '@/components/TagPill';
import { ago } from '@/lib/time';
import type { Document, Paginated } from '@/types';

interface Props {
    documents: Paginated<Document>;
    filter: { tag: string };
}

export default function Index({ documents, filter }: Props) {
    return (
        <>
            <Head title="Documents" />
            <div className="mb-6 flex items-end justify-between gap-4">
                <div>
                    <h1 className="text-2xl font-bold">{filter.tag ? `Tagged “${filter.tag}”` : 'Documents'}</h1>
                    <p className="text-sm text-zinc-500">Decisions, explorations and the reasons behind them.</p>
                </div>
                <Link href="/documents/create" className="btn btn-primary">
                    + New document
                </Link>
            </div>

            <div className="panel divide-y divide-zinc-200 dark:divide-zinc-800">
                {documents.data.map((document) => (
                    <Link
                        key={document.id}
                        href={`/documents/${document.id}`}
                        className="block px-5 py-4 hover:bg-zinc-50 dark:hover:bg-zinc-800/50"
                    >
                        <div className="flex justify-between gap-4">
                            <h2 className="font-semibold">{document.latest_revision?.title}</h2>
                            <span className="shrink-0 text-xs text-zinc-500">{ago(document.updated_at)}</span>
                        </div>
                        <div className="mt-2 flex flex-wrap items-center gap-2 text-sm text-zinc-500">
                            {document.tags?.map((tag) => (
                                <TagPill key={tag.id} name={tag.name} />
                            ))}
                            {document.user && (
                                <span className="flex items-center gap-1.5">
                                    <Avatar user={document.user} />
                                    {document.user.name}
                                    {document.user.deactivated_at && ' (former)'}
                                </span>
                            )}
                        </div>
                    </Link>
                ))}
                {documents.data.length === 0 && (
                    <p className="px-5 py-10 text-center text-sm text-zinc-500">No documents yet.</p>
                )}
            </div>

            {documents.last_page > 1 && (
                <nav className="mt-6 flex justify-center gap-1">
                    {documents.links.map((link, i) => {
                        const label = link.label.replace('&laquo; Previous', '‹').replace('Next &raquo;', '›');

                        return link.url ? (
                            <Link key={i} href={link.url} className={`btn min-w-9 ${link.active ? 'btn-primary' : ''}`}>
                                {label}
                            </Link>
                        ) : (
                            <span key={i} className="px-2 py-1.5 text-sm text-zinc-400">
                                {label}
                            </span>
                        );
                    })}
                </nav>
            )}
        </>
    );
}
