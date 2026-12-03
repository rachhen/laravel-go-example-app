export function ws(slug: string, path = ''): string {
    if (!path || path === '/') {
        return `/w/${slug}/`;
    }

    return `/w/${slug}${path.startsWith('/') ? path : `/${path}`}`;
}

export function orderStatusTone(status: string): 'amber' | 'blue' | 'green' | 'gray' {
    switch (status) {
        case 'paid':
            return 'blue';
        case 'fulfilled':
            return 'green';
        case 'cancelled':
            return 'gray';
        default:
            return 'amber';
    }
}

export function roleTone(role: string): 'purple' | 'blue' | 'gray' {
    switch (role) {
        case 'owner':
            return 'purple';
        case 'admin':
            return 'blue';
        default:
            return 'gray';
    }
}
