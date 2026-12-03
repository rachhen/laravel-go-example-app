import { Link, router } from '@inertiajs/react';
import { useState } from 'react';

import Badge from '../../components/Badge';
import { buttonClass } from '../../components/Button';
import PageHeader from '../../components/PageHeader';
import Pagination from '../../components/Pagination';
import AppLayout from '../../layouts/AppLayout';
import { formatDate } from '../../lib/dates';
import { formatMoney } from '../../lib/money';
import { orderStatusTone, ws } from '../../lib/routes';
import type { Order, Paginator, Workspace } from '../../types';

interface Filters {
    q: string;
    status: string;
    sort: string;
}

const tabs = [
    { label: 'All', value: '' },
    { label: 'Pending', value: 'pending' },
    { label: 'Paid', value: 'paid' },
    { label: 'Fulfilled', value: 'fulfilled' },
    { label: 'Cancelled', value: 'cancelled' },
];

export default function Index({
    workspace,
    orders,
    filters,
}: {
    workspace: Workspace;
    orders: Paginator<Order>;
    filters: Filters;
}) {
    const [query, setQuery] = useState(filters.q ?? '');

    const go = (next: Partial<Filters>) => {
        router.get(
            ws(workspace.slug, '/orders'),
            { q: query, status: filters.status, sort: filters.sort, ...next },
            { preserveState: true, replace: true },
        );
    };

    return (
        <AppLayout workspace={workspace}>
            <PageHeader
                title="Orders"
                description={`${orders.total} order${orders.total === 1 ? '' : 's'} in this workspace.`}
                actions={
                    <Link href={ws(workspace.slug, '/orders/create')} className={buttonClass('primary')}>
                        New order
                    </Link>
                }
            />

            <div className="mb-4 flex flex-wrap items-center gap-1">
                {tabs.map((tab) => (
                    <button
                        key={tab.value}
                        type="button"
                        onClick={() => go({ status: tab.value })}
                        className={`rounded-md px-3 py-1.5 text-sm font-medium ${
                            filters.status === tab.value ? 'bg-zinc-900 text-white' : 'text-zinc-500 hover:bg-zinc-100'
                        }`}
                    >
                        {tab.label}
                    </button>
                ))}
            </div>

            <div className="mb-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                <form
                    onSubmit={(event) => {
                        event.preventDefault();
                        go({ q: query });
                    }}
                    className="flex gap-2"
                >
                    <input
                        value={query}
                        onChange={(event) => setQuery(event.target.value)}
                        placeholder="Search order number"
                        className="w-64 rounded-md border border-zinc-300 bg-white px-3 py-1.5 text-sm"
                    />
                    <button type="submit" className={buttonClass('secondary')}>
                        Search
                    </button>
                </form>

                <select
                    value={filters.sort}
                    onChange={(event) => go({ sort: event.target.value })}
                    className="rounded-md border border-zinc-300 bg-white px-3 py-1.5 text-sm"
                >
                    <option value="newest">Newest</option>
                    <option value="oldest">Oldest</option>
                    <option value="total">Highest total</option>
                    <option value="number">Order number</option>
                </select>
            </div>

            <div className="overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-sm">
                {orders.data.length === 0 ? (
                    <p className="px-5 py-12 text-center text-sm text-zinc-500">No orders match your filters.</p>
                ) : (
                    <div className="overflow-x-auto">
                        <table className="w-full text-left text-sm">
                            <thead className="border-b border-zinc-100 bg-zinc-50 text-xs uppercase tracking-wide text-zinc-400">
                                <tr>
                                    <th className="px-5 py-2 font-medium">Order</th>
                                    <th className="px-5 py-2 font-medium">Customer</th>
                                    <th className="px-5 py-2 font-medium">Status</th>
                                    <th className="px-5 py-2 text-right font-medium">Items</th>
                                    <th className="px-5 py-2 text-right font-medium">Total</th>
                                    <th className="px-5 py-2 font-medium">Placed</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-zinc-100">
                                {orders.data.map((order) => (
                                    <tr key={order.id} className="hover:bg-zinc-50">
                                        <td className="px-5 py-3">
                                            <Link
                                                href={ws(workspace.slug, `/orders/${order.id}`)}
                                                className="font-medium text-zinc-900 hover:underline"
                                            >
                                                {order.number}
                                            </Link>
                                        </td>
                                        <td className="px-5 py-3 text-zinc-600">{order.customer?.name ?? '—'}</td>
                                        <td className="px-5 py-3">
                                            <Badge tone={orderStatusTone(order.status)}>{order.status}</Badge>
                                        </td>
                                        <td className="px-5 py-3 text-right text-zinc-600">{order.items_count ?? 0}</td>
                                        <td className="px-5 py-3 text-right font-medium text-zinc-900">
                                            {formatMoney(order.total_cents, workspace.currency)}
                                        </td>
                                        <td className="px-5 py-3 text-zinc-500">{formatDate(order.placed_at)}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}
            </div>

            <div className="mt-4">
                <Pagination paginator={orders} />
            </div>
        </AppLayout>
    );
}
