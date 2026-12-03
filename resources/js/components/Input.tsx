import type { InputHTMLAttributes } from 'react';

import FieldError from './FieldError';

interface Props extends InputHTMLAttributes<HTMLInputElement> {
    label?: string;
    error?: string;
    hint?: string;
}

export default function Input({ label, error, hint, className = '', name, id, ...props }: Props) {
    const inputId = id ?? name;

    return (
        <label className="block" htmlFor={inputId}>
            {label && <span className="mb-1 block text-sm font-medium text-zinc-700">{label}</span>}
            <input
                id={inputId}
                name={name}
                className={`block w-full rounded-md border bg-white px-3 py-2 text-sm text-zinc-900 shadow-sm outline-none transition placeholder:text-zinc-400 focus:border-zinc-900 focus:ring-2 focus:ring-zinc-900/10 ${
                    error ? 'border-red-300' : 'border-zinc-300'
                } ${className}`}
                {...props}
            />
            {hint && !error && <p className="mt-1 text-xs text-zinc-500">{hint}</p>}
            <FieldError message={error} />
        </label>
    );
}
