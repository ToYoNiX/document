import { usePage } from '@inertiajs/react';
import { useState } from 'react';

export default function TagPicker({ value, onChange }: { value: string[]; onChange: (tags: string[]) => void }) {
    const { tags = [] } = usePage().props;
    const [query, setQuery] = useState('');
    const name = query.trim().toLowerCase();
    const suggestions = tags.map((tag) => tag.name).filter((tag) => tag.includes(name) && !value.includes(tag));
    const isNew = name !== '' && !value.includes(name) && !tags.some((tag) => tag.name === name);

    function add(tag: string) {
        onChange([...value, tag]);
        setQuery('');
    }

    function onKeyDown(event: React.KeyboardEvent<HTMLInputElement>) {
        if (event.key === 'Enter' && name) {
            event.preventDefault();
            if (!value.includes(name)) add(name);
        } else if (event.key === 'Backspace' && !query && value.length) {
            onChange(value.slice(0, -1));
        }
    }

    return (
        <div className="group relative">
            <div className="input flex flex-wrap items-center gap-1.5 focus-within:border-indigo-500 focus-within:ring-2 focus-within:ring-indigo-500/20">
                {value.map((tag) => (
                    <span
                        key={tag}
                        className="flex items-center gap-1 rounded-full bg-indigo-50 px-2.5 py-0.5 text-xs font-semibold text-indigo-700 dark:bg-indigo-500/15 dark:text-indigo-300"
                    >
                        {tag}
                        <button
                            type="button"
                            onClick={() => onChange(value.filter((t) => t !== tag))}
                            aria-label={`Remove ${tag}`}
                        >
                            ×
                        </button>
                    </span>
                ))}
                <input
                    value={query}
                    onChange={(event) => setQuery(event.target.value)}
                    onKeyDown={onKeyDown}
                    placeholder="Add a tag…"
                    className="min-w-32 flex-1 bg-transparent outline-none"
                />
            </div>
            {(suggestions.length > 0 || isNew) && (
                <div className="panel absolute z-10 mt-1 hidden w-64 flex-col p-1 shadow-lg group-focus-within:flex">
                    {[...suggestions.slice(0, 8), ...(isNew ? [name] : [])].map((tag) => (
                        <button
                            key={tag}
                            type="button"
                            onMouseDown={(event) => event.preventDefault()}
                            onClick={() => add(tag)}
                            className="rounded-md px-3 py-1.5 text-left text-sm hover:bg-zinc-100 dark:hover:bg-zinc-800"
                        >
                            {isNew && tag === name ? (
                                <span className="text-indigo-600 dark:text-indigo-400">+ Create tag “{name}”</span>
                            ) : (
                                tag
                            )}
                        </button>
                    ))}
                </div>
            )}
        </div>
    );
}
