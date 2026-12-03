import { Link, useForm } from '@inertiajs/react';

import ActionButton from '../../components/ActionButton';
import Badge from '../../components/Badge';
import Button, { buttonClass } from '../../components/Button';
import PageHeader from '../../components/PageHeader';
import Select from '../../components/Select';
import Input from '../../components/Input';
import AppLayout from '../../layouts/AppLayout';
import { formatDate, formatDateTime } from '../../lib/dates';
import { formatMoney, fromCents, toCents } from '../../lib/money';
import { orderStatusTone, ws } from '../../lib/routes';
import type { Order, Payment, Workspace } from '../../types';

const methods = [
    { value: 'cash', label: 'Cash' },
    { value: 'card', label: 'Card' },
    { value: 'bank_transfer', label: 'Bank transfer' },
    { value: 'other', label: 'Other' },
];

export default function Show({
    workspace,
    order,
    payments,
    balanceCents,
    canEdit,
    canCancel,
    canFulfill,
    canPay,
    canInvoice,
    canVoid,
}: {
    workspace: Workspace;
    order: Order;
    payments: Payment[];
    balanceCents: number;
    canEdit: boolean;
    canCancel: boolean;
    canFulfill: boolean;
    canPay: boolean;
    canInvoice: boolean;
    canVoid: boolean;
}) {
    const paymentForm = useForm({
        amount: fromCents(balanceCents > 0 ? balanceCents : order.total_cents),
        method: 'card',
        reference: '',
    });

    const orderPath = ws(workspace.slug, `/orders/${order.id}`);
    const paymentErrors = paymentForm.errors as Record<string, string>;

    paymentForm.transform((data) => ({
        amount_cents: toCents(data.amount),
        method: data.method,
        reference: data.reference || null,
    }));

    const submitPayment = (event: React.FormEvent) => {
        event.preventDefault();
        paymentForm.post(`${orderPath}/payments`, {
            preserveScroll: true,
            onSuccess: () => paymentForm.reset('reference'),
        });
    };

    return (
        <AppLayout workspace={workspace}>
            <PageHeader
                title={
                    <span className="flex items-center gap-3">
                        {order.number}
                        <Badge tone={orderStatusTone(order.status)}>{order.status}</Badge>
                    </span>
                }
                description={`Placed ${formatDateTime(order.placed_at)}`}
                actions={
                    <>
                        {canEdit && (
                            <Link href={`${orderPath}/edit`} className={buttonClass('secondary')}>
                                Edit
                            </Link>
                        )}
                        {canFulfill && (
                            <ActionButton url={`${orderPath}/fulfillment`} variant="primary">
                                Fulfill
                            </ActionButton>
                        )}
                        {canCancel && (
                            <ActionButton
                                url={`${orderPath}/cancellation`}
                                variant="danger"
                                confirmMessage="Cancel this order and restore its stock?"
                            >
                                Cancel order
                            </ActionButton>
                        )}
                        {order.invoice ? (
                            <Link
                                href={ws(workspace.slug, `/invoices/${order.invoice.id}`)}
                                className={buttonClass('secondary')}
                            >
                                View invoice
                            </Link>
                        ) : (
                            canInvoice && (
                                <ActionButton url={`${orderPath}/invoice`} variant="secondary">
                                    Issue invoice
                                </ActionButton>
                            )
                        )}
                        <Link
                            href={ws(workspace.slug, '/orders')}
                            className="text-sm text-zinc-500 hover:text-zinc-900"
                        >
                            All orders
                        </Link>
                    </>
                }
            />

            <div className="grid gap-6 lg:grid-cols-3">
                <div className="space-y-6 lg:col-span-2">
                    <div className="overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-sm">
                        <h2 className="border-b border-zinc-100 px-5 py-3 text-sm font-semibold text-zinc-900">
                            Items
                        </h2>
                        <table className="w-full text-left text-sm">
                            <thead className="border-b border-zinc-100 text-xs uppercase tracking-wide text-zinc-400">
                                <tr>
                                    <th className="px-5 py-2 font-medium">Product</th>
                                    <th className="px-5 py-2 text-right font-medium">Unit price</th>
                                    <th className="px-5 py-2 text-right font-medium">Qty</th>
                                    <th className="px-5 py-2 text-right font-medium">Total</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-zinc-100">
                                {(order.items ?? []).map((item) => (
                                    <tr key={item.id}>
                                        <td className="px-5 py-3">
                                            <p className="font-medium text-zinc-900">{item.product_name}</p>
                                            <p className="text-xs text-zinc-400">{item.sku}</p>
                                        </td>
                                        <td className="px-5 py-3 text-right text-zinc-600">
                                            {formatMoney(item.unit_price_cents, workspace.currency)}
                                        </td>
                                        <td className="px-5 py-3 text-right text-zinc-600">{item.quantity}</td>
                                        <td className="px-5 py-3 text-right font-medium text-zinc-900">
                                            {formatMoney(item.line_total_cents, workspace.currency)}
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                            <tfoot className="border-t border-zinc-100 text-sm">
                                <tr>
                                    <td colSpan={3} className="px-5 py-2 text-right text-zinc-500">
                                        Subtotal
                                    </td>
                                    <td className="px-5 py-2 text-right text-zinc-900">
                                        {formatMoney(order.subtotal_cents, workspace.currency)}
                                    </td>
                                </tr>
                                <tr>
                                    <td colSpan={3} className="px-5 py-3 text-right font-semibold text-zinc-900">
                                        Total
                                    </td>
                                    <td className="px-5 py-3 text-right text-base font-semibold text-zinc-900">
                                        {formatMoney(order.total_cents, workspace.currency)}
                                    </td>
                                </tr>
                            </tfoot>
                        </table>
                    </div>

                    <div className="rounded-xl border border-zinc-200 bg-white shadow-sm">
                        <div className="flex items-center justify-between border-b border-zinc-100 px-5 py-3">
                            <h2 className="text-sm font-semibold text-zinc-900">Payments</h2>
                            <span className="text-xs text-zinc-500">
                                Paid {formatMoney(order.total_cents - balanceCents, workspace.currency)} · Balance{' '}
                                {formatMoney(balanceCents, workspace.currency)}
                            </span>
                        </div>

                        {payments.length === 0 ? (
                            <p className="px-5 py-6 text-sm text-zinc-500">No payments recorded.</p>
                        ) : (
                            <table className="w-full text-left text-sm">
                                <thead className="border-b border-zinc-100 text-xs uppercase tracking-wide text-zinc-400">
                                    <tr>
                                        <th className="px-5 py-2 font-medium">Date</th>
                                        <th className="px-5 py-2 font-medium">Method</th>
                                        <th className="px-5 py-2 font-medium">Reference</th>
                                        <th className="px-5 py-2 text-right font-medium">Amount</th>
                                        <th className="px-5 py-2" />
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-zinc-100">
                                    {payments.map((payment) => (
                                        <tr key={payment.id}>
                                            <td className="px-5 py-3 text-zinc-600">{formatDate(payment.paid_at)}</td>
                                            <td className="px-5 py-3 capitalize text-zinc-600">
                                                {payment.method.replace('_', ' ')}
                                            </td>
                                            <td className="px-5 py-3 text-zinc-500">{payment.reference ?? '—'}</td>
                                            <td className="px-5 py-3 text-right font-medium text-zinc-900">
                                                {formatMoney(payment.amount_cents, workspace.currency)}
                                            </td>
                                            <td className="px-5 py-3 text-right">
                                                {canVoid && (
                                                    <ActionButton
                                                        url={`${orderPath}/payments/${payment.id}`}
                                                        method="delete"
                                                        variant="ghost"
                                                        confirmMessage="Void this payment?"
                                                    >
                                                        Void
                                                    </ActionButton>
                                                )}
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        )}

                        {canPay && (
                            <form
                                onSubmit={submitPayment}
                                className="grid gap-3 border-t border-zinc-100 bg-zinc-50 p-5 sm:grid-cols-4 sm:items-end"
                            >
                                <Input
                                    label="Amount"
                                    name="amount"
                                    type="number"
                                    min="0.01"
                                    step="0.01"
                                    value={paymentForm.data.amount}
                                    onChange={(event) => paymentForm.setData('amount', event.target.value)}
                                    error={paymentErrors.amount_cents}
                                />
                                <Select
                                    label="Method"
                                    name="method"
                                    value={paymentForm.data.method}
                                    onChange={(event) => paymentForm.setData('method', event.target.value)}
                                    error={paymentForm.errors.method}
                                >
                                    {methods.map((method) => (
                                        <option key={method.value} value={method.value}>
                                            {method.label}
                                        </option>
                                    ))}
                                </Select>
                                <Input
                                    label="Reference"
                                    name="reference"
                                    value={paymentForm.data.reference}
                                    onChange={(event) => paymentForm.setData('reference', event.target.value)}
                                    error={paymentForm.errors.reference}
                                />
                                <Button type="submit" disabled={paymentForm.processing}>
                                    Record payment
                                </Button>
                            </form>
                        )}
                    </div>

                    <div className="rounded-xl border border-zinc-200 bg-white shadow-sm">
                        <h2 className="border-b border-zinc-100 px-5 py-3 text-sm font-semibold text-zinc-900">
                            Activity
                        </h2>
                        <ol className="space-y-4 p-5">
                            {(order.events ?? []).map((event) => (
                                <li key={event.id} className="flex gap-3">
                                    <span className="mt-1 size-2 shrink-0 rounded-full bg-orange-500" />
                                    <div>
                                        <p className="text-sm text-zinc-700">{event.description}</p>
                                        <p className="text-xs text-zinc-400">{formatDateTime(event.created_at)}</p>
                                    </div>
                                </li>
                            ))}
                        </ol>
                    </div>
                </div>

                <div className="space-y-6">
                    <div className="rounded-xl border border-zinc-200 bg-white p-5 shadow-sm">
                        <h2 className="text-sm font-semibold text-zinc-900">Customer</h2>
                        {order.customer ? (
                            <div className="mt-3 text-sm">
                                <Link
                                    href={ws(workspace.slug, `/customers/${order.customer.id}`)}
                                    className="font-medium text-zinc-900 hover:underline"
                                >
                                    {order.customer.name}
                                </Link>
                                <p className="text-zinc-500">{order.customer.email ?? 'No email'}</p>
                                <p className="text-zinc-500">{order.customer.phone ?? 'No phone'}</p>
                            </div>
                        ) : (
                            <p className="mt-3 text-sm text-zinc-500">No customer loaded.</p>
                        )}
                    </div>

                    <div className="rounded-xl border border-zinc-200 bg-white p-5 shadow-sm">
                        <h2 className="text-sm font-semibold text-zinc-900">Summary</h2>
                        <dl className="mt-3 space-y-2 text-sm">
                            <div className="flex justify-between">
                                <dt className="text-zinc-500">Subtotal</dt>
                                <dd className="text-zinc-900">
                                    {formatMoney(order.subtotal_cents, workspace.currency)}
                                </dd>
                            </div>
                            <div className="flex justify-between">
                                <dt className="text-zinc-500">Total</dt>
                                <dd className="font-medium text-zinc-900">
                                    {formatMoney(order.total_cents, workspace.currency)}
                                </dd>
                            </div>
                            <div className="flex justify-between">
                                <dt className="text-zinc-500">Balance</dt>
                                <dd className="font-medium text-zinc-900">
                                    {formatMoney(balanceCents, workspace.currency)}
                                </dd>
                            </div>
                        </dl>
                        {order.notes && (
                            <div className="mt-4 border-t border-zinc-100 pt-3">
                                <p className="text-xs uppercase tracking-wide text-zinc-400">Notes</p>
                                <p className="mt-1 whitespace-pre-line text-sm text-zinc-600">{order.notes}</p>
                            </div>
                        )}
                    </div>
                </div>
            </div>
        </AppLayout>
    );
}
