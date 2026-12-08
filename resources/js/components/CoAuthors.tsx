import { Form, Link } from '@inertiajs/react';
import { FieldError } from '@/components/Field';
import Person from '@/components/Person';
import type { Document, User } from '@/types';

export default function CoAuthors({ document, candidates }: { document: Document; candidates?: User[] }) {
    const coAuthors = document.co_authors ?? [];
    const addable = candidates?.filter((user) => !coAuthors.some((coAuthor) => coAuthor.id === user.id)) ?? [];

    return (
        <>
            {coAuthors.map((coAuthor) => (
                <Person key={coAuthor.id} user={coAuthor}>
                    {candidates && (
                        <Link
                            href={`/documents/${document.id}/co-authors/${coAuthor.id}`}
                            method="delete"
                            as="button"
                            preserveScroll
                            title={`Remove ${coAuthor.name}`}
                            className="ml-auto px-1 text-zinc-500 hover:text-red-600"
                        >
                            ×
                        </Link>
                    )}
                </Person>
            ))}
            {!coAuthors.length && <p className="text-sm text-zinc-500">None yet.</p>}

            {candidates && addable.length > 0 && (
                <Form
                    action={`/documents/${document.id}/co-authors`}
                    method="post"
                    options={{ preserveScroll: true }}
                    className="flex flex-col gap-1"
                >
                    {({ errors, processing }) => (
                        <>
                            <div className="flex gap-2">
                                <select name="user_id" required defaultValue="" className="input py-1.5">
                                    <option value="" disabled>
                                        Add co-author…
                                    </option>
                                    {addable.map((user) => (
                                        <option key={user.id} value={user.id}>
                                            {user.name}
                                        </option>
                                    ))}
                                </select>
                                <button type="submit" disabled={processing} className="btn">
                                    Add
                                </button>
                            </div>
                            <FieldError message={errors.user_id} />
                        </>
                    )}
                </Form>
            )}
            {candidates && (
                <p className="text-xs text-zinc-500">Only you, as the original author, can add or remove co-authors.</p>
            )}
        </>
    );
}
