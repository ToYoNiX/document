import { usePage } from '@inertiajs/react';

export default function Brand({ large = false }: { large?: boolean }) {
    const { name } = usePage().props;
    const mark = large ? 'size-7 text-sm' : 'size-6 text-xs';

    return (
        <>
            <span className={`flex items-center justify-center rounded-md bg-indigo-600 text-white ${mark}`}>
                {name.charAt(0)}
            </span>
            {name}
        </>
    );
}
