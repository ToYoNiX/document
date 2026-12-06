import { Head, Link } from '@inertiajs/react';
import Markdown from '@/components/Markdown';
import Person from '@/components/Person';
import type { Document, Revision } from '@/types';

interface Props {
    document: Document;
    revisions: Revision[];
}

export default function History({ document, revisions }: Props) {
    const title = revisions[0]?.title;

    return (
        <>
            <Head title={`History of ${title}`} />
            <nav className="mb-3 text-xs text-zinc-500">
                <Link href="/documents" className="text-indigo-600 hover:underline dark:text-indigo-400">
                    Documents
                </Link>{' '}
                /{' '}
                <Link
                    href={`/documents/${document.id}`}
                    className="text-indigo-600 hover:underline dark:text-indigo-400"
                >
                    {title}
                </Link>{' '}
                / History
            </nav>
            <h1 className="text-2xl font-bold">History</h1>
            <p className="mb-6 text-sm text-zinc-500">
                {revisions.length} {revisions.length === 1 ? 'revision' : 'revisions'}. Nothing here can be edited or
                removed.
            </p>

            <ol className="flex flex-col gap-3 border-l-2 border-zinc-200 pl-6 dark:border-zinc-800">
                {revisions.map((revision, i) => (
                    <li key={revision.id} className="relative">
                        <span
                            className={`absolute top-5 -left-[31px] size-3 rounded-full border-2 border-indigo-600 ${i === 0 ? 'bg-indigo-600' : 'bg-zinc-50 dark:bg-zinc-950'}`}
                        />
                        <details open={i === 0} className="panel group">
                            <summary className="flex cursor-pointer items-center gap-3 px-4 py-3">
                                {revision.user && <Person user={revision.user} />}
                                {i === 0 && (
                                    <span className="rounded-full bg-indigo-50 px-2 text-xs text-indigo-700 dark:bg-indigo-500/15 dark:text-indigo-300">
                                        current
                                    </span>
                                )}
                                <span className="truncate text-sm text-zinc-500">{revision.title}</span>
                                <time className="ml-auto shrink-0 text-xs text-zinc-500">
                                    {new Date(revision.created_at).toLocaleString()}
                                </time>
                            </summary>
                            <div className="border-t border-zinc-200 px-6 py-4 dark:border-zinc-800">
                                <h2 className="mb-3 text-xl font-bold">{revision.title}</h2>
                                <Markdown className="prose-sm">{revision.body}</Markdown>
                            </div>
                        </details>
                    </li>
                ))}
            </ol>
        </>
    );
}
