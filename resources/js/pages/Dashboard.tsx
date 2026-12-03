import { Link } from '@inertiajs/react';

import Badge from '../components/Badge';
import { buttonClass } from '../components/Button';
import PageHeader from '../components/PageHeader';
import StatCard from '../components/StatCard';
import AppLayout from '../layouts/AppLayout';
import { formatDate } from '../lib/dates';
import { formatMoney } from '../lib/money';
import { orderStatusTone, ws } from '../lib/routes';
import type { Order, OrderStatus, Product, Role, Workspace } from '../types';

export default function Dashboard({
    workspace,
    role,
    recentOrders,
    lowStock,
    revenueCents,
    customerCount,
    productCount,
    orderCounts,
}: {
    workspace: Workspace;
    role: Role;
    recentOrders: Order[];
    lowStock: Product[];
    revenueCents: number;
    customerCount: number;
    productCount: number;
    orderCounts: Record<OrderStatus, number>;
}) {
    const totalOrders = Object.values(orderCounts).reduce((sum, count) => sum + count, 0);

    return (
        <AppLayout workspace={workspace}>
            <PageHeader
                title="Dashboard"
                description={`${workspace.name} at a glance — last 30 days.`}
                actions={
                    <>
                        <Link href={ws(workspace.slug, '/orders/create')} className={buttonClass('primary')}>
                            New order
                        </Link>
                        <Link href={ws(workspace.slug, '/reports')} className={buttonClass('secondary')}>
                            Reports
                        </Link>
                    </>
                }
            />

            <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
                <StatCard label="Revenue (30 days)" value={formatMoney(revenueCents, workspace.currency)} />
                <StatCard label="Orders" value={totalOrders} hint={`${orderCounts.pending ?? 0} pending`} />
                <StatCard label="Customers" value={customerCount} />
                <StatCard label="Products" value={productCount} hint={`${lowStock.length} low on stock`} />
            </div>

            <div className="mt-6 grid gap-6 lg:grid-cols-3">
                <div className="lg:col-span-2">
                    <div className="rounded-xl border border-zinc-200 bg-white shadow-sm">
                        <div className="flex items-center justify-between border-b border-zinc-100 px-5 py-3">
                            <h2 className="text-sm font-semibold text-zinc-900">Recent orders</h2>
                            <Link
                                href={ws(workspace.slug, '/orders')}
                                className="text-xs font-medium text-zinc-500 hover:text-zinc-900"
                            >
                                View all
                            </Link>
                        </div>
                        {recentOrders.length === 0 ? (
                            <p className="px-5 py-10 text-center text-sm text-zinc-500">
                                No orders yet. Create your first one.
                            </p>
                        ) : (
                            <div className="overflow-x-auto">
                                <table className="w-full text-left text-sm">
                                    <thead className="text-xs uppercase tracking-wide text-zinc-400">
                                        <tr>
                                            <th className="px-5 py-2 font-medium">Order</th>
                                            <th className="px-5 py-2 font-medium">Customer</th>
                                            <th className="px-5 py-2 font-medium">Status</th>
                                            <th className="px-5 py-2 text-right font-medium">Total</th>
                                        </tr>
                                    </thead>
                                    <tbody className="divide-y divide-zinc-100">
                                        {recentOrders.map((order) => (
                                            <tr key={order.id} className="hover:bg-zinc-50">
                                                <td className="px-5 py-3">
                                                    <Link
                                                        href={ws(workspace.slug, `/orders/${order.id}`)}
                                                        className="font-medium text-zinc-900 hover:underline"
                                                    >
                                                        {order.number}
                                                    </Link>
                                                    <p className="text-xs text-zinc-400">
                                                        {formatDate(order.placed_at)}
                                                    </p>
                                                </td>
                                                <td className="px-5 py-3 text-zinc-600">
                                                    {order.customer?.name ?? '—'}
                                                </td>
                                                <td className="px-5 py-3">
                                                    <Badge tone={orderStatusTone(order.status)}>{order.status}</Badge>
                                                </td>
                                                <td className="px-5 py-3 text-right font-medium text-zinc-900">
                                                    {formatMoney(order.total_cents, workspace.currency)}
                                                </td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            </div>
                        )}
                    </div>
                </div>

                <div className="space-y-6">
                    <div className="rounded-xl border border-zinc-200 bg-white p-5 shadow-sm">
                        <h2 className="text-sm font-semibold text-zinc-900">Orders by status</h2>
                        <dl className="mt-4 space-y-2 text-sm">
                            {(['pending', 'paid', 'fulfilled', 'cancelled'] as OrderStatus[]).map((status) => (
                                <div key={status} className="flex items-center justify-between">
                                    <dt className="capitalize text-zinc-500">{status}</dt>
                                    <dd className="font-medium text-zinc-900">{orderCounts[status] ?? 0}</dd>
                                </div>
                            ))}
                        </dl>
                    </div>

                    <div className="rounded-xl border border-zinc-200 bg-white p-5 shadow-sm">
                        <div className="flex items-center justify-between">
                            <h2 className="text-sm font-semibold text-zinc-900">Low stock</h2>
                            {role !== 'member' && (
                                <Link
                                    href={ws(workspace.slug, '/products')}
                                    className="text-xs text-zinc-500 hover:text-zinc-900"
                                >
                                    Manage
                                </Link>
                            )}
                        </div>
                        {lowStock.length === 0 ? (
                            <p className="mt-4 text-sm text-zinc-500">Everything is well stocked.</p>
                        ) : (
                            <ul className="mt-4 space-y-3">
                                {lowStock.map((product) => (
                                    <li key={product.id} className="flex items-center justify-between gap-3 text-sm">
                                        <div>
                                            <p className="font-medium text-zinc-900">{product.name}</p>
                                            <p className="text-xs text-zinc-400">{product.sku}</p>
                                        </div>
                                        <Badge tone={product.stock === 0 ? 'red' : 'amber'}>{product.stock} left</Badge>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </div>
                </div>
            </div>
        </AppLayout>
    );
}
