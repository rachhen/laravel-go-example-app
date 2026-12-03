import { Link, router, useForm } from '@inertiajs/react';

import Button from '../../components/Button';
import Input from '../../components/Input';
import PageHeader from '../../components/PageHeader';
import Textarea from '../../components/Textarea';
import AppLayout from '../../layouts/AppLayout';
import { formatDate } from '../../lib/dates';
import { fromCents, toCents } from '../../lib/money';
import { ws } from '../../lib/routes';
import type { Product, Workspace } from '../../types';

export default function Edit({ workspace, product }: { workspace: Workspace; product: Product }) {
    const form = useForm({
        name: product.name,
        sku: product.sku,
        description: product.description ?? '',
        price: fromCents(product.price_cents),
        stock: String(product.stock),
        active: product.active,
    });
    const { data, setData, processing, errors } = form;
    const fieldErrors = errors as Record<string, string>;

    form.transform((data) => ({
        name: data.name,
        sku: data.sku,
        description: data.description || null,
        price_cents: toCents(data.price),
        stock: Number(data.stock),
        active: data.active,
    }));

    const submit = (event: React.FormEvent) => {
        event.preventDefault();
        form.patch(ws(workspace.slug, `/products/${product.id}`));
    };

    const destroy = () => {
        if (!window.confirm(`Delete ${product.name}? This cannot be undone.`)) {
            return;
        }

        router.delete(ws(workspace.slug, `/products/${product.id}`));
    };

    return (
        <AppLayout workspace={workspace}>
            <PageHeader
                title={`Edit ${product.name}`}
                description={`Added ${formatDate(product.created_at)}`}
                actions={
                    <>
                        <Button variant="danger" onClick={destroy}>
                            Delete
                        </Button>
                        <Link
                            href={ws(workspace.slug, '/products')}
                            className="text-sm text-zinc-500 hover:text-zinc-900"
                        >
                            Back to products
                        </Link>
                    </>
                }
            />

            <div className="max-w-2xl rounded-xl border border-zinc-200 bg-white p-6 shadow-sm">
                <form onSubmit={submit} className="space-y-4">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <Input
                            label="Name"
                            name="name"
                            autoFocus
                            value={data.name}
                            onChange={(event) => setData('name', event.target.value)}
                            error={errors.name}
                            required
                        />
                        <Input
                            label="SKU"
                            name="sku"
                            value={data.sku}
                            onChange={(event) => setData('sku', event.target.value)}
                            error={errors.sku}
                            required
                        />
                    </div>
                    <div className="grid gap-4 sm:grid-cols-2">
                        <Input
                            label={`Price (${workspace.currency})`}
                            name="price"
                            type="number"
                            min="0"
                            step="0.01"
                            value={data.price}
                            onChange={(event) => setData('price', event.target.value)}
                            error={fieldErrors.price_cents}
                            required
                        />
                        <Input
                            label="Stock"
                            name="stock"
                            type="number"
                            min="0"
                            step="1"
                            value={data.stock}
                            onChange={(event) => setData('stock', event.target.value)}
                            error={errors.stock}
                            required
                        />
                    </div>
                    <Textarea
                        label="Description"
                        name="description"
                        rows={3}
                        value={data.description}
                        onChange={(event) => setData('description', event.target.value)}
                        error={errors.description}
                    />
                    <label className="flex items-center gap-2 text-sm text-zinc-600">
                        <input
                            type="checkbox"
                            checked={data.active}
                            onChange={(event) => setData('active', event.target.checked)}
                            className="size-4 rounded border-zinc-300"
                        />
                        Available to order
                    </label>
                    <div className="flex items-center gap-3">
                        <Button type="submit" disabled={processing}>
                            Save changes
                        </Button>
                        <Link
                            href={ws(workspace.slug, '/products')}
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
