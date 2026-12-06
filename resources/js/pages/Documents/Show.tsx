import { Head, Link, router, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import CommentThread from '@/components/CommentThread';
import Markdown from '@/components/Markdown';
import Person from '@/components/Person';
import TagPill from '@/components/TagPill';
import { ago } from '@/lib/time';
import type { Comment, Document } from '@/types';

interface Props {
    document: Document;
    comments: Comment[];
    canEdit: boolean;
    canManageCoAuthors: boolean;
}

function Section({ title, children }: { title: string; children: ReactNode }) {
    return (
        <section className="flex flex-col gap-2">
            <h2 className="text-xs font-semibold tracking-wide text-zinc-500 uppercase">{title}</h2>
            {children}
        </section>
    );
}

export default function Show({ document, comments, canEdit }: Props) {
    const { user } = usePage().props;
    const revision = document.latest_revision;

    function destroy() {
        if (confirm('Delete this document for everyone? Its history is kept, but nobody will be able to open it.')) {
            router.delete(`/documents/${document.id}`);
        }
    }

    return (
        <>
            <Head title={revision?.title} />
            <nav className="mb-3 text-xs text-zinc-500">
                <Link href="/documents" className="text-indigo-600 hover:underline dark:text-indigo-400">
                    Documents
                </Link>{' '}
                / {revision?.title}
            </nav>

            <div className="grid gap-6 lg:grid-cols-[1fr_16rem]">
                <div className="min-w-0">
                    <article className="panel p-8">
                        <h1 className="text-3xl font-bold">{revision?.title}</h1>
                        <div className="mt-3 mb-6 flex flex-wrap items-center gap-2 text-sm text-zinc-500">
                            {document.tags?.map((tag) => (
                                <TagPill key={tag.id} name={tag.name} link />
                            ))}
                            <span>
                                Last edited by{' '}
                                <b className="text-zinc-700 dark:text-zinc-300">{revision?.user?.name}</b>{' '}
                                {revision && ago(revision.created_at)}
                            </span>
                        </div>
                        <Markdown>{revision?.body ?? ''}</Markdown>
                    </article>
                    <CommentThread documentId={document.id} comments={comments} />
                </div>

                <aside className="flex flex-col gap-4 self-start">
                    <div className="panel flex flex-col gap-2 p-4">
                        {canEdit && (
                            <Link href={`/documents/${document.id}/edit`} className="btn btn-primary py-2">
                                Edit
                            </Link>
                        )}
                        <Link href={`/documents/${document.id}/revisions`} className="btn">
                            History
                        </Link>
                        {user?.is_admin && (
                            <button type="button" onClick={destroy} className="btn btn-danger">
                                Delete document
                            </button>
                        )}
                    </div>

                    <div className="panel flex flex-col gap-5 p-4">
                        <Section title="Author">{document.user && <Person user={document.user} />}</Section>
                        <Section title="Co-authors">
                            {document.co_authors?.map((coAuthor) => (
                                <Person key={coAuthor.id} user={coAuthor} />
                            ))}
                            {!document.co_authors?.length && <p className="text-sm text-zinc-500">None yet.</p>}
                        </Section>
                        <Section title="Details">
                            <dl className="grid grid-cols-2 gap-1 text-sm">
                                <dt className="text-zinc-500">Created</dt>
                                <dd className="text-right">{new Date(document.created_at).toLocaleDateString()}</dd>
                                <dt className="text-zinc-500">Updated</dt>
                                <dd className="text-right">{ago(document.updated_at)}</dd>
                            </dl>
                        </Section>
                    </div>
                </aside>
            </div>
        </>
    );
}
