import type { SelectHTMLAttributes } from 'react';

import FieldError from './FieldError';

interface Props extends SelectHTMLAttributes<HTMLSelectElement> {
    label?: string;
    error?: string;
}

export default function Select({ label, error, className = '', name, id, children, ...props }: Props) {
    const selectId = id ?? name;

    return (
        <label className="block" htmlFor={selectId}>
            {label && <span className="mb-1 block text-sm font-medium text-zinc-700">{label}</span>}
            <select
                id={selectId}
                name={name}
                className={`block w-full rounded-md border bg-white px-3 py-2 text-sm text-zinc-900 shadow-sm outline-none transition focus:border-zinc-900 focus:ring-2 focus:ring-zinc-900/10 ${
                    error ? 'border-red-300' : 'border-zinc-300'
                } ${className}`}
                {...props}
            >
                {children}
            </select>
            <FieldError message={error} />
        </label>
    );
}
