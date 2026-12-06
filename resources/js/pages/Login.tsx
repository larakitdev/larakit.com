import { Head, Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

const field =
    'h-11 w-full rounded-lg border border-line-2 bg-surface px-3 text-[15px] outline-none focus:border-green focus:ring-3 focus:ring-green/20';

export default function Login() {
    const form = useForm({ email: '', password: '', remember: false });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/login', { onFinish: () => form.reset('password') });
    };

    return (
        <div className="grid-paper flex min-h-screen items-center justify-center px-6 font-sans text-fg">
            <Head title="Sign in" />
            <div className="w-full max-w-[380px]">
                <Link href="/" className="mb-8 flex justify-center">
                    <img src="/images/logo.svg" alt="Larakit" className="h-9 w-auto" />
                </Link>
                <form
                    onSubmit={submit}
                    className="flex flex-col gap-4 rounded-xl border-[1.5px] border-edge bg-surface p-7"
                >
                    <h1 className="m-0 text-2xl font-semibold tracking-[-0.01em]">Sign in</h1>
                    <label className="flex flex-col gap-1.5 text-sm font-medium">
                        Email
                        <input
                            type="email"
                            autoComplete="username"
                            required
                            value={form.data.email}
                            onChange={(e) => form.setData('email', e.target.value)}
                            className={field}
                        />
                        {form.errors.email && (
                            <span className="text-[13px] text-[#b4361f] dark:text-[#ff9b8a]">{form.errors.email}</span>
                        )}
                    </label>
                    <label className="flex flex-col gap-1.5 text-sm font-medium">
                        Password
                        <input
                            type="password"
                            autoComplete="current-password"
                            required
                            value={form.data.password}
                            onChange={(e) => form.setData('password', e.target.value)}
                            className={field}
                        />
                        {form.errors.password && (
                            <span className="text-[13px] text-[#b4361f] dark:text-[#ff9b8a]">
                                {form.errors.password}
                            </span>
                        )}
                    </label>
                    <label className="flex items-center gap-2 text-sm text-fg-3">
                        <input
                            type="checkbox"
                            checked={form.data.remember}
                            onChange={(e) => form.setData('remember', e.target.checked)}
                            className="size-4 accent-deep"
                        />
                        Keep me signed in
                    </label>
                    <button
                        type="submit"
                        disabled={form.processing}
                        className="mt-1 h-11 cursor-pointer rounded-lg bg-fg font-semibold text-surface disabled:opacity-60"
                    >
                        Sign in
                    </button>
                </form>
            </div>
        </div>
    );
}
