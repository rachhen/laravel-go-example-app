import { router, useForm } from '@inertiajs/react';

import Badge from '../../components/Badge';
import Button from '../../components/Button';
import Card from '../../components/Card';
import Input from '../../components/Input';
import PageHeader from '../../components/PageHeader';
import Select from '../../components/Select';
import AppLayout from '../../layouts/AppLayout';
import { roleTone, ws } from '../../lib/routes';
import type { Membership, Role, Workspace } from '../../types';

export default function Settings({
    workspace,
    members,
    role,
}: {
    workspace: Workspace;
    members: Membership[];
    role: Role;
}) {
    const rename = useForm({ name: workspace.name });
    const addMember = useForm({ email: '', role: 'member' as Role });

    const submitName = (event: React.FormEvent) => {
        event.preventDefault();
        rename.patch(ws(workspace.slug, '/settings'), { preserveScroll: true });
    };

    const submitMember = (event: React.FormEvent) => {
        event.preventDefault();
        addMember.post(ws(workspace.slug, '/settings/members'), {
            preserveScroll: true,
            onSuccess: () => addMember.reset(),
        });
    };

    const changeRole = (membership: Membership, nextRole: string) => {
        router.patch(
            ws(workspace.slug, `/settings/members/${membership.id}`),
            { role: nextRole },
            { preserveScroll: true },
        );
    };

    const removeMember = (membership: Membership) => {
        if (!window.confirm(`Remove ${membership.user?.name ?? 'this member'} from the workspace?`)) {
            return;
        }

        router.delete(ws(workspace.slug, `/settings/members/${membership.id}`), { preserveScroll: true });
    };

    return (
        <AppLayout workspace={workspace}>
            <PageHeader title="Workspace settings" description="Rename the workspace and manage who has access." />

            <div className="grid gap-6 lg:grid-cols-3">
                <div className="lg:col-span-1">
                    <Card title="Workspace">
                        <form onSubmit={submitName} className="space-y-4">
                            <Input
                                label="Name"
                                name="name"
                                value={rename.data.name}
                                onChange={(event) => rename.setData('name', event.target.value)}
                                error={rename.errors.name}
                            />
                            <div className="rounded-md bg-zinc-50 px-3 py-2 text-xs text-zinc-500">
                                Currency: <span className="font-medium text-zinc-700">{workspace.currency}</span>
                                <br />
                                URL: /w/{workspace.slug}
                            </div>
                            <Button type="submit" disabled={rename.processing}>
                                Save changes
                            </Button>
                        </form>
                    </Card>
                </div>

                <div className="space-y-6 lg:col-span-2">
                    <Card title="Members">
                        <div className="divide-y divide-zinc-100">
                            {members.map((membership) => (
                                <div
                                    key={membership.id}
                                    className="flex flex-col gap-3 py-3 first:pt-0 last:pb-0 sm:flex-row sm:items-center sm:justify-between"
                                >
                                    <div>
                                        <p className="flex items-center gap-2 text-sm font-medium text-zinc-900">
                                            {membership.user?.name}
                                            <Badge tone={roleTone(membership.role)}>{membership.role}</Badge>
                                        </p>
                                        <p className="text-xs text-zinc-500">{membership.user?.email}</p>
                                    </div>
                                    <div className="flex items-center gap-2">
                                        <Select
                                            name={`role-${membership.id}`}
                                            value={membership.role}
                                            onChange={(event) => changeRole(membership, event.target.value)}
                                            disabled={role !== 'owner'}
                                            className="w-32"
                                        >
                                            <option value="owner">Owner</option>
                                            <option value="admin">Admin</option>
                                            <option value="member">Member</option>
                                        </Select>
                                        <Button
                                            variant="danger"
                                            onClick={() => removeMember(membership)}
                                            disabled={role !== 'owner'}
                                        >
                                            Remove
                                        </Button>
                                    </div>
                                </div>
                            ))}
                        </div>
                    </Card>

                    <Card title="Add an existing user">
                        <form onSubmit={submitMember} className="flex flex-col gap-3 sm:flex-row sm:items-end">
                            <div className="flex-1">
                                <Input
                                    label="Email"
                                    name="email"
                                    type="email"
                                    value={addMember.data.email}
                                    onChange={(event) => addMember.setData('email', event.target.value)}
                                    error={addMember.errors.email}
                                    placeholder="teammate@example.com"
                                />
                            </div>
                            <div className="w-full sm:w-36">
                                <Select
                                    label="Role"
                                    name="role"
                                    value={addMember.data.role}
                                    onChange={(event) => addMember.setData('role', event.target.value as Role)}
                                    error={addMember.errors.role}
                                >
                                    <option value="admin">Admin</option>
                                    <option value="member">Member</option>
                                </Select>
                            </div>
                            <Button type="submit" disabled={addMember.processing}>
                                Add member
                            </Button>
                        </form>
                        <p className="mt-3 text-xs text-zinc-500">
                            The person needs an Orderly account already. Invitations by email are not enabled yet.
                        </p>
                    </Card>
                </div>
            </div>
        </AppLayout>
    );
}
