import { Head, Link, router, useForm, usePage } from '@inertiajs/react';
import type { FormEvent, ReactNode } from 'react';
import Layout from '../components/Layout';
import type { SharedProps } from '../types';

type Sent = {
    slug: string;
    name: string;
    summary: string;
    version: string;
    status: 'pending' | 'approved' | 'rejected';
    repository: string;
    createdAt: string;
};

type Props = { plugins: Sent[]; submissionsOpen: boolean };

const field =
    'h-11 w-full rounded-lg border border-line-2 bg-surface px-3 text-[15px] outline-none focus:border-green focus:ring-3 focus:ring-green/20';

const statuses = {
    pending: ['Waiting for review', 'bg-[#fff4d6] text-[#7a5600] dark:bg-[#3a2e10] dark:text-[#f0c27a]'],
    approved: ['Listed', 'bg-tint text-link'],
    rejected: ['Not listed', 'bg-[#fde4df] text-[#9b2c17] dark:bg-[#3d1a14] dark:text-[#ff9b8a]'],
} as const;

function Field({
    label,
    hint,
    error,
    children,
}: {
    label: string;
    hint?: string;
    error?: string;
    children: ReactNode;
}) {
    return (
        <label className="flex flex-col gap-1.5 text-sm font-medium">
            {label}
            {children}
            {hint && !error && <span className="text-[13px] font-normal text-muted">{hint}</span>}
            {error && <span className="text-[13px] font-normal text-[#b4361f] dark:text-[#ff9b8a]">{error}</span>}
        </label>
    );
}

function Submit() {
    const form = useForm({ repository: '', folder: '', summary: '', go_module: '', rust_crate: '' });
    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/account/plugins', { preserveScroll: true, onSuccess: () => form.reset() });
    };
    const input = (key: keyof typeof form.data, placeholder = '') => (
        <input
            value={form.data[key]}
            onChange={(e) => form.setData(key, e.target.value)}
            placeholder={placeholder}
            className={field}
        />
    );

    return (
        <form onSubmit={submit} className="flex flex-col gap-5 rounded-xl border-[1.5px] border-edge bg-surface p-7">
            <div className="flex flex-col gap-1.5">
                <h2 className="m-0 text-2xl font-semibold tracking-[-0.01em]">Send a plugin</h2>
                <p className="m-0 text-[15px] leading-relaxed text-fg-3">
                    The name, version and what the plugin brings come from{' '}
                    <code className="font-mono">larakit.json</code> in the repository; the plugin page shows its{' '}
                    <code className="font-mono">README.md</code>. The team looks at every plugin before it is listed.
                </p>
            </div>
            <div className="grid gap-5 sm:grid-cols-[2fr_1fr]">
                <Field label="GitHub repository" error={form.errors.repository}>
                    {input('repository', 'https://github.com/you/larakit-stars')}
                </Field>
                <Field label="Folder" hint="Only when the plugin is not at the top." error={form.errors.folder}>
                    {input('folder', 'plugins/stars')}
                </Field>
            </div>
            <Field label="Summary" hint="One sentence for the plugin list." error={form.errors.summary}>
                {input('summary', 'A star rating column, field and widget.')}
            </Field>
            <div className="grid gap-5 sm:grid-cols-2">
                <Field label="Go module" error={form.errors.go_module}>
                    {input('go_module', 'github.com/you/larakit-stars/go')}
                </Field>
                <Field label="Rust crate" error={form.errors.rust_crate}>
                    {input('rust_crate', 'larakit-stars')}
                </Field>
            </div>
            <button
                type="submit"
                disabled={form.processing}
                className="h-11 cursor-pointer self-start rounded-lg bg-fg px-6 font-semibold text-surface disabled:opacity-60"
            >
                {form.processing ? 'Reading the repository…' : 'Send for review'}
            </button>
        </form>
    );
}

function SignIn() {
    return (
        <div className="flex max-w-[520px] flex-col gap-5 rounded-xl border-[1.5px] border-edge bg-surface p-7">
            <h2 className="m-0 text-2xl font-semibold tracking-[-0.01em]">Sign in to send a plugin</h2>
            <p className="m-0 text-[15px] leading-relaxed text-fg-3">
                Plugins are sent with a GitHub account, so everyone can see who wrote what. Larakit only reads your
                public profile.
            </p>
            <a
                href="/auth/github/redirect"
                className="flex h-11 items-center justify-center gap-2.5 self-start rounded-lg bg-fg px-5 font-semibold text-surface"
            >
                <svg aria-hidden="true" width="18" height="18" viewBox="0 0 16 16" fill="currentColor">
                    <path d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82.64-.18 1.32-.27 2-.27.68 0 1.36.09 2 .27 1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.013 8.013 0 0016 8c0-4.42-3.58-8-8-8z" />
                </svg>
                Sign in with GitHub
            </a>
        </div>
    );
}

export default function Account({ plugins, submissionsOpen }: Props) {
    const { user } = usePage<SharedProps>().props;

    return (
        <Layout>
            <Head title={user ? 'Your plugins' : 'Send a plugin'} />
            <section className="grid-paper border-b border-line">
                <div className="mx-auto flex max-w-[1280px] flex-wrap items-end justify-between gap-6 px-8 pt-20 pb-10">
                    <div className="flex max-w-[640px] flex-col gap-4">
                        <h1 className="m-0 text-[56px] leading-none font-semibold tracking-[-0.03em]">
                            {user ? 'Your plugins' : 'Send a plugin'}
                        </h1>
                        <p className="m-0 text-[17px] leading-relaxed text-fg-3">
                            {user
                                ? `Signed in as ${user.login || user.name}.`
                                : 'Wrote a column, a field, a widget or a page others could use? List it here.'}{' '}
                            New to plugins? Read the{' '}
                            <a href="/docs/latest/go/plugins" className="text-link underline">
                                plugin guide
                            </a>
                            .
                        </p>
                    </div>
                    {user && (
                        <div className="flex gap-3">
                            {user.isAdmin && (
                                <a
                                    href="/admin"
                                    className="flex h-10 items-center rounded-lg border-[1.5px] border-edge px-4 text-sm font-semibold"
                                >
                                    Open the panel
                                </a>
                            )}
                            <button
                                type="button"
                                onClick={() => router.post('/logout')}
                                className="h-10 cursor-pointer rounded-lg border-[1.5px] border-edge bg-surface px-4 text-sm font-semibold"
                            >
                                Sign out
                            </button>
                        </div>
                    )}
                </div>
            </section>

            <main className="mx-auto flex max-w-[1280px] flex-col gap-12 px-8 py-12">
                {!user && <SignIn />}
                {user && plugins.length > 0 && (
                    <div>
                        <div className="grid grid-cols-[minmax(0,2fr)_90px_170px] gap-4 border-b-2 border-edge px-4 pb-3 font-mono text-xs font-semibold text-muted">
                            <span>PLUGIN</span>
                            <span>VERSION</span>
                            <span>STATUS</span>
                        </div>
                        {plugins.map((p) => {
                            const [label, tone] = statuses[p.status];
                            const name = <b className="text-base font-semibold">{p.name}</b>;
                            return (
                                <div
                                    key={p.slug}
                                    className="grid grid-cols-[minmax(0,2fr)_90px_170px] items-center gap-4 border-b border-line px-4 py-4"
                                >
                                    <span className="flex min-w-0 flex-col gap-0.5">
                                        {p.status === 'approved' ? (
                                            <Link href={`/plugins/${p.slug}`} className="hover:underline">
                                                {name}
                                            </Link>
                                        ) : (
                                            name
                                        )}
                                        <span className="truncate text-sm text-muted">{p.summary}</span>
                                    </span>
                                    <span className="font-mono text-sm">{p.version || '—'}</span>
                                    <span>
                                        <span className={`rounded-full px-2.5 py-1 text-xs font-semibold ${tone}`}>
                                            {label}
                                        </span>
                                    </span>
                                </div>
                            );
                        })}
                        <p className="mt-4 text-sm text-muted">
                            To update a plugin, send the same repository again. It is read again and waits for review.
                        </p>
                    </div>
                )}
                {user && submissionsOpen && <Submit />}
                {user && !submissionsOpen && (
                    <p className="m-0 text-[15px] text-fg-3">The directory takes no new plugins right now.</p>
                )}
            </main>
        </Layout>
    );
}
