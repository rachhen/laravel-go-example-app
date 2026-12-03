import { Link, router } from '@inertiajs/react';
import { useState } from 'react';

import Badge from '../../components/Badge';
import { buttonClass } from '../../components/Button';
import PageHeader from '../../components/PageHeader';
import Pagination from '../../components/Pagination';
import AppLayout from '../../layouts/AppLayout';
import { formatMoney } from '../../lib/money';
import { ws } from '../../lib/routes';
import { useRole } from '../../lib/useRole';
import type { Paginator, Product, Workspace } from '../../types';

interface Filters {
    q: string;
    status: string;
    sort: string;
}

export default function Index({
    workspace,
    products,
    filters,
}: {
    workspace: Workspace;
    products: Paginator<Product>;
    filters: Filters;
}) {
    const role = useRole(workspace.slug);
    const [query, setQuery] = useState(filters.q ?? '');

    const go = (next: Partial<Filters>) => {
        router.get(
            ws(workspace.slug, '/products'),
            { q: query, status: filters.status, sort: filters.sort, ...next },
            { preserveState: true, replace: true },
        );
    };

    return (
        <AppLayout workspace={workspace}>
            <PageHeader
                title="Products"
                description="Prices are shown in the workspace currency."
                actions={
                    role !== 'member' ? (
                        <Link href={ws(workspace.slug, '/products/create')} className={buttonClass('primary')}>
                            New product
                        </Link>
                    ) : undefined
                }
            />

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
                        placeholder="Search name or SKU"
                        className="w-64 rounded-md border border-zinc-300 bg-white px-3 py-1.5 text-sm"
                    />
                    <button type="submit" className={buttonClass('secondary')}>
                        Search
                    </button>
                </form>

                <div className="flex gap-2">
                    <select
                        value={filters.status}
                        onChange={(event) => go({ status: event.target.value })}
                        className="rounded-md border border-zinc-300 bg-white px-3 py-1.5 text-sm"
                    >
                        <option value="">All</option>
                        <option value="active">Active</option>
                        <option value="inactive">Inactive</option>
                        <option value="low">Low stock</option>
                    </select>
                    <select
                        value={filters.sort}
                        onChange={(event) => go({ sort: event.target.value })}
                        className="rounded-md border border-zinc-300 bg-white px-3 py-1.5 text-sm"
                    >
                        <option value="name">Name</option>
                        <option value="price">Price</option>
                        <option value="stock">Stock</option>
                        <option value="newest">Newest</option>
                    </select>
                </div>
            </div>

            <div className="overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-sm">
                {products.data.length === 0 ? (
                    <p className="px-5 py-12 text-center text-sm text-zinc-500">No products match your filters.</p>
                ) : (
                    <div className="overflow-x-auto">
                        <table className="w-full text-left text-sm">
                            <thead className="border-b border-zinc-100 bg-zinc-50 text-xs uppercase tracking-wide text-zinc-400">
                                <tr>
                                    <th className="px-5 py-2 font-medium">Product</th>
                                    <th className="px-5 py-2 font-medium">SKU</th>
                                    <th className="px-5 py-2 text-right font-medium">Price</th>
                                    <th className="px-5 py-2 text-right font-medium">Stock</th>
                                    <th className="px-5 py-2 font-medium">Status</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-zinc-100">
                                {products.data.map((product) => (
                                    <tr key={product.id} className="hover:bg-zinc-50">
                                        <td className="px-5 py-3">
                                            {role !== 'member' ? (
                                                <Link
                                                    href={ws(workspace.slug, `/products/${product.id}/edit`)}
                                                    className="font-medium text-zinc-900 hover:underline"
                                                >
                                                    {product.name}
                                                </Link>
                                            ) : (
                                                <span className="font-medium text-zinc-900">{product.name}</span>
                                            )}
                                        </td>
                                        <td className="px-5 py-3 text-zinc-500">{product.sku}</td>
                                        <td className="px-5 py-3 text-right text-zinc-700">
                                            {formatMoney(product.price_cents, workspace.currency)}
                                        </td>
                                        <td className="px-5 py-3 text-right">
                                            <Badge
                                                tone={
                                                    product.stock === 0 ? 'red' : product.stock <= 5 ? 'amber' : 'gray'
                                                }
                                            >
                                                {product.stock}
                                            </Badge>
                                        </td>
                                        <td className="px-5 py-3">
                                            <Badge tone={product.active ? 'green' : 'gray'}>
                                                {product.active ? 'Active' : 'Inactive'}
                                            </Badge>
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}
            </div>

            <div className="mt-4">
                <Pagination paginator={products} />
            </div>
        </AppLayout>
    );
}
