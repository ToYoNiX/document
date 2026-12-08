import { Form, router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import Avatar from '@/components/Avatar';
import { FieldError } from '@/components/Field';
import Markdown from '@/components/Markdown';
import { ago } from '@/lib/time';
import type { Comment } from '@/types';

function CommentForm(props: {
    action: string;
    method: 'post' | 'put';
    name: string;
    parentId?: number;
    body?: string;
    submit: string;
    onDone?: () => void;
}) {
    return (
        <Form
            action={props.action}
            method={props.method}
            errorBag={props.name}
            transform={(data) => ({ ...data, _form: props.name, ...(props.parentId && { parent_id: props.parentId }) })}
            options={{ preserveScroll: true }}
            resetOnSuccess
            onSuccess={props.onDone}
            className="flex flex-col gap-2"
        >
            {({ errors, processing }) => (
                <>
                    <textarea
                        name="body"
                        defaultValue={props.body}
                        rows={3}
                        required
                        autoFocus={!!props.onDone}
                        placeholder="Ask why, add context, or explain something…"
                        className="input"
                    />
                    <FieldError message={errors.body} />
                    <div className="flex items-center justify-end gap-2">
                        <span className="mr-auto text-xs text-zinc-500">Markdown supported</span>
                        {props.onDone && (
                            <button type="button" onClick={props.onDone} className="btn">
                                Cancel
                            </button>
                        )}
                        <button type="submit" disabled={processing} className="btn btn-primary">
                            {props.submit}
                        </button>
                    </div>
                </>
            )}
        </Form>
    );
}

function Item({ comment, replies }: { comment: Comment; replies: Map<number | null, Comment[]> }) {
    const { editableComments, canDeleteComments } = usePage<{
        editableComments: number[];
        canDeleteComments: boolean;
    }>().props;
    const [mode, setMode] = useState<'read' | 'reply' | 'edit'>('read');
    const [collapsed, setCollapsed] = useState(false);
    const children = replies.get(comment.id) ?? [];
    const deleted = comment.deleted_at !== null;

    function destroy() {
        if (confirm('Delete this comment? Replies to it stay.')) {
            router.delete(`/comments/${comment.id}`, { preserveScroll: true });
        }
    }

    return (
        <div className="flex flex-col gap-1">
            <div className="flex items-center gap-2 text-sm">
                {comment.user ? (
                    <Avatar user={comment.user} />
                ) : (
                    <span className="size-6 rounded-full bg-zinc-300 dark:bg-zinc-700" />
                )}
                <b className={deleted ? 'text-zinc-500' : ''}>{comment.user?.name ?? '[deleted]'}</b>
                <span className="text-zinc-500">· {ago(comment.created_at)}</span>
                {comment.edited_at && <span className="text-zinc-500">· edited</span>}
                <button
                    type="button"
                    onClick={() => setCollapsed(!collapsed)}
                    className="text-xs text-zinc-500 hover:text-indigo-600"
                >
                    {collapsed ? `[+${children.length}]` : '[–]'}
                </button>
            </div>

            {!collapsed && (
                <div className="ml-3 flex flex-col gap-2 border-l-2 border-zinc-200 pl-5 hover:border-indigo-300 dark:border-zinc-800 dark:hover:border-indigo-500/50">
                    {mode === 'edit' ? (
                        <CommentForm
                            action={`/comments/${comment.id}`}
                            method="put"
                            name={`comment-${comment.id}`}
                            body={comment.body}
                            submit="Save"
                            onDone={() => setMode('read')}
                        />
                    ) : deleted ? (
                        <p className="text-sm text-zinc-500 italic">This comment was deleted by an admin.</p>
                    ) : (
                        <Markdown className="prose-sm">{comment.body}</Markdown>
                    )}

                    <div className="flex gap-3 text-xs font-medium text-zinc-500">
                        <button type="button" onClick={() => setMode('reply')} className="hover:text-indigo-600">
                            ↩ Reply
                        </button>
                        {editableComments.includes(comment.id) && (
                            <button type="button" onClick={() => setMode('edit')} className="hover:text-indigo-600">
                                Edit
                            </button>
                        )}
                        {!deleted && canDeleteComments && (
                            <button
                                type="button"
                                onClick={destroy}
                                className="text-red-600 hover:underline dark:text-red-400"
                            >
                                Delete
                            </button>
                        )}
                    </div>

                    {mode === 'reply' && (
                        <CommentForm
                            action={`/documents/${comment.document_id}/comments`}
                            method="post"
                            name={`reply-${comment.id}`}
                            parentId={comment.id}
                            submit="Reply"
                            onDone={() => setMode('read')}
                        />
                    )}
                    {children.map((child) => (
                        <Item key={child.id} comment={child} replies={replies} />
                    ))}
                </div>
            )}
        </div>
    );
}

export default function CommentThread({ documentId, comments }: { documentId: number; comments: Comment[] }) {
    const replies = new Map<number | null, Comment[]>();
    for (const comment of comments) {
        replies.set(comment.parent_id, [...(replies.get(comment.parent_id) ?? []), comment]);
    }

    return (
        <section className="mt-8 flex flex-col gap-5">
            <h2 className="text-lg font-bold">
                Discussion <span className="font-normal text-zinc-500">· {comments.length}</span>
            </h2>
            <div className="panel p-4">
                <CommentForm
                    action={`/documents/${documentId}/comments`}
                    method="post"
                    name="comment"
                    submit="Comment"
                />
            </div>
            {(replies.get(null) ?? []).map((comment) => (
                <Item key={comment.id} comment={comment} replies={replies} />
            ))}
        </section>
    );
}
