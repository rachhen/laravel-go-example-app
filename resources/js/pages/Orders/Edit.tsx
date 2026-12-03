import { Link, useForm } from '@inertiajs/react';

import Button from '../../components/Button';
import PageHeader from '../../components/PageHeader';
import Select from '../../components/Select';
import Textarea from '../../components/Textarea';
import AppLayout from '../../layouts/AppLayout';
import { ws } from '../../lib/routes';
import type { Customer, Order, Workspace } from '../../types';

export default function Edit({
    workspace,
    order,
    customers,
}: {
    workspace: Workspace;
    order: Order;
    customers: Customer[];
}) {
    const form = useForm({
        customer_id: String(order.customer_id),
        notes: order.notes ?? '',
    });
    const { data, setData, processing, errors } = form;

    form.transform((data) => ({
        customer_id: Number(data.customer_id),
        notes: data.notes || null,
    }));

    const submit = (event: React.FormEvent) => {
        event.preventDefault();
        form.patch(ws(workspace.slug, `/orders/${order.id}`));
    };

    return (
        <AppLayout workspace={workspace}>
            <PageHeader
                title={`Edit ${order.number}`}
                description="Line items can't be changed after placement. Cancel and re-place the order to adjust them."
                actions={
                    <Link
                        href={ws(workspace.slug, `/orders/${order.id}`)}
                        className="text-sm text-zinc-500 hover:text-zinc-900"
                    >
                        Back to order
                    </Link>
                }
            />

            <div className="max-w-2xl rounded-xl border border-zinc-200 bg-white p-6 shadow-sm">
                <form onSubmit={submit} className="space-y-4">
                    <Select
                        label="Customer"
                        name="customer_id"
                        value={data.customer_id}
                        onChange={(event) => setData('customer_id', event.target.value)}
                        error={errors.customer_id}
                    >
                        {customers.map((customer) => (
                            <option key={customer.id} value={customer.id}>
                                {customer.name}
                            </option>
                        ))}
                    </Select>
                    <Textarea
                        label="Notes"
                        name="notes"
                        rows={4}
                        value={data.notes}
                        onChange={(event) => setData('notes', event.target.value)}
                        error={errors.notes}
                    />
                    <div className="flex items-center gap-3">
                        <Button type="submit" disabled={processing}>
                            Save changes
                        </Button>
                        <Link
                            href={ws(workspace.slug, `/orders/${order.id}`)}
                            className="text-sm text-zinc-500 hover:text-zinc-900"
                        >
                            Cancel
                        </Link>
                    </div>
                </form>
            </div>
        </AppLayout>
    );
}
