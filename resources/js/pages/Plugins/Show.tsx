import { Head, Link } from '@inertiajs/react';
import { useState } from 'react';
import AiBadge from '../../components/AiBadge';
import Layout from '../../components/Layout';
import type { PluginCard } from '../../types';

type Props = {
    plugin: PluginCard;
    repository: string;
    goModule: string;
    rustCrate: string;
    readme: string;
};

function Install({ goModule, rustCrate, aiReady }: { goModule: string; rustCrate: string; aiReady: boolean }) {
    const langs = [
        ...(goModule ? [['go', 'Go', `go get ${goModule}`] as const] : []),
        ...(rustCrate ? [['rust', 'Rust', `cargo add ${rustCrate}`] as const] : []),
    ];
    const [lang, setLang] = useState(langs[0]?.[0] ?? 'go');
    const current = langs.find(([key]) => key === lang);
    if (!current) return null;

    return (
        <div className="overflow-hidden rounded-[10px] border border-line-dark bg-[#0b1712]">
            <div role="tablist" aria-label="Language" className="flex border-b border-line-dark bg-[#0f1f18]">
                {langs.map(([key, label]) => (
                    <button
                        key={key}
                        type="button"
                        role="tab"
                        aria-selected={lang === key}
                        onClick={() => setLang(key)}
                        className={`-mb-px cursor-pointer border-r border-r-line-dark px-3.5 py-[9px] font-mono text-xs ${
                            lang === key
                                ? 'border-b border-b-[#0b1712] bg-[#0b1712] text-[#d7efe3] shadow-[inset_0_2px_0_#1dbf78]'
                                : 'border-b border-b-line-dark text-[#6f8a7c]'
                        }`}
                    >
                        {label}
                    </button>
                ))}
            </div>
            <pre className="m-0 px-[18px] py-4 font-mono text-sm leading-[1.9] text-[#d7efe3]">
                <span className="text-[#8fe3b8]">$</span> {current[2]}
                {aiReady && (
                    <>
                        {'\n'}
                        <span className="text-[#8fe3b8]">$</span> npx larakit ai install
                    </>
                )}
            </pre>
        </div>
    );
}

export default function Show({ plugin, repository, goModule, rustCrate, readme }: Props) {
    const details: [string, string][] = [
        ['Author', plugin.author],
        ['Version', plugin.version || '—'],
        ['Languages', plugin.languages.join(', ') || '—'],
        ['AI', plugin.aiReady ? 'Ships a skill for AI assistants' : 'No skill'],
    ];

    return (
        <Layout>
            <Head title={`${plugin.name} plugin`} />
            <section className="grid-paper border-b border-[#dfe6e2]">
                <div className="mx-auto flex max-w-[1280px] flex-col gap-4 px-8 pt-14 pb-10">
                    <Link href="/plugins" className="text-sm font-medium text-deep">
                        ← All plugins
                    </Link>
                    <div className="flex flex-wrap items-center gap-4">
                        <h1 className="m-0 text-[52px] leading-none font-semibold tracking-[-0.03em]">{plugin.name}</h1>
                        {plugin.aiReady && <AiBadge />}
                    </div>
                    <p className="m-0 max-w-[680px] text-lg leading-relaxed text-[#44544c]">{plugin.summary}</p>
                </div>
            </section>

            <div className="mx-auto flex max-w-[1280px] flex-wrap gap-12 px-8 py-12">
                <main className="flex min-w-0 flex-[2_1_560px] flex-col gap-10">
                    <Install goModule={goModule} rustCrate={rustCrate} aiReady={plugin.aiReady} />
                    {plugin.brings && (
                        <div className="flex flex-col gap-3">
                            <h2 className="m-0 text-2xl font-semibold">What it brings</h2>
                            <p className="m-0 text-[16px] leading-relaxed text-[#44544c]">{plugin.brings}</p>
                        </div>
                    )}
                    {readme && <article className="readme" dangerouslySetInnerHTML={{ __html: readme }} />}
                </main>
                <aside className="flex-[1_1_260px] self-start rounded-xl border-[1.5px] border-ink bg-white p-6">
                    <h2 className="m-0 mb-4 text-lg font-semibold">Details</h2>
                    <dl className="m-0 flex flex-col">
                        {details.map(([term, value]) => (
                            <div
                                key={term}
                                className="flex justify-between gap-4 border-b border-[#dfe6e2] py-2.5 text-sm"
                            >
                                <dt className="text-[#5b6b63]">{term}</dt>
                                <dd className="m-0 text-right">{value}</dd>
                            </div>
                        ))}
                    </dl>
                    <a
                        href={repository}
                        className="mt-5 flex h-11 items-center justify-center rounded-lg bg-ink font-semibold text-white"
                    >
                        Repository ↗
                    </a>
                </aside>
            </div>
        </Layout>
    );
}
