import { Link } from '@inertiajs/react';

import Badge from '../../components/Badge';
import { buttonClass } from '../../components/Button';
import PageHeader from '../../components/PageHeader';
import { roleTone, ws } from '../../lib/routes';
import SimpleLayout from '../../layouts/SimpleLayout';
import type { Membership } from '../../types';

export default function Index({ memberships }: { memberships: Membership[] }) {
    return (
        <SimpleLayout>
            <PageHeader
                title="Your workspaces"
                description="Every workspace keeps its own customers, products, orders, and reports."
                actions={
                    <Link href="/workspaces/create" className={buttonClass('primary')}>
                        New workspace
                    </Link>
                }
            />

            {memberships.length === 0 ? (
                <div className="rounded-xl border border-dashed border-zinc-300 bg-white px-6 py-12 text-center">
                    <p className="text-sm font-medium text-zinc-900">No workspaces yet</p>
                    <p className="mt-1 text-sm text-zinc-500">Create one to start managing orders.</p>
                </div>
            ) : (
                <div className="grid gap-4 sm:grid-cols-2">
                    {memberships.map((membership) => {
                        const workspace = membership.workspace;

                        if (!workspace) {
                            return null;
                        }

                        return (
                            <div
                                key={membership.id}
                                className="rounded-xl border border-zinc-200 bg-white p-5 shadow-sm"
                            >
                                <div className="flex items-start justify-between gap-3">
                                    <div>
                                        <h2 className="text-base font-semibold text-zinc-900">{workspace.name}</h2>
                                        <p className="mt-1 text-xs text-zinc-500">/w/{workspace.slug}</p>
                                    </div>
                                    <Badge tone={roleTone(membership.role)}>{membership.role}</Badge>
                                </div>
                                <div className="mt-5 flex items-center gap-3">
                                    <Link href={ws(workspace.slug, '/')} className={buttonClass('primary', 'flex-1')}>
                                        Open workspace
                                    </Link>
                                    {membership.role === 'owner' && (
                                        <Link
                                            href={ws(workspace.slug, '/settings')}
                                            className={buttonClass('secondary')}
                                        >
                                            Settings
                                        </Link>
                                    )}
                                </div>
                            </div>
                        );
                    })}
                </div>
            )}
        </SimpleLayout>
    );
}
