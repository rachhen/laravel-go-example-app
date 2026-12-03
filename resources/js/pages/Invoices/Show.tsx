import { Link } from '@inertiajs/react';

import Button from '../../components/Button';
import { formatDate, formatDateTime } from '../../lib/dates';
import { formatMoney } from '../../lib/money';
import { ws } from '../../lib/routes';
import type { Invoice, Payment, Workspace } from '../../types';

export default function Show({
    workspace,
    invoice,
    payments,
}: {
    workspace: Workspace;
    invoice: Invoice;
    payments: Payment[];
}) {
    const order = invoice.order;
    const paid = payments.reduce((sum, payment) => sum + payment.amount_cents, 0);
    const balance = Math.max(0, invoice.total_cents - paid);

    return (
        <div className="min-h-screen bg-zinc-100 px-4 py-8 print:min-h-0 print:bg-white print:p-0">
            <div className="mx-auto w-full max-w-3xl print:max-w-none">
                <div className="mb-4 flex items-center justify-between print:hidden">
                    <Link
                        href={order ? ws(workspace.slug, `/orders/${order.id}`) : ws(workspace.slug, '/invoices')}
                        className="text-sm text-zinc-500 hover:text-zinc-900"
                    >
                        ← Back to order
                    </Link>
                    <Button
                        onClick={() =>
                            window.open(
                                ws(workspace.slug, `/invoices/${invoice.id}/print?auto=1`),
                                '_blank',
                                'noopener',
                            )
                        }
                    >
                        Print / Save PDF
                    </Button>
                </div>

                <article className="w-full rounded-xl border border-zinc-200 bg-white p-10 shadow-sm print:w-full print:rounded-none print:border-0 print:p-0 print:shadow-none">
                    <header className="flex items-start justify-between gap-8 border-b border-zinc-200 pb-6 print:gap-4">
                        <div>
                            <p className="text-lg font-semibold text-zinc-900">{workspace.name}</p>
                            <p className="mt-1 text-sm text-zinc-500">Invoice issued from Orderly</p>
                        </div>
                        <div className="text-right">
                            <h1 className="text-xl font-semibold text-zinc-900">Invoice</h1>
                            <p className="mt-1 text-sm text-zinc-600">{invoice.number}</p>
                        </div>
                    </header>

                    <div className="mt-6 grid gap-6 sm:grid-cols-2">
                        <div>
                            <p className="text-xs font-medium uppercase tracking-wide text-zinc-400">Billed to</p>
                            <p className="mt-2 text-sm font-medium text-zinc-900">{order?.customer?.name ?? '—'}</p>
                            <p className="text-sm text-zinc-600">{order?.customer?.email ?? ''}</p>
                            <p className="text-sm text-zinc-600">{order?.customer?.phone ?? ''}</p>
                        </div>
                        <div className="sm:text-right">
                            <dl className="space-y-1 text-sm">
                                <div className="flex justify-between sm:justify-end sm:gap-6">
                                    <dt className="text-zinc-500">Issued</dt>
                                    <dd className="text-zinc-900">{formatDate(invoice.issued_at)}</dd>
                                </div>
                                <div className="flex justify-between sm:justify-end sm:gap-6">
                                    <dt className="text-zinc-500">Due</dt>
                                    <dd className="text-zinc-900">{formatDate(invoice.due_at)}</dd>
                                </div>
                                <div className="flex justify-between sm:justify-end sm:gap-6">
                                    <dt className="text-zinc-500">Order</dt>
                                    <dd className="text-zinc-900">{order?.number ?? '—'}</dd>
                                </div>
                            </dl>
                        </div>
                    </div>

                    <table className="mt-8 w-full text-left text-sm">
                        <thead className="border-b border-zinc-200 text-xs uppercase tracking-wide text-zinc-400">
                            <tr>
                                <th className="py-2 font-medium">Description</th>
                                <th className="py-2 text-right font-medium">Qty</th>
                                <th className="py-2 text-right font-medium">Unit price</th>
                                <th className="py-2 text-right font-medium">Amount</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-zinc-100">
                            {(order?.items ?? []).map((item) => (
                                <tr key={item.id}>
                                    <td className="py-3">
                                        <p className="font-medium text-zinc-900">{item.product_name}</p>
                                        <p className="text-xs text-zinc-400">{item.sku}</p>
                                    </td>
                                    <td className="py-3 text-right text-zinc-600">{item.quantity}</td>
                                    <td className="py-3 text-right text-zinc-600">
                                        {formatMoney(item.unit_price_cents, workspace.currency)}
                                    </td>
                                    <td className="py-3 text-right text-zinc-900">
                                        {formatMoney(item.line_total_cents, workspace.currency)}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>

                    <div className="mt-6 flex justify-end">
                        <dl className="w-full max-w-xs space-y-2 text-sm">
                            <div className="flex justify-between">
                                <dt className="text-zinc-500">Total</dt>
                                <dd className="font-medium text-zinc-900">
                                    {formatMoney(invoice.total_cents, workspace.currency)}
                                </dd>
                            </div>
                            <div className="flex justify-between">
                                <dt className="text-zinc-500">Paid</dt>
                                <dd className="text-zinc-900">{formatMoney(paid, workspace.currency)}</dd>
                            </div>
                            <div className="flex justify-between border-t border-zinc-200 pt-2">
                                <dt className="font-semibold text-zinc-900">Balance due</dt>
                                <dd className="font-semibold text-zinc-900">
                                    {formatMoney(balance, workspace.currency)}
                                </dd>
                            </div>
                        </dl>
                    </div>

                    {payments.length > 0 && (
                        <section className="mt-8 border-t border-zinc-200 pt-4">
                            <h2 className="text-xs font-medium uppercase tracking-wide text-zinc-400">Payments</h2>
                            <ul className="mt-2 space-y-1 text-sm text-zinc-600">
                                {payments.map((payment) => (
                                    <li key={payment.id} className="flex justify-between">
                                        <span>
                                            {formatDateTime(payment.paid_at)} · {payment.method.replace('_', ' ')}
                                            {payment.reference ? ` · ${payment.reference}` : ''}
                                        </span>
                                        <span className="text-zinc-900">
                                            {formatMoney(payment.amount_cents, workspace.currency)}
                                        </span>
                                    </li>
                                ))}
                            </ul>
                        </section>
                    )}

                    {invoice.notes && (
                        <p className="mt-8 whitespace-pre-line border-t border-zinc-200 pt-4 text-sm text-zinc-600">
                            {invoice.notes}
                        </p>
                    )}

                    <p className="mt-8 text-center text-xs text-zinc-400">Thank you for your business.</p>
                </article>
            </div>
        </div>
    );
}
