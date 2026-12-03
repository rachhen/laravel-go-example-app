import type { ReactNode } from 'react';

export default function EmptyState({ title, children }: { title: string; children?: ReactNode }) {
    return (
        <div className="rounded-xl border border-dashed border-zinc-300 bg-white px-6 py-12 text-center">
            <p className="text-sm font-medium text-zinc-900">{title}</p>
            {children && <div className="mt-1 text-sm text-zinc-500">{children}</div>}
        </div>
    );
}
