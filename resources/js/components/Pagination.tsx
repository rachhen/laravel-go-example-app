import { Link } from '@inertiajs/react';

import type { Paginator } from '../types';

export default function Pagination<T>({ paginator }: { paginator: Paginator<T> }) {
    if (!paginator || paginator.last_page <= 1) {
        return null;
    }

    return (
        <nav className="flex flex-wrap items-center gap-1" aria-label="Pagination">
            {paginator.links.map((link, index) =>
                link.url ? (
                    <Link
                        key={`${link.label}-${index}`}
                        href={link.url}
                        preserveScroll
                        className={`rounded-md px-3 py-1.5 text-sm ${
                            link.active
                                ? 'bg-zinc-900 text-white'
                                : 'border border-zinc-200 bg-white text-zinc-600 hover:bg-zinc-50'
                        }`}
                        dangerouslySetInnerHTML={{ __html: link.label }}
                    />
                ) : (
                    <span
                        key={`${link.label}-${index}`}
                        className="rounded-md border border-zinc-100 bg-zinc-50 px-3 py-1.5 text-sm text-zinc-400"
                        dangerouslySetInnerHTML={{ __html: link.label }}
                    />
                ),
            )}
        </nav>
    );
}
