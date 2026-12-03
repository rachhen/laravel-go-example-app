import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

export default function AuthLayout({
    title,
    subtitle,
    children,
    footer,
}: {
    title: string;
    subtitle?: string;
    children: ReactNode;
    footer?: ReactNode;
}) {
    return (
        <div className="flex min-h-screen items-center justify-center bg-zinc-50 px-4 py-12">
            <div className="w-full max-w-md">
                <div className="mb-8 text-center">
                    <Link href="/" className="inline-flex items-center gap-2 text-xl font-semibold text-zinc-900">
                        <span className="grid size-8 place-items-center rounded-lg bg-orange-600 text-sm font-bold text-white">
                            O
                        </span>
                        Orderly
                    </Link>
                    <h1 className="mt-6 text-2xl font-semibold text-zinc-900">{title}</h1>
                    {subtitle && <p className="mt-2 text-sm text-zinc-500">{subtitle}</p>}
                </div>

                <div className="rounded-xl border border-zinc-200 bg-white p-6 shadow-sm">{children}</div>

                {footer && <div className="mt-6 text-center text-sm text-zinc-500">{footer}</div>}
            </div>
        </div>
    );
}
