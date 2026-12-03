import type { ReactNode } from 'react';

type Tone = 'amber' | 'blue' | 'green' | 'gray' | 'red' | 'purple';

const tones: Record<Tone, string> = {
    amber: 'bg-amber-50 text-amber-700 ring-amber-200',
    blue: 'bg-blue-50 text-blue-700 ring-blue-200',
    green: 'bg-emerald-50 text-emerald-700 ring-emerald-200',
    gray: 'bg-zinc-100 text-zinc-600 ring-zinc-200',
    red: 'bg-red-50 text-red-700 ring-red-200',
    purple: 'bg-purple-50 text-purple-700 ring-purple-200',
};

export default function Badge({
    tone = 'gray',
    children,
    className = '',
}: {
    tone?: Tone;
    children: ReactNode;
    className?: string;
}) {
    return (
        <span
            className={`inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium capitalize ring-1 ring-inset ${tones[tone]} ${className}`}
        >
            {children}
        </span>
    );
}
