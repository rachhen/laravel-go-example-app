import type { TextareaHTMLAttributes } from 'react';

import FieldError from './FieldError';

interface Props extends TextareaHTMLAttributes<HTMLTextAreaElement> {
    label?: string;
    error?: string;
}

export default function Textarea({ label, error, className = '', name, id, ...props }: Props) {
    const textareaId = id ?? name;

    return (
        <label className="block" htmlFor={textareaId}>
            {label && <span className="mb-1 block text-sm font-medium text-zinc-700">{label}</span>}
            <textarea
                id={textareaId}
                name={name}
                className={`block w-full rounded-md border bg-white px-3 py-2 text-sm text-zinc-900 shadow-sm outline-none transition placeholder:text-zinc-400 focus:border-zinc-900 focus:ring-2 focus:ring-zinc-900/10 ${
                    error ? 'border-red-300' : 'border-zinc-300'
                } ${className}`}
                {...props}
            />
            <FieldError message={error} />
        </label>
    );
}
