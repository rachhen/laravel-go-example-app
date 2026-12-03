export function formatMoney(cents: number, currency = 'USD'): string {
    return new Intl.NumberFormat('en-US', {
        style: 'currency',
        currency,
        minimumFractionDigits: 2,
    }).format((cents ?? 0) / 100);
}

export function toCents(value: string | number): number {
    const parsed = typeof value === 'string' ? Number.parseFloat(value) : value;

    if (!Number.isFinite(parsed)) {
        return 0;
    }

    return Math.round(parsed * 100);
}

export function fromCents(cents: number): string {
    return (cents / 100).toFixed(2);
}
