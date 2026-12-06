import { Form, Head, Link, usePage } from '@inertiajs/react';
import Person from '@/components/Person';
import type { User } from '@/types';

function Field({
    label,
    error,
    ...input
}: { label: string; error?: string } & React.InputHTMLAttributes<HTMLInputElement>) {
    return (
        <label className="flex flex-col gap-1 text-sm font-semibold">
            {label}
            <input {...input} required className="input font-normal" />
            {error && <span className="font-normal text-red-600">{error}</span>}
        </label>
    );
}

export default function Index({ users }: { users: User[] }) {
    const { user: me } = usePage().props;

    return (
        <>
            <Head title="Users" />
            <h1 className="text-2xl font-bold">Users</h1>
            <p className="mb-6 text-sm text-zinc-500">There's no sign-up. Admins create every account here.</p>

            <div className="grid items-start gap-6 lg:grid-cols-[1fr_20rem]">
                <div className="panel overflow-x-auto">
                    <table className="w-full text-sm">
                        <thead className="border-b border-zinc-200 text-left text-xs tracking-wide text-zinc-500 uppercase dark:border-zinc-800">
                            <tr>
                                <th className="px-4 py-3 font-semibold">Name</th>
                                <th className="px-4 py-3 font-semibold">Email</th>
                                <th className="px-4 py-3 font-semibold">Role</th>
                                <th className="px-4 py-3" />
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-zinc-200 dark:divide-zinc-800">
                            {users.map((user) => (
                                <tr key={user.id}>
                                    <td className="px-4 py-3">
                                        <Person user={user}>
                                            {user.id === me?.id && <span className="text-xs text-zinc-500">(you)</span>}
                                        </Person>
                                    </td>
                                    <td className="px-4 py-3 text-zinc-500">{user.email}</td>
                                    <td className="px-4 py-3">{user.is_admin ? 'admin' : 'member'}</td>
                                    <td className="px-4 py-3 text-right">
                                        {user.id !== me?.id && (
                                            <Link
                                                href={`/users/${user.id}/deactivation`}
                                                method={user.deactivated_at ? 'delete' : 'post'}
                                                as="button"
                                                preserveScroll
                                                onBefore={() =>
                                                    !!user.deactivated_at ||
                                                    confirm(
                                                        `Deactivate ${user.name}? They won't be able to log in, but everything they wrote stays.`,
                                                    )
                                                }
                                                className={`btn ${user.deactivated_at ? '' : 'btn-danger'}`}
                                            >
                                                {user.deactivated_at ? 'Reactivate' : 'Deactivate'}
                                            </Link>
                                        )}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>

                <Form action="/users" method="post" resetOnSuccess className="panel flex flex-col gap-4 p-5">
                    {({ errors, processing }) => (
                        <>
                            <h2 className="font-bold">Create account</h2>
                            <Field label="Name" name="name" error={errors.name} />
                            <Field label="Email" name="email" type="email" error={errors.email} />
                            <Field
                                label="Temporary password"
                                name="password"
                                type="password"
                                minLength={8}
                                autoComplete="new-password"
                                error={errors.password}
                            />
                            <label className="flex items-center gap-2 text-sm">
                                <input name="is_admin" type="checkbox" value="true" className="accent-indigo-600" />
                                Make admin
                            </label>
                            <button type="submit" disabled={processing} className="btn btn-primary py-2">
                                Create account
                            </button>
                        </>
                    )}
                </Form>
            </div>
        </>
    );
}
