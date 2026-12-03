import { Link, useForm } from '@inertiajs/react';

import Button from '../../components/Button';
import Input from '../../components/Input';
import AuthLayout from '../../layouts/AuthLayout';

export default function Register() {
    const { data, setData, post, processing, errors, reset } = useForm({
        name: '',
        email: '',
        password: '',
        password_confirmation: '',
    });

    const submit = (event: React.FormEvent) => {
        event.preventDefault();
        post('/register', { onFinish: () => reset('password', 'password_confirmation') });
    };

    return (
        <AuthLayout
            title="Create your account"
            subtitle="You'll get a personal workspace to start selling right away."
            footer={
                <>
                    Already have an account?{' '}
                    <Link href="/login" className="font-medium text-zinc-900 underline underline-offset-4">
                        Sign in
                    </Link>
                </>
            }
        >
            <form onSubmit={submit} className="space-y-4">
                <Input
                    label="Name"
                    name="name"
                    autoComplete="name"
                    autoFocus
                    value={data.name}
                    onChange={(event) => setData('name', event.target.value)}
                    error={errors.name}
                    required
                />
                <Input
                    label="Email"
                    name="email"
                    type="email"
                    autoComplete="email"
                    value={data.email}
                    onChange={(event) => setData('email', event.target.value)}
                    error={errors.email}
                    required
                />
                <Input
                    label="Password"
                    name="password"
                    type="password"
                    autoComplete="new-password"
                    value={data.password}
                    onChange={(event) => setData('password', event.target.value)}
                    error={errors.password}
                    hint="At least 8 characters."
                    required
                />
                <Input
                    label="Confirm password"
                    name="password_confirmation"
                    type="password"
                    autoComplete="new-password"
                    value={data.password_confirmation}
                    onChange={(event) => setData('password_confirmation', event.target.value)}
                    error={errors.password_confirmation}
                    required
                />
                <Button type="submit" className="w-full" disabled={processing}>
                    {processing ? 'Creating account…' : 'Create account'}
                </Button>
            </form>
        </AuthLayout>
    );
}
