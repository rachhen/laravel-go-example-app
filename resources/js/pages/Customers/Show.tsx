import { Link, router } from '@inertiajs/react';

import Badge from '../../components/Badge';
import Button, { buttonClass } from '../../components/Button';
import PageHeader from '../../components/PageHeader';
import AppLayout from '../../layouts/AppLayout';
import { formatDate } from '../../lib/dates';
import { formatMoney } from '../../lib/money';
import { orderStatusTone, ws } from '../../lib/routes';
import { useRole } from '../../lib/useRole';
import type { Customer, Order, Workspace } from '../../types';

export default function Show({
    workspace,
    customer,
    orders,
}: {
    workspace: Workspace;
    customer: Customer;
    orders: Order[];
}) {
    const role = useRole(workspace.slug);
    const canDelete = role !== 'member';

    const destroy = () => {
        if (!window.confirm(`Delete ${customer.name}? This cannot be undone.`)) {
            return;
        }

        router.delete(ws(workspace.slug, `/customers/${customer.id}`));
    };

    return (
        <AppLayout workspace={workspace}>
            <PageHeader
                title={customer.name}
                description={`Customer since ${formatDate(customer.created_at)}`}
                actions={
                    <>
                        <Link
                            href={ws(workspace.slug, `/customers/${customer.id}/edit`)}
                            className={buttonClass('secondary')}
                        >
                            Edit
                        </Link>
                        {canDelete && (
                            <Button variant="danger" onClick={destroy}>
                                Delete
                            </Button>
                        )}
                        <Link
                            href={ws(workspace.slug, '/customers')}
                            className="text-sm text-zinc-500 hover:text-zinc-900"
                        >
                            All customers
                        </Link>
                    </>
                }
            />

            <div className="grid gap-6 lg:grid-cols-3">
                <div className="rounded-xl border border-zinc-200 bg-white p-5 shadow-sm">
                    <h2 className="text-sm font-semibold text-zinc-900">Details</h2>
                    <dl className="mt-4 space-y-3 text-sm">
                        <div>
                            <dt className="text-xs uppercase tracking-wide text-zinc-400">Email</dt>
                            <dd className="text-zinc-700">{customer.email ?? '—'}</dd>
                        </div>
                        <div>
                            <dt className="text-xs uppercase tracking-wide text-zinc-400">Phone</dt>
                            <dd className="text-zinc-700">{customer.phone ?? '—'}</dd>
                        </div>
                        <div>
                            <dt className="text-xs uppercase tracking-wide text-zinc-400">Orders</dt>
                            <dd className="text-zinc-700">{customer.orders_count ?? orders.length}</dd>
                        </div>
                        <div>
                            <dt className="text-xs uppercase tracking-wide text-zinc-400">Notes</dt>
                            <dd className="whitespace-pre-line text-zinc-700">{customer.notes || '—'}</dd>
                        </div>
                    </dl>
                </div>

                <div className="lg:col-span-2">
                    <div className="rounded-xl border border-zinc-200 bg-white shadow-sm">
                        <div className="flex items-center justify-between border-b border-zinc-100 px-5 py-3">
                            <h2 className="text-sm font-semibold text-zinc-900">Recent orders</h2>
                            <Link
                                href={ws(workspace.slug, '/orders')}
                                className="text-xs font-medium text-zinc-500 hover:text-zinc-900"
                            >
                                All orders
                            </Link>
                        </div>
                        {orders.length === 0 ? (
                            <p className="px-5 py-10 text-center text-sm text-zinc-500">No orders yet.</p>
                        ) : (
                            <table className="w-full text-left text-sm">
                                <thead className="border-b border-zinc-100 text-xs uppercase tracking-wide text-zinc-400">
                                    <tr>
                                        <th className="px-5 py-2 font-medium">Order</th>
                                        <th className="px-5 py-2 font-medium">Status</th>
                                        <th className="px-5 py-2 font-medium">Items</th>
                                        <th className="px-5 py-2 text-right font-medium">Total</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-zinc-100">
                                    {orders.map((order) => (
                                        <tr key={order.id} className="hover:bg-zinc-50">
                                            <td className="px-5 py-3">
                                                <Link
                                                    href={ws(workspace.slug, `/orders/${order.id}`)}
                                                    className="font-medium text-zinc-900 hover:underline"
                                                >
                                                    {order.number}
                                                </Link>
                                                <p className="text-xs text-zinc-400">{formatDate(order.placed_at)}</p>
                                            </td>
                                            <td className="px-5 py-3">
                                                <Badge tone={orderStatusTone(order.status)}>{order.status}</Badge>
                                            </td>
                                            <td className="px-5 py-3 text-zinc-600">{order.items_count ?? 0}</td>
                                            <td className="px-5 py-3 text-right font-medium text-zinc-900">
                                                {formatMoney(order.total_cents, workspace.currency)}
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        )}
                    </div>
                </div>
            </div>
        </AppLayout>
    );
}
