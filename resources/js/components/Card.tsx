import type { ReactNode } from 'react';

export default function Card({
    title,
    actions,
    children,
    className = '',
}: {
    title?: ReactNode;
    actions?: ReactNode;
    children: ReactNode;
    className?: string;
}) {
    return (
        <section className={`rounded-xl border border-zinc-200 bg-white shadow-sm ${className}`}>
            {(title || actions) && (
                <header className="flex items-center justify-between gap-3 border-b border-zinc-100 px-5 py-3">
                    {title && <h2 className="text-sm font-semibold text-zinc-900">{title}</h2>}
                    {actions}
                </header>
            )}
            <div className="p-5">{children}</div>
        </section>
    );
}
