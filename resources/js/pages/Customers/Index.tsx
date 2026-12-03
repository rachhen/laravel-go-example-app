import { Link, router } from '@inertiajs/react';
import { useState } from 'react';

import Badge from '../../components/Badge';
import { buttonClass } from '../../components/Button';
import PageHeader from '../../components/PageHeader';
import Pagination from '../../components/Pagination';
import AppLayout from '../../layouts/AppLayout';
import { formatDate } from '../../lib/dates';
import { ws } from '../../lib/routes';
import type { Customer, Paginator, Workspace } from '../../types';

interface Filters {
    q: string;
    sort: string;
}

export default function Index({
    workspace,
    customers,
    filters,
}: {
    workspace: Workspace;
    customers: Paginator<Customer>;
    filters: Filters;
}) {
    const [query, setQuery] = useState(filters.q ?? '');

    const search = (event: React.FormEvent) => {
        event.preventDefault();
        router.get(
            ws(workspace.slug, '/customers'),
            { q: query, sort: filters.sort },
            { preserveState: true, replace: true },
        );
    };

    return (
        <AppLayout workspace={workspace}>
            <PageHeader
                title="Customers"
                description={`${customers.total} customer${customers.total === 1 ? '' : 's'} in this workspace.`}
                actions={
                    <Link href={ws(workspace.slug, '/customers/create')} className={buttonClass('primary')}>
                        New customer
                    </Link>
                }
            />

            <div className="mb-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                <form onSubmit={search} className="flex gap-2">
                    <input
                        value={query}
                        onChange={(event) => setQuery(event.target.value)}
                        placeholder="Search name or email"
                        className="w-64 rounded-md border border-zinc-300 bg-white px-3 py-1.5 text-sm"
                    />
                    <button type="submit" className={buttonClass('secondary')}>
                        Search
                    </button>
                </form>

                <select
                    value={filters.sort}
                    onChange={(event) =>
                        router.get(
                            ws(workspace.slug, '/customers'),
                            { q: filters.q, sort: event.target.value },
                            { preserveState: true, replace: true },
                        )
                    }
                    className="rounded-md border border-zinc-300 bg-white px-3 py-1.5 text-sm"
                >
                    <option value="name">Name</option>
                    <option value="newest">Newest</option>
                    <option value="oldest">Oldest</option>
                </select>
            </div>

            <div className="overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-sm">
                {customers.data.length === 0 ? (
                    <p className="px-5 py-12 text-center text-sm text-zinc-500">No customers match your search.</p>
                ) : (
                    <div className="overflow-x-auto">
                        <table className="w-full text-left text-sm">
                            <thead className="border-b border-zinc-100 bg-zinc-50 text-xs uppercase tracking-wide text-zinc-400">
                                <tr>
                                    <th className="px-5 py-2 font-medium">Name</th>
                                    <th className="px-5 py-2 font-medium">Email</th>
                                    <th className="px-5 py-2 font-medium">Phone</th>
                                    <th className="px-5 py-2 font-medium">Orders</th>
                                    <th className="px-5 py-2 font-medium">Added</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-zinc-100">
                                {customers.data.map((customer) => (
                                    <tr key={customer.id} className="hover:bg-zinc-50">
                                        <td className="px-5 py-3">
                                            <Link
                                                href={ws(workspace.slug, `/customers/${customer.id}`)}
                                                className="font-medium text-zinc-900 hover:underline"
                                            >
                                                {customer.name}
                                            </Link>
                                        </td>
                                        <td className="px-5 py-3 text-zinc-600">{customer.email ?? '—'}</td>
                                        <td className="px-5 py-3 text-zinc-600">{customer.phone ?? '—'}</td>
                                        <td className="px-5 py-3">
                                            <Badge tone="gray">{customer.orders_count ?? 0}</Badge>
                                        </td>
                                        <td className="px-5 py-3 text-zinc-500">{formatDate(customer.created_at)}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}
            </div>

            <div className="mt-4">
                <Pagination paginator={customers} />
            </div>
        </AppLayout>
    );
}
