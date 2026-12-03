import { Link, router, usePage } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';

import Badge from '../components/Badge';
import { roleTone, ws } from '../lib/routes';
import type { SharedProps, Workspace } from '../types';

const navigation = [
    { label: 'Dashboard', path: '/' },
    { label: 'Orders', path: '/orders' },
    { label: 'Customers', path: '/customers' },
    { label: 'Products', path: '/products' },
    { label: 'Invoices', path: '/invoices' },
    { label: 'Reports', path: '/reports' },
];

export default function AppLayout({ workspace, children }: { workspace: Workspace; children: ReactNode }) {
    const page = usePage<SharedProps>();
    const { auth, workspaces, status } = page.props;
    const [mobileOpen, setMobileOpen] = useState(false);

    const base = `/w/${workspace.slug}`;
    const currentRole = workspaces.find((item) => item.slug === workspace.slug)?.role ?? 'member';
    const url = page.url.split('?')[0];

    const isActive = (path: string) =>
        path === '/' ? url === base || url === `${base}/` : url.startsWith(`${base}${path}`);

    const links = [...navigation, ...(currentRole === 'owner' ? [{ label: 'Settings', path: '/settings' }] : [])];

    const switchWorkspace = (slug: string) => {
        router.visit(ws(slug, '/'));
    };

    return (
        <div className="min-h-screen bg-zinc-50 text-zinc-900">
            <aside className="fixed inset-y-0 left-0 z-30 hidden w-64 flex-col border-r border-zinc-200 bg-white md:flex">
                <div className="border-b border-zinc-100 px-5 py-4">
                    <Link href="/workspaces" className="flex items-center gap-2 text-base font-semibold">
                        <span className="grid size-7 place-items-center rounded-lg bg-orange-600 text-xs font-bold text-white">
                            O
                        </span>
                        Orderly
                    </Link>
                </div>

                <div className="border-b border-zinc-100 px-4 py-4">
                    <label className="mb-1 block text-xs font-medium uppercase tracking-wide text-zinc-400">
                        Workspace
                    </label>
                    <select
                        value={workspace.slug}
                        onChange={(event) => switchWorkspace(event.target.value)}
                        className="w-full rounded-md border border-zinc-300 bg-white px-2 py-1.5 text-sm shadow-sm"
                    >
                        {workspaces.map((item) => (
                            <option key={item.id} value={item.slug}>
                                {item.name}
                            </option>
                        ))}
                    </select>
                    <div className="mt-2 flex items-center justify-between">
                        <Badge tone={roleTone(currentRole)}>{currentRole}</Badge>
                        <Link href="/workspaces/create" className="text-xs text-zinc-500 hover:text-zinc-900">
                            New workspace
                        </Link>
                    </div>
                </div>

                <nav className="flex-1 space-y-1 overflow-y-auto px-3 py-4">
                    {links.map((item) => (
                        <Link
                            key={item.path}
                            href={ws(workspace.slug, item.path)}
                            className={`block rounded-md px-3 py-2 text-sm font-medium transition ${
                                isActive(item.path)
                                    ? 'bg-zinc-900 text-white'
                                    : 'text-zinc-600 hover:bg-zinc-100 hover:text-zinc-900'
                            }`}
                        >
                            {item.label}
                        </Link>
                    ))}
                </nav>

                <div className="border-t border-zinc-100 px-4 py-4">
                    <p className="truncate text-sm font-medium text-zinc-900">{auth.user?.name}</p>
                    <p className="truncate text-xs text-zinc-500">{auth.user?.email}</p>
                    <button
                        type="button"
                        onClick={() => router.post('/logout')}
                        className="mt-3 text-xs font-medium text-zinc-500 hover:text-zinc-900"
                    >
                        Sign out
                    </button>
                </div>
            </aside>

            <div className="md:pl-64">
                <header className="sticky top-0 z-20 flex items-center justify-between gap-3 border-b border-zinc-200 bg-white px-4 py-3 md:hidden">
                    <Link href="/workspaces" className="text-sm font-semibold">
                        Orderly
                    </Link>
                    <div className="flex items-center gap-2">
                        <select
                            value={workspace.slug}
                            onChange={(event) => switchWorkspace(event.target.value)}
                            className="max-w-40 rounded-md border border-zinc-300 bg-white px-2 py-1 text-sm"
                        >
                            {workspaces.map((item) => (
                                <option key={item.id} value={item.slug}>
                                    {item.name}
                                </option>
                            ))}
                        </select>
                        <button
                            type="button"
                            onClick={() => setMobileOpen((open) => !open)}
                            className="rounded-md border border-zinc-300 px-3 py-1 text-sm"
                        >
                            Menu
                        </button>
                    </div>
                </header>

                {mobileOpen && (
                    <nav className="grid gap-1 border-b border-zinc-200 bg-white px-3 py-3 md:hidden">
                        {links.map((item) => (
                            <Link
                                key={item.path}
                                href={ws(workspace.slug, item.path)}
                                onClick={() => setMobileOpen(false)}
                                className={`rounded-md px-3 py-2 text-sm font-medium ${
                                    isActive(item.path) ? 'bg-zinc-900 text-white' : 'text-zinc-600'
                                }`}
                            >
                                {item.label}
                            </Link>
                        ))}
                        <button
                            type="button"
                            onClick={() => router.post('/logout')}
                            className="rounded-md px-3 py-2 text-left text-sm font-medium text-zinc-500"
                        >
                            Sign out
                        </button>
                    </nav>
                )}

                <main className="mx-auto w-full max-w-6xl px-4 py-6 sm:px-6 lg:px-8">
                    {status && (
                        <div className="mb-4 rounded-lg border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800">
                            {status}
                        </div>
                    )}
                    {children}
                </main>
            </div>
        </div>
    );
}
