import { router } from '@inertiajs/react';

import PageHeader from '../../components/PageHeader';
import StatCard from '../../components/StatCard';
import AppLayout from '../../layouts/AppLayout';
import { formatDate } from '../../lib/dates';
import { formatMoney } from '../../lib/money';
import { ws } from '../../lib/routes';
import type { DayTotal, OrderStatus, ProductTotal, ReportFilters, Workspace } from '../../types';

export default function Index({
    workspace,
    filters,
    revenueCents,
    orderCount,
    paidOrders,
    averageOrder,
    orderCounts,
    topProducts,
    revenueByDay,
}: {
    workspace: Workspace;
    filters: ReportFilters;
    revenueCents: number;
    orderCount: number;
    paidOrders: number;
    averageOrder: number;
    orderCounts: Record<OrderStatus, number>;
    topProducts: ProductTotal[];
    revenueByDay: DayTotal[];
}) {
    const changeRange = (range: string) => {
        router.get(ws(workspace.slug, '/reports'), { range }, { preserveState: true, replace: true });
    };

    return (
        <AppLayout workspace={workspace}>
            <PageHeader
                title="Reports"
                description={`Performance for the last ${filters.range} days.`}
                actions={
                    <>
                        <a
                            href={ws(workspace.slug, '/exports/orders')}
                            className="rounded-md border border-zinc-300 bg-white px-3 py-1.5 text-sm font-medium text-zinc-700 hover:bg-zinc-50"
                        >
                            Export orders CSV
                        </a>
                        <a
                            href={ws(workspace.slug, '/exports/customers')}
                            className="rounded-md border border-zinc-300 bg-white px-3 py-1.5 text-sm font-medium text-zinc-700 hover:bg-zinc-50"
                        >
                            Export customers CSV
                        </a>
                        <select
                            value={filters.range}
                            onChange={(event) => changeRange(event.target.value)}
                            className="rounded-md border border-zinc-300 bg-white px-3 py-1.5 text-sm"
                        >
                            <option value={7}>Last 7 days</option>
                            <option value={30}>Last 30 days</option>
                            <option value={90}>Last 90 days</option>
                        </select>
                    </>
                }
            />

            <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
                <StatCard label="Revenue" value={formatMoney(revenueCents, workspace.currency)} />
                <StatCard label="Orders placed" value={orderCount} />
                <StatCard label="Paid orders" value={paidOrders} />
                <StatCard label="Average order" value={formatMoney(averageOrder, workspace.currency)} />
            </div>

            <div className="mt-6 grid gap-6 lg:grid-cols-2">
                <div className="overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-sm">
                    <h2 className="border-b border-zinc-100 px-5 py-3 text-sm font-semibold text-zinc-900">
                        Revenue by day
                    </h2>
                    {revenueByDay.length === 0 ? (
                        <p className="px-5 py-8 text-sm text-zinc-500">No payments in this range.</p>
                    ) : (
                        <table className="w-full text-left text-sm">
                            <tbody className="divide-y divide-zinc-100">
                                {revenueByDay.map((day) => (
                                    <tr key={day.date}>
                                        <td className="px-5 py-3 text-zinc-600">{formatDate(day.date)}</td>
                                        <td className="px-5 py-3 text-right font-medium text-zinc-900">
                                            {formatMoney(day.revenue_cents, workspace.currency)}
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    )}
                </div>

                <div className="space-y-6">
                    <div className="rounded-xl border border-zinc-200 bg-white p-5 shadow-sm">
                        <h2 className="text-sm font-semibold text-zinc-900">Orders by status</h2>
                        <dl className="mt-3 space-y-2 text-sm">
                            {(['pending', 'paid', 'fulfilled', 'cancelled'] as OrderStatus[]).map((status) => (
                                <div key={status} className="flex justify-between">
                                    <dt className="capitalize text-zinc-500">{status}</dt>
                                    <dd className="font-medium text-zinc-900">{orderCounts[status] ?? 0}</dd>
                                </div>
                            ))}
                        </dl>
                    </div>

                    <div className="overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-sm">
                        <h2 className="border-b border-zinc-100 px-5 py-3 text-sm font-semibold text-zinc-900">
                            Top products
                        </h2>
                        {topProducts.length === 0 ? (
                            <p className="px-5 py-8 text-sm text-zinc-500">No product sales in this range.</p>
                        ) : (
                            <table className="w-full text-left text-sm">
                                <tbody className="divide-y divide-zinc-100">
                                    {topProducts.map((product) => (
                                        <tr key={product.sku}>
                                            <td className="px-5 py-3">
                                                <p className="font-medium text-zinc-900">{product.name}</p>
                                                <p className="text-xs text-zinc-400">
                                                    {product.sku} · {product.quantity} sold
                                                </p>
                                            </td>
                                            <td className="px-5 py-3 text-right font-medium text-zinc-900">
                                                {formatMoney(product.revenue_cents, workspace.currency)}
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
