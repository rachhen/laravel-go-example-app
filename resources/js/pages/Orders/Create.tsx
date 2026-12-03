import { Link, useForm } from '@inertiajs/react';

import Button, { buttonClass } from '../../components/Button';
import Input from '../../components/Input';
import PageHeader from '../../components/PageHeader';
import Select from '../../components/Select';
import Textarea from '../../components/Textarea';
import AppLayout from '../../layouts/AppLayout';
import { formatMoney } from '../../lib/money';
import { ws } from '../../lib/routes';
import type { Customer, Product, Workspace } from '../../types';

interface ItemRow {
    product_id: string;
    quantity: string;
}

export default function Create({
    workspace,
    customers,
    products,
}: {
    workspace: Workspace;
    customers: Customer[];
    products: Product[];
}) {
    const form = useForm<{
        customer_id: string;
        notes: string;
        items: ItemRow[];
    }>({
        customer_id: customers[0] ? String(customers[0].id) : '',
        notes: '',
        items: [{ product_id: '', quantity: '1' }],
    });
    const { data, setData, processing, errors } = form;

    form.transform((data) => ({
        customer_id: Number(data.customer_id),
        notes: data.notes || null,
        items: data.items.map((item) => ({
            product_id: Number(item.product_id),
            quantity: Number(item.quantity),
        })),
    }));

    const productById = (id: string) => products.find((product) => String(product.id) === id);

    const subtotal = data.items.reduce((sum, item) => {
        const product = productById(item.product_id);
        const quantity = Number(item.quantity) || 0;

        return sum + (product ? product.price_cents * quantity : 0);
    }, 0);

    const setItem = (index: number, patch: Partial<ItemRow>) => {
        setData(
            'items',
            data.items.map((item, position) => (position === index ? { ...item, ...patch } : item)),
        );
    };

    const addItem = () => {
        setData('items', [...data.items, { product_id: '', quantity: '1' }]);
    };

    const removeItem = (index: number) => {
        setData(
            'items',
            data.items.filter((_, position) => position !== index),
        );
    };

    const submit = (event: React.FormEvent) => {
        event.preventDefault();
        form.post(ws(workspace.slug, '/orders'));
    };

    return (
        <AppLayout workspace={workspace}>
            <PageHeader
                title="New order"
                description="Stock is reserved as soon as the order is placed."
                actions={
                    <Link href={ws(workspace.slug, '/orders')} className="text-sm text-zinc-500 hover:text-zinc-900">
                        Back to orders
                    </Link>
                }
            />

            {customers.length === 0 && (
                <div className="mb-4 rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800">
                    You need a customer first.{' '}
                    <Link href={ws(workspace.slug, '/customers/create')} className="font-medium underline">
                        Add a customer
                    </Link>
                    .
                </div>
            )}

            {products.length === 0 && (
                <div className="mb-4 rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800">
                    You need an active product first.{' '}
                    <Link href={ws(workspace.slug, '/products/create')} className="font-medium underline">
                        Add a product
                    </Link>
                    .
                </div>
            )}

            <form onSubmit={submit} className="space-y-6">
                <div className="rounded-xl border border-zinc-200 bg-white p-6 shadow-sm">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <Select
                            label="Customer"
                            name="customer_id"
                            value={data.customer_id}
                            onChange={(event) => setData('customer_id', event.target.value)}
                            error={errors.customer_id}
                            required
                        >
                            <option value="">Choose a customer</option>
                            {customers.map((customer) => (
                                <option key={customer.id} value={customer.id}>
                                    {customer.name}
                                    {customer.email ? ` — ${customer.email}` : ''}
                                </option>
                            ))}
                        </Select>
                    </div>
                </div>

                <div className="rounded-xl border border-zinc-200 bg-white shadow-sm">
                    <div className="flex items-center justify-between border-b border-zinc-100 px-5 py-3">
                        <h2 className="text-sm font-semibold text-zinc-900">Line items</h2>
                        <Button variant="secondary" onClick={addItem}>
                            Add item
                        </Button>
                    </div>

                    <div className="space-y-4 p-5">
                        {errors.items && (
                            <p className="rounded-md border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700">
                                {errors.items}
                            </p>
                        )}

                        {data.items.map((item, index) => {
                            const product = productById(item.product_id);
                            const quantity = Number(item.quantity) || 0;

                            return (
                                <div key={index} className="grid gap-3 sm:grid-cols-12 sm:items-end">
                                    <div className="sm:col-span-6">
                                        <Select
                                            label={index === 0 ? 'Product' : undefined}
                                            name={`product_${index}`}
                                            value={item.product_id}
                                            onChange={(event) => setItem(index, { product_id: event.target.value })}
                                            error={errors[`items.${index}.product_id`]}
                                        >
                                            <option value="">Choose a product</option>
                                            {products.map((option) => (
                                                <option key={option.id} value={option.id}>
                                                    {option.name} ({option.sku}) — {option.stock} in stock
                                                </option>
                                            ))}
                                        </Select>
                                    </div>
                                    <div className="sm:col-span-2">
                                        <Input
                                            label={index === 0 ? 'Qty' : undefined}
                                            name={`quantity_${index}`}
                                            type="number"
                                            min="1"
                                            max={product?.stock ?? undefined}
                                            value={item.quantity}
                                            onChange={(event) => setItem(index, { quantity: event.target.value })}
                                            error={errors[`items.${index}.quantity`]}
                                        />
                                    </div>
                                    <div className="sm:col-span-3">
                                        <p className="pb-2 text-sm text-zinc-500">
                                            {product
                                                ? `${formatMoney(product.price_cents, workspace.currency)} × ${quantity} = ${formatMoney(
                                                      product.price_cents * quantity,
                                                      workspace.currency,
                                                  )}`
                                                : '—'}
                                        </p>
                                    </div>
                                    <div className="sm:col-span-1">
                                        <Button
                                            variant="ghost"
                                            onClick={() => removeItem(index)}
                                            disabled={data.items.length === 1}
                                            className="w-full"
                                        >
                                            Remove
                                        </Button>
                                    </div>
                                </div>
                            );
                        })}
                    </div>

                    <div className="flex items-center justify-end gap-6 border-t border-zinc-100 px-5 py-4 text-sm">
                        <span className="text-zinc-500">Subtotal</span>
                        <span className="text-lg font-semibold text-zinc-900">
                            {formatMoney(subtotal, workspace.currency)}
                        </span>
                    </div>
                </div>

                <div className="rounded-xl border border-zinc-200 bg-white p-6 shadow-sm">
                    <Textarea
                        label="Notes"
                        name="notes"
                        rows={3}
                        value={data.notes}
                        onChange={(event) => setData('notes', event.target.value)}
                        error={errors.notes}
                        placeholder="Delivery instructions, purchase order number, and so on."
                    />
                </div>

                <div className="flex items-center gap-3">
                    <Button type="submit" disabled={processing || customers.length === 0 || products.length === 0}>
                        {processing ? 'Placing order…' : 'Place order'}
                    </Button>
                    <Link href={ws(workspace.slug, '/orders')} className={buttonClass('ghost')}>
                        Cancel
                    </Link>
                </div>
            </form>
        </AppLayout>
    );
}
