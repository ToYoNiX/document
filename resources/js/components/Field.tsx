import type { InputHTMLAttributes, ReactNode } from 'react';

export function FieldError({ message }: { message?: string }) {
    return message ? <span className="text-sm text-red-600">{message}</span> : null;
}

export default function Field({
    label,
    error,
    as: Wrapper = 'label',
    children,
}: {
    label: ReactNode;
    error?: string;
    as?: 'label' | 'div';
    children: ReactNode;
}) {
    return (
        <Wrapper className="flex flex-col gap-1 text-sm">
            <span className="font-semibold">{label}</span>
            {children}
            <FieldError message={error} />
        </Wrapper>
    );
}

export function TextField({
    label,
    error,
    className = '',
    ...input
}: { label: string; error?: string } & InputHTMLAttributes<HTMLInputElement>) {
    return (
        <Field label={label} error={error}>
            <input required {...input} className={`input ${className}`} />
        </Field>
    );
}
