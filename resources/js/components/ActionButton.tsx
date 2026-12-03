import { router } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';

import Button, { type ButtonVariant } from './Button';

type Method = 'post' | 'patch' | 'delete';

export default function ActionButton({
    url,
    method = 'post',
    confirmMessage,
    variant = 'secondary',
    disabled,
    children,
}: {
    url: string;
    method?: Method;
    confirmMessage?: string;
    variant?: ButtonVariant;
    disabled?: boolean;
    children: ReactNode;
}) {
    const [busy, setBusy] = useState(false);

    const run = () => {
        if (confirmMessage && !window.confirm(confirmMessage)) {
            return;
        }

        setBusy(true);
        const options = { preserveScroll: true, onFinish: () => setBusy(false) };

        if (method === 'delete') {
            router.delete(url, options);
        } else if (method === 'patch') {
            router.patch(url, {}, options);
        } else {
            router.post(url, {}, options);
        }
    };

    return (
        <Button variant={variant} onClick={run} disabled={disabled || busy}>
            {children}
        </Button>
    );
}
