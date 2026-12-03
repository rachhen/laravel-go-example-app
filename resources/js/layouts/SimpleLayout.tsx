import { Link, router, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import type { SharedProps } from '../types';

export default function SimpleLayout({ children }: { children: ReactNode }) {
    const { auth } = usePage<SharedProps>().props;

    return (
        <div className="min-h-screen bg-zinc-50 text-zinc-900">
            <header className="border-b border-zinc-200 bg-white">
                <div className="mx-auto flex max-w-5xl items-center justify-between px-4 py-4 sm:px-6">
                    <Link href="/workspaces" className="flex items-center gap-2 text-base font-semibold">
                        <span className="grid size-7 place-items-center rounded-lg bg-orange-600 text-xs font-bold text-white">
                            O
                        </span>
                        Orderly
                    </Link>
                    <div className="flex items-center gap-4 text-sm">
                        <span className="hidden text-zinc-500 sm:inline">{auth.user?.email}</span>
                        <button
                            type="button"
                            onClick={() => router.post('/logout')}
                            className="text-sm font-medium text-zinc-500 hover:text-zinc-900"
                        >
                            Sign out
                        </button>
                    </div>
                </div>
            </header>

            <main className="mx-auto w-full max-w-5xl px-4 py-8 sm:px-6">{children}</main>
        </div>
    );
}
