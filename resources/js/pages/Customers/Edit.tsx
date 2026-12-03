import { Link, useForm } from '@inertiajs/react';

import Button from '../../components/Button';
import Input from '../../components/Input';
import PageHeader from '../../components/PageHeader';
import Textarea from '../../components/Textarea';
import AppLayout from '../../layouts/AppLayout';
import { ws } from '../../lib/routes';
import type { Customer, Workspace } from '../../types';

export default function Edit({ workspace, customer }: { workspace: Workspace; customer: Customer }) {
    const { data, setData, patch, processing, errors } = useForm({
        name: customer.name,
        email: customer.email ?? '',
        phone: customer.phone ?? '',
        notes: customer.notes ?? '',
    });

    const submit = (event: React.FormEvent) => {
        event.preventDefault();
        patch(ws(workspace.slug, `/customers/${customer.id}`));
    };

    return (
        <AppLayout workspace={workspace}>
            <PageHeader
                title={`Edit ${customer.name}`}
                actions={
                    <Link
                        href={ws(workspace.slug, `/customers/${customer.id}`)}
                        className="text-sm text-zinc-500 hover:text-zinc-900"
                    >
                        Back to customer
                    </Link>
                }
            />

            <div className="max-w-2xl rounded-xl border border-zinc-200 bg-white p-6 shadow-sm">
                <form onSubmit={submit} className="space-y-4">
                    <Input
                        label="Name"
                        name="name"
                        autoFocus
                        value={data.name}
                        onChange={(event) => setData('name', event.target.value)}
                        error={errors.name}
                        required
                    />
                    <div className="grid gap-4 sm:grid-cols-2">
                        <Input
                            label="Email"
                            name="email"
                            type="email"
                            value={data.email}
                            onChange={(event) => setData('email', event.target.value)}
                            error={errors.email}
                        />
                        <Input
                            label="Phone"
                            name="phone"
                            value={data.phone}
                            onChange={(event) => setData('phone', event.target.value)}
                            error={errors.phone}
                        />
                    </div>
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
                            href={ws(workspace.slug, `/customers/${customer.id}`)}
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
