import { Link } from '@inertiajs/react';

import Badge from '../../components/Badge';
import PageHeader from '../../components/PageHeader';
import Pagination from '../../components/Pagination';
import AppLayout from '../../layouts/AppLayout';
import { formatDate } from '../../lib/dates';
import { formatMoney } from '../../lib/money';
import { orderStatusTone, ws } from '../../lib/routes';
import type { Invoice, Paginator, Workspace } from '../../types';

export default function Index({ workspace, invoices }: { workspace: Workspace; invoices: Paginator<Invoice> }) {
    return (
        <AppLayout workspace={workspace}>
            <PageHeader
                title="Invoices"
                description="Invoices are generated from orders and can be printed or saved as PDF."
            />

            <div className="overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-sm">
                {invoices.data.length === 0 ? (
                    <p className="px-5 py-12 text-center text-sm text-zinc-500">
                        No invoices yet. Open a paid order and choose “Issue invoice”.
                    </p>
                ) : (
                    <div className="overflow-x-auto">
                        <table className="w-full text-left text-sm">
                            <thead className="border-b border-zinc-100 bg-zinc-50 text-xs uppercase tracking-wide text-zinc-400">
                                <tr>
                                    <th className="px-5 py-2 font-medium">Invoice</th>
                                    <th className="px-5 py-2 font-medium">Order</th>
                                    <th className="px-5 py-2 font-medium">Customer</th>
                                    <th className="px-5 py-2 font-medium">Issued</th>
                                    <th className="px-5 py-2 font-medium">Status</th>
                                    <th className="px-5 py-2 text-right font-medium">Total</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-zinc-100">
                                {invoices.data.map((invoice) => (
                                    <tr key={invoice.id} className="hover:bg-zinc-50">
                                        <td className="px-5 py-3">
                                            <Link
                                                href={ws(workspace.slug, `/invoices/${invoice.id}`)}
                                                className="font-medium text-zinc-900 hover:underline"
                                            >
                                                {invoice.number}
                                            </Link>
                                        </td>
                                        <td className="px-5 py-3 text-zinc-600">{invoice.order?.number ?? '—'}</td>
                                        <td className="px-5 py-3 text-zinc-600">
                                            {invoice.order?.customer?.name ?? '—'}
                                        </td>
                                        <td className="px-5 py-3 text-zinc-500">{formatDate(invoice.issued_at)}</td>
                                        <td className="px-5 py-3">
                                            {invoice.order && (
                                                <Badge tone={orderStatusTone(invoice.order.status)}>
                                                    {invoice.order.status}
                                                </Badge>
                                            )}
                                        </td>
                                        <td className="px-5 py-3 text-right font-medium text-zinc-900">
                                            {formatMoney(invoice.total_cents, workspace.currency)}
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}
            </div>

            <div className="mt-4">
                <Pagination paginator={invoices} />
            </div>
        </AppLayout>
    );
}
