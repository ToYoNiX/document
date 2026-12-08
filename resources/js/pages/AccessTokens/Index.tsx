import { Form, Head, Link, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { ago } from '@/lib/time';
import type { AccessToken, PermissionOption } from '@/types';

const expiries = [
    ['day', 'A day'],
    ['week', 'A week'],
    ['month', 'A month'],
    ['never', 'Never'],
] as const;

function status(token: AccessToken) {
    if (token.revoked_at) return { label: `Revoked ${ago(token.revoked_at)}`, usable: false };
    if (!token.expires_at) return { label: 'Never expires', usable: true };
    if (new Date(token.expires_at) <= new Date()) return { label: `Expired ${ago(token.expires_at)}`, usable: false };

    return { label: `Expires ${ago(token.expires_at)}`, usable: true };
}

function CopyBlock({ label, text }: { label: string; text: string }) {
    const [copied, setCopied] = useState(false);

    return (
        <div className="flex flex-col gap-1">
            <p className="text-xs font-semibold text-zinc-500">{label}</p>
            <div className="flex gap-2">
                <code className="input overflow-x-auto font-mono text-xs whitespace-nowrap">{text}</code>
                <button
                    type="button"
                    className="btn"
                    onClick={() => navigator.clipboard.writeText(text).then(() => setCopied(true))}
                >
                    {copied ? 'Copied' : 'Copy'}
                </button>
            </div>
        </div>
    );
}

function NewToken({ token, mcpUrl }: { token: string; mcpUrl: string }) {
    return (
        <div className="panel mb-6 flex flex-col gap-3 border-indigo-300 p-5 dark:border-indigo-500/50">
            <div>
                <h2 className="font-bold">Your new token</h2>
                <p className="text-sm text-zinc-500">Copy it now. It won't be shown again.</p>
            </div>
            <CopyBlock label="Token" text={token} />
            <CopyBlock
                label="Add it to Claude Code"
                text={`claude mcp add --transport http document ${mcpUrl} --header "Authorization: Bearer ${token}"`}
            />
            <p className="text-xs text-zinc-500">
                Other MCP clients: connect over streamable HTTP to <code>{mcpUrl}</code> with the header{' '}
                <code>Authorization: Bearer &lt;token&gt;</code>.
            </p>
        </div>
    );
}

export default function Index({
    tokens,
    permissions,
    mcpUrl,
}: {
    tokens: AccessToken[];
    permissions: PermissionOption[];
    mcpUrl: string;
}) {
    const { token } = usePage().flash;
    const granted = (accessToken: AccessToken) =>
        permissions.filter((option) => accessToken.permissions.includes(option.permission));

    return (
        <>
            <Head title="MCP tokens" />
            <h1 className="text-2xl font-bold">MCP tokens</h1>
            <p className="mb-6 text-sm text-zinc-500">
                Let an AI agent work here as you. Anything it writes is saved under your name, and it can only do what
                you tick.
            </p>

            {typeof token === 'string' && <NewToken token={token} mcpUrl={mcpUrl} />}

            <div className="grid items-start gap-6 lg:grid-cols-[1fr_22rem]">
                <div className="panel divide-y divide-zinc-200 dark:divide-zinc-800">
                    {tokens.map((accessToken) => {
                        const { label: state, usable } = status(accessToken);

                        return (
                            <div key={accessToken.id} className={`flex gap-4 p-4 ${usable ? '' : 'opacity-60'}`}>
                                <div className="min-w-0 flex-1">
                                    <p className="font-semibold">{accessToken.name}</p>
                                    <p className="text-xs text-zinc-500">
                                        {state} ·{' '}
                                        {accessToken.last_used_at
                                            ? `last used ${ago(accessToken.last_used_at)}`
                                            : 'never used'}
                                    </p>
                                    <div className="mt-2 flex flex-wrap gap-1">
                                        {granted(accessToken).map(({ permission, label }) => (
                                            <span
                                                key={permission}
                                                className="rounded-md bg-zinc-100 px-2 py-0.5 text-xs dark:bg-zinc-800"
                                            >
                                                {label}
                                            </span>
                                        ))}
                                    </div>
                                </div>
                                {usable && (
                                    <Link
                                        href={`/access-tokens/${accessToken.id}`}
                                        method="delete"
                                        as="button"
                                        preserveScroll
                                        onBefore={() =>
                                            confirm(
                                                `Revoke "${accessToken.name}"? Agents using it lose access at once.`,
                                            )
                                        }
                                        className="btn btn-danger self-start"
                                    >
                                        Revoke
                                    </Link>
                                )}
                            </div>
                        );
                    })}
                    {!tokens.length && <p className="p-4 text-sm text-zinc-500">No tokens yet.</p>}
                </div>

                <Form action="/access-tokens" method="post" resetOnSuccess className="panel flex flex-col gap-4 p-5">
                    {({ errors, processing }) => (
                        <>
                            <h2 className="font-bold">Create token</h2>
                            <label className="flex flex-col gap-1 text-sm font-semibold">
                                Name
                                <input
                                    name="name"
                                    required
                                    placeholder="Claude on my laptop"
                                    className="input font-normal"
                                />
                                {errors.name && <span className="font-normal text-red-600">{errors.name}</span>}
                            </label>

                            <fieldset className="flex flex-col gap-2">
                                <legend className="mb-1 text-sm font-semibold">The agent may</legend>
                                {permissions.map((option) => (
                                    <label key={option.permission} className="flex gap-2 text-sm">
                                        <input
                                            name="permissions[]"
                                            type="checkbox"
                                            value={option.permission}
                                            className="mt-1 accent-indigo-600"
                                        />
                                        <span>
                                            {option.label}
                                            <span className="block text-xs text-zinc-500">{option.description}</span>
                                        </span>
                                    </label>
                                ))}
                                {errors.permissions && (
                                    <span className="text-sm text-red-600">{errors.permissions}</span>
                                )}
                            </fieldset>

                            <label className="flex flex-col gap-1 text-sm font-semibold">
                                Expires after
                                <select name="expiry" defaultValue="month" className="input font-normal">
                                    {expiries.map(([value, label]) => (
                                        <option key={value} value={value}>
                                            {label}
                                        </option>
                                    ))}
                                </select>
                                {errors.expiry && <span className="font-normal text-red-600">{errors.expiry}</span>}
                            </label>

                            <button type="submit" disabled={processing} className="btn btn-primary py-2">
                                Create token
                            </button>
                        </>
                    )}
                </Form>
            </div>
        </>
    );
}
