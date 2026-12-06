import { Head, Link, useForm } from '@inertiajs/react';
import { useState } from 'react';
import Markdown from '@/components/Markdown';
import TagPicker from '@/components/TagPicker';
import type { Document } from '@/types';

export default function Edit({ document }: { document?: Document }) {
    const [tab, setTab] = useState<'write' | 'preview'>('write');
    const { data, setData, post, put, processing, errors } = useForm({
        title: document?.latest_revision?.title ?? '',
        body: document?.latest_revision?.body ?? '',
        tags: document?.tags?.map((tag) => tag.name) ?? [],
        base_revision_id: document?.latest_revision?.id ?? 0,
    });

    function submit(event: React.FormEvent) {
        event.preventDefault();
        if (document) {
            put(`/documents/${document.id}`);
        } else {
            post('/documents');
        }
    }

    const tabClass = (active: boolean) =>
        `rounded-md px-3 py-1 text-sm ${active ? 'bg-white font-medium shadow-sm dark:bg-zinc-700' : 'text-zinc-500'}`;

    return (
        <form onSubmit={submit} className="flex flex-col gap-5">
            <Head title={document ? `Edit ${document.latest_revision?.title}` : 'New document'} />
            <div className="flex items-center justify-between gap-4">
                <h1 className="text-2xl font-bold">{document ? 'Edit document' : 'New document'}</h1>
                <div className="flex gap-2">
                    <Link href={document ? `/documents/${document.id}` : '/documents'} className="btn">
                        Cancel
                    </Link>
                    <button type="submit" disabled={processing} className="btn btn-primary">
                        {document ? 'Save revision' : 'Publish'}
                    </button>
                </div>
            </div>

            {errors.base_revision_id && document && (
                <div
                    role="alert"
                    className="rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 text-sm text-amber-900 dark:border-amber-700 dark:bg-amber-950 dark:text-amber-200"
                >
                    <b>⚠ {errors.base_revision_id}</b>{' '}
                    <a href={`/documents/${document.id}`} target="_blank" rel="noreferrer" className="underline">
                        Open the latest version in a new tab
                    </a>
                </div>
            )}

            <label className="flex flex-col gap-1 text-sm font-semibold">
                Title
                <input
                    value={data.title}
                    onChange={(event) => setData('title', event.target.value)}
                    required
                    maxLength={255}
                    className="input text-base font-normal"
                />
                {errors.title && <span className="font-normal text-red-600">{errors.title}</span>}
            </label>

            <div className="flex flex-col gap-1 text-sm font-semibold">
                <span>
                    Tags{' '}
                    <span className="font-normal text-zinc-500">
                        : pick existing ones or type a new one and press Enter
                    </span>
                </span>
                <TagPicker value={data.tags} onChange={(tags) => setData('tags', tags)} />
                {errors.tags && <span className="font-normal text-red-600">{errors.tags}</span>}
            </div>

            <div className="flex flex-col gap-1 text-sm font-semibold">
                Body
                <div className="panel overflow-hidden">
                    <div className="flex gap-1 border-b border-zinc-200 bg-zinc-100 p-1.5 dark:border-zinc-800 dark:bg-zinc-800/50">
                        {(['write', 'preview'] as const).map((name) => (
                            <button
                                key={name}
                                type="button"
                                onClick={() => setTab(name)}
                                className={tabClass(tab === name)}
                            >
                                {name === 'write' ? 'Write' : 'Preview'}
                            </button>
                        ))}
                    </div>
                    {tab === 'write' ? (
                        <textarea
                            value={data.body}
                            onChange={(event) => setData('body', event.target.value)}
                            rows={22}
                            required
                            className="w-full resize-y bg-transparent p-4 font-mono text-sm font-normal outline-none"
                        />
                    ) : (
                        <div className="min-h-96 p-6 font-normal">
                            <Markdown>{data.body || '_Nothing to preview yet._'}</Markdown>
                        </div>
                    )}
                </div>
                {errors.body && <span className="font-normal text-red-600">{errors.body}</span>}
            </div>
            {document && (
                <p className="text-xs text-zinc-500">
                    Every save adds a revision. Older versions stay in the history and can't be changed.
                </p>
            )}
        </form>
    );
}
