import { Link, useForm } from '@inertiajs/react';

import Button from '../../components/Button';
import Input from '../../components/Input';
import PageHeader from '../../components/PageHeader';
import SimpleLayout from '../../layouts/SimpleLayout';

export default function Create() {
    const { data, setData, post, processing, errors } = useForm({ name: '' });

    const submit = (event: React.FormEvent) => {
        event.preventDefault();
        post('/workspaces');
    };

    return (
        <SimpleLayout>
            <PageHeader
                title="New workspace"
                description="Give it a name. You can invite your team after it's created."
                actions={
                    <Link href="/workspaces" className="text-sm font-medium text-zinc-500 hover:text-zinc-900">
                        Back to workspaces
                    </Link>
                }
            />

            <div className="max-w-lg rounded-xl border border-zinc-200 bg-white p-6 shadow-sm">
                <form onSubmit={submit} className="space-y-4">
                    <Input
                        label="Workspace name"
                        name="name"
                        autoFocus
                        value={data.name}
                        onChange={(event) => setData('name', event.target.value)}
                        error={errors.name}
                        placeholder="Northwind Traders"
                        required
                    />
                    <div className="flex items-center gap-3">
                        <Button type="submit" disabled={processing}>
                            {processing ? 'Creating…' : 'Create workspace'}
                        </Button>
                        <Link href="/workspaces" className="text-sm text-zinc-500 hover:text-zinc-900">
                            Cancel
                        </Link>
                    </div>
                </form>
            </div>
        </SimpleLayout>
    );
}
