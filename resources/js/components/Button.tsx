import type { ButtonHTMLAttributes } from 'react';

export type ButtonVariant = 'primary' | 'secondary' | 'danger' | 'ghost' | 'accent';

const base =
    'inline-flex items-center justify-center gap-2 rounded-md text-sm font-medium transition disabled:cursor-not-allowed disabled:opacity-50 focus:outline-none focus-visible:ring-2 focus-visible:ring-zinc-900/20';

const variants: Record<ButtonVariant, string> = {
    primary: 'bg-zinc-900 text-white hover:bg-zinc-800 px-3 py-1.5',
    secondary: 'border border-zinc-300 bg-white text-zinc-700 hover:bg-zinc-50 px-3 py-1.5',
    danger: 'border border-red-200 bg-red-50 text-red-700 hover:bg-red-100 px-3 py-1.5',
    ghost: 'text-zinc-600 hover:bg-zinc-100 px-2.5 py-1.5',
    accent: 'bg-orange-600 text-white hover:bg-orange-500 px-3 py-1.5',
};

export function buttonClass(variant: ButtonVariant = 'primary', className = ''): string {
    return `${base} ${variants[variant]} ${className}`.trim();
}

interface Props extends ButtonHTMLAttributes<HTMLButtonElement> {
    variant?: ButtonVariant;
}

export default function Button({ variant = 'primary', className = '', type = 'button', ...props }: Props) {
    return <button type={type} className={buttonClass(variant, className)} {...props} />;
}
