import { usePage } from '@inertiajs/react';

import type { Role, SharedProps } from '../types';

export function useRole(slug: string): Role {
    const { workspaces } = usePage<SharedProps>().props;

    return workspaces.find((workspace) => workspace.slug === slug)?.role ?? 'member';
}
