import { Head, Link } from '@inertiajs/react';
import { useState } from 'react';
import AiBadge from '../../components/AiBadge';
import Layout from '../../components/Layout';
import type { PluginCard } from '../../types';

export default function Index({ plugins }: { plugins: PluginCard[] }) {
    const [search, setSearch] = useState('');
    const [aiOnly, setAiOnly] = useState(false);

    const words = search.trim().toLowerCase();
    const shown = plugins.filter(
        (p) =>
            (!aiOnly || p.aiReady) &&
            (!words || `${p.name} ${p.summary} ${p.author} ${p.brings}`.toLowerCase().includes(words)),
    );

    return (
        <Layout>
            <Head title="Plugins" />
            <section className="grid-paper border-b border-[#dfe6e2]">
                <div className="mx-auto flex max-w-[1280px] flex-wrap items-end justify-between gap-8 px-8 pt-20 pb-10">
                    <div className="flex max-w-[640px] flex-col gap-4">
                        <h1 className="m-0 text-[56px] leading-none font-semibold tracking-[-0.03em]">Plugins</h1>
                        <p className="m-0 text-[17px] leading-relaxed text-[#44544c]">
                            Plugins add columns, fields, widgets, pages and looks. One plugin can serve Go and Rust,
                            because the browser side speaks the same protocol.
                        </p>
                    </div>
                    <div className="flex flex-wrap items-center gap-3">
                        <label className="flex h-11 w-[300px] items-center gap-2.5 rounded-lg border-[1.5px] border-ink bg-white px-3.5">
                            <svg
                                aria-hidden="true"
                                width="17"
                                height="17"
                                viewBox="0 0 24 24"
                                fill="none"
                                stroke="#0c1a14"
                                strokeWidth="2"
                            >
                                <circle cx="11" cy="11" r="7" />
                                <path d="m20 20-3.5-3.5" />
                            </svg>
                            <span className="sr-only">Search plugins</span>
                            <input
                                value={search}
                                onChange={(e) => setSearch(e.target.value)}
                                placeholder="Search plugins"
                                className="min-w-0 flex-1 bg-transparent text-[15px] outline-none"
                            />
                        </label>
                        <button
                            type="button"
                            aria-pressed={aiOnly}
                            onClick={() => setAiOnly(!aiOnly)}
                            className={`h-11 cursor-pointer rounded-lg border-[1.5px] border-ink px-4 font-mono text-xs font-semibold ${
                                aiOnly ? 'bg-ink text-mint' : 'bg-white text-ink'
                            }`}
                        >
                            AI-READY ONLY
                        </button>
                        <Link
                            href="/account"
                            className="flex h-11 items-center rounded-lg bg-ink px-4 text-[15px] font-semibold text-white"
                        >
                            Send a plugin
                        </Link>
                    </div>
                </div>
            </section>

            <main className="mx-auto max-w-[1280px] px-8 py-12">
                <div className="grid grid-cols-[minmax(0,2fr)_minmax(0,2fr)_120px_110px_90px] gap-4 border-b-2 border-ink px-4 pb-3 font-mono text-xs font-semibold text-[#5b6b63]">
                    <span>NAME</span>
                    <span>BRINGS</span>
                    <span>LANGUAGES</span>
                    <span>AI</span>
                    <span className="text-right">VERSION</span>
                </div>
                {shown.map((p) => (
                    <Link
                        key={p.slug}
                        href={`/plugins/${p.slug}`}
                        className="grid grid-cols-[minmax(0,2fr)_minmax(0,2fr)_120px_110px_90px] items-center gap-4 border-b border-[#dfe6e2] px-4 py-4 transition-colors hover:bg-[#eaf8f1]"
                    >
                        <span className="flex min-w-0 flex-col gap-0.5">
                            <b className="text-base font-semibold">{p.name}</b>
                            <span className="truncate text-sm text-[#5b6b63]">
                                {p.summary} · by {p.author}
                            </span>
                        </span>
                        <span className="text-sm text-[#44544c]">{p.brings || '—'}</span>
                        <span className="font-mono text-xs text-[#44544c]">
                            {p.languages.join(' · ').toUpperCase()}
                        </span>
                        <span>{p.aiReady ? <AiBadge /> : <span className="text-[#9fb5aa]">—</span>}</span>
                        <span className="text-right font-mono text-sm">{p.version || '—'}</span>
                    </Link>
                ))}
                {shown.length === 0 && (
                    <p className="m-0 px-4 py-16 text-center text-[15px] text-[#5b6b63]">
                        {plugins.length === 0 ? 'No plugins are listed yet.' : 'No plugin matches the search.'}
                    </p>
                )}
                <p className="mt-8 text-sm text-[#5b6b63]">
                    AI-ready plugins ship a skill: <code className="font-mono text-ink">npx larakit ai install</code>{' '}
                    teaches your AI assistant how to use them.
                </p>
            </main>
        </Layout>
    );
}
