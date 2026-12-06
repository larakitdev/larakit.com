import { Head } from '@inertiajs/react';
import { useState } from 'react';
import heroMark from '../../images/hero.svg?raw';
import { CodeBody, Editor, Terminal } from '../components/Code';
import { CopyButton } from '../components/CopyButton';
import { copyText } from '../components/copy';
import PartsDiagram from '../components/home/PartsDiagram';
import AiBadge from '../components/AiBadge';
import Layout from '../components/Layout';
import type { PluginCard } from '../types';

const pages: Record<string, string> = {
    tables: 'resources/tables',
    forms: 'resources/forms',
    actions: 'resources/actions',
    dashboards: 'dashboards',
    permissions: 'permissions',
    themes: 'panel/themes-and-layout',
    plugins: 'plugins',
};

const parts = [
    ['tables', 'Tables', 'Search, sorting, filters, bulk actions; cards on a phone.'],
    ['forms', 'Forms', 'Every common field, uploads, sections, tabs, conditional fields.'],
    ['actions', 'Actions', 'Buttons for one record, for many, or above the table.'],
    ['dashboards', 'Dashboards', 'Stats, charts, lists and a date filter.'],
    ['permissions', 'Permissions', 'Rules in code, roles in the database, checked on the server.'],
    ['themes', 'Themes', 'Eight themes, dark mode, a menu on top or at the side.'],
    ['plugins', 'Plugins', 'Columns, fields, widgets and pages from one package.'],
] as const;

const describeGo = `larakit.For[models.Post](
	"posts", "Posts",
).Columns(
	larakit.Text("title", "Title").
		Searchable(),
	larakit.Badge("status", "Status"),
)`;

const describeRust = `Resource::new("posts", "Posts",
    || Post::query())
    .columns([
        text("title", "Title",
            |p: &Post| p.title.clone())
            .searchable(Post::title),
    ])`;

const protocolGo = `larakit.Text("title", "Title").
	Sortable().
	Searchable()`;

const protocolJson = `{
  "data": [
    { "id": "12", "cells": { … } }
  ],
  "total": 240,
  "lastPage": 16
}`;

const protocolRust = `text("title", "Title",
    |p: &Post| p.title.clone())
    .sortable(Post::title)
    .searchable(Post::title)`;

const h2 = 'm-0 text-[44px] leading-[1.05] font-semibold tracking-[-0.02em]';

function InstallBox() {
    const [copied, setCopied] = useState(false);
    const copy = () => {
        void copyText('npx larakit install').then(() => {
            setCopied(true);
            setTimeout(() => setCopied(false), 1500);
        });
    };
    return (
        <div className="flex h-14 items-center gap-3.5 rounded-[10px] border border-[#2a4a3a] bg-ink-2 pr-2 pl-5 font-mono text-base">
            <span className="text-mint">$</span>
            <span className="flex-1">npx larakit install</span>
            <button
                type="button"
                onClick={copy}
                aria-label="Copy the install command"
                className="h-10 cursor-pointer rounded-md bg-green px-3.5 text-[13px] font-semibold text-ink focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-mint"
            >
                <span aria-live="polite">{copied ? 'Copied' : 'Copy'}</span>
            </button>
        </div>
    );
}

function Step({ n, title, text, children }: { n: number; title: string; text: string; children: React.ReactNode }) {
    return (
        <div className="flex min-w-0 flex-col gap-3.5 rounded-xl border-[1.5px] border-ink bg-white p-6">
            <div className="flex h-9 items-center gap-3">
                <span className="grid size-8 flex-none place-items-center rounded-full bg-ink font-mono text-sm font-semibold text-mint">
                    {n}
                </span>
                <h3 className="m-0 text-[21px] font-semibold">{title}</h3>
            </div>
            <p className="m-0 min-h-[72px] text-[15px] leading-relaxed text-[#4c5c54]">{text}</p>
            <div className="mt-auto h-60">{children}</div>
        </div>
    );
}

function DescribeEditor() {
    const [lang, setLang] = useState<'go' | 'rust'>('go');
    const tab = (value: 'go' | 'rust', file: string) => (
        <button
            type="button"
            role="tab"
            aria-selected={lang === value}
            onClick={() => setLang(value)}
            className={`-mb-px cursor-pointer border-r border-r-line-dark px-3.5 py-[9px] font-mono text-xs ${
                lang === value
                    ? 'border-b border-b-[#0b1712] bg-[#0b1712] text-[#d7efe3] shadow-[inset_0_2px_0_#1dbf78]'
                    : 'border-b border-b-line-dark text-[#6f8a7c]'
            }`}
        >
            {file}
        </button>
    );
    return (
        <div className="flex h-full flex-col overflow-hidden rounded-[10px] border border-line-dark bg-[#0b1712]">
            <div role="tablist" aria-label="Language" className="flex border-b border-line-dark bg-[#0f1f18]">
                {tab('go', 'admin/admin.go')}
                {tab('rust', 'src/admin.rs')}
                <span className="ml-auto flex items-center pr-2">
                    <CopyButton text={lang === 'go' ? describeGo : describeRust} />
                </span>
            </div>
            <CodeBody code={lang === 'go' ? describeGo : describeRust} lang={lang} size={12} />
        </div>
    );
}

type HomeProps = { plugins: PluginCard[]; heroTitle: string; heroText: string };

export default function Home({ plugins, heroTitle, heroText }: HomeProps) {
    const [active, setActive] = useState('');

    return (
        <Layout>
            <Head title="Larakit: admin panels for Laravel Go and Laravel Rust" />

            <section className="overflow-hidden bg-ink text-[#e7f3ed]">
                <div className="mx-auto flex max-w-[1280px] flex-wrap items-center gap-8 px-8 pt-16 pb-6">
                    <div className="flex min-w-0 flex-[1_1_440px] flex-col gap-7 pb-12">
                        <h1 className="m-0 text-[68px] leading-none font-semibold tracking-[-0.03em]">{heroTitle}</h1>
                        <p className="m-0 max-w-[500px] text-[19px] leading-relaxed text-[#b6cbc0]">{heroText}</p>
                        <div className="flex max-w-[460px] flex-col gap-3">
                            <InstallBox />
                            <div className="flex gap-6 text-[15px] font-medium">
                                <a href="/docs" className="text-mint">
                                    Read the docs →
                                </a>
                                <a href="https://demo.larakit.com">Open the live demo ↗</a>
                            </div>
                        </div>
                    </div>
                    <div
                        className="mx-auto max-w-[420px] min-w-0 flex-[1_1_380px] pb-10"
                        dangerouslySetInnerHTML={{ __html: heroMark }}
                    />
                </div>
            </section>

            <section className="grid-paper border-b border-[#dfe6e2]">
                <div className="mx-auto flex max-w-[1280px] flex-wrap items-center gap-12 px-8 py-24">
                    <div className="min-w-0 flex-[1_1_480px]">
                        <PartsDiagram active={active} onSelect={setActive} />
                    </div>
                    <div className="flex min-w-0 flex-[1_1_460px] flex-col gap-6">
                        <h2 className={h2}>
                            Seven parts.
                            <br />
                            One panel.
                        </h2>
                        <p className="m-0 max-w-[520px] text-[17px] leading-[1.65] text-[#44544c]">
                            Each block of the mark is a part of the kit. Use the ones you need; every part works the
                            same in Go and in Rust.
                        </p>
                        <div className="border-t-2 border-ink bg-white" onMouseLeave={() => setActive('')}>
                            {parts.map(([key, name, text]) => (
                                <a
                                    key={key}
                                    href={`/docs/latest/go/${pages[key]}`}
                                    onMouseEnter={() => setActive(key)}
                                    className={`grid grid-cols-[160px_minmax(0,1fr)_20px] items-baseline gap-4 border-b border-[#dfe6e2] px-4 py-3.5 transition-colors ${
                                        active === key ? 'bg-[#eaf8f1]' : 'bg-white'
                                    }`}
                                >
                                    <span className="text-base font-semibold">{name}</span>
                                    <span className="text-[15px] text-[#5b6b63]">{text}</span>
                                    <span aria-hidden="true" className="text-deep">
                                        →
                                    </span>
                                </a>
                            ))}
                        </div>
                    </div>
                </div>
            </section>

            <section className="mx-auto max-w-[1280px] px-8 py-24">
                <h2 className={`${h2} mb-10`}>Assembly instructions</h2>
                <div className="grid grid-cols-[repeat(auto-fit,minmax(340px,1fr))] gap-5">
                    <Step
                        n={1}
                        title="Install"
                        text="In a Laravel Go or Laravel Rust project. It finds the language, shows every file it will change and asks first."
                    >
                        <Terminal command="npx larakit install" className="h-full" />
                    </Step>
                    <Step
                        n={2}
                        title="Describe a screen"
                        text="One resource is one screen: a table of posts with a searchable title and a status badge."
                    >
                        <DescribeEditor />
                    </Step>
                    <Step
                        n={3}
                        title="Open /admin"
                        text="A table with search, a form and its rules, on a phone as well."
                    >
                        <div className="h-full overflow-hidden rounded-[10px] border border-[#d5ded9] bg-paper">
                            <img
                                src="/images/table.png"
                                alt="The posts table in a Larakit panel"
                                className="block size-full object-cover object-top-left"
                            />
                        </div>
                    </Step>
                </div>
            </section>

            <section className="bg-ink text-[#e7f3ed]">
                <div className="mx-auto flex max-w-[1280px] flex-col gap-10 px-8 py-24">
                    <div className="flex flex-wrap items-end justify-between gap-6">
                        <h2 className={`${h2} max-w-[620px]`}>
                            Two languages speak
                            <br />
                            one protocol.
                        </h2>
                        <p className="m-0 max-w-[420px] text-base leading-relaxed text-[#b6cbc0]">
                            Go and Rust answer the UI with the same JSON and pass the same conformance tests. So they
                            share one UI, its themes and every plugin.
                        </p>
                    </div>
                    <div className="grid grid-cols-[minmax(0,1fr)_40px_minmax(0,1.15fr)_40px_minmax(0,1fr)] items-center">
                        <Editor file="admin/admin.go" lang="go" code={protocolGo} className="h-[230px]" />
                        <span aria-hidden="true" className="text-center text-xl text-mint">
                            →
                        </span>
                        <Editor
                            file="GET /admin/api/posts"
                            lang="json"
                            label="Response"
                            code={protocolJson}
                            className="h-[230px]"
                        />
                        <span aria-hidden="true" className="text-center text-xl text-mint">
                            ←
                        </span>
                        <Editor file="src/admin.rs" lang="rust" code={protocolRust} className="h-[230px]" />
                    </div>
                </div>
            </section>

            <section className="mx-auto flex max-w-[1280px] flex-wrap gap-10 px-8 py-24">
                <div className="flex flex-[1_1_320px] flex-col gap-4">
                    <h2 className={h2}>
                        Plugins fit
                        <br />
                        both languages.
                    </h2>
                    <p className="m-0 text-base leading-relaxed text-[#44544c]">
                        Columns, fields, widgets, pages and themes in one package. Plugins marked AI-ready ship a skill,
                        so your AI assistant learns how to use them.
                    </p>
                    <a
                        href="/plugins"
                        className="mt-2 flex h-12 items-center self-start rounded-lg bg-ink px-[22px] font-semibold text-white"
                    >
                        Browse plugins
                    </a>
                </div>
                <div className="grid min-w-0 flex-[2_1_560px] self-start grid-cols-[repeat(auto-fit,minmax(240px,1fr))] gap-4">
                    {plugins.length === 0 && (
                        <a
                            href="https://github.com/larakitdev/larakit/blob/main/docs/plugins.md"
                            className="flex flex-col gap-2.5 rounded-xl border-[1.5px] border-dashed border-[#9fb5aa] p-5"
                        >
                            <span className="text-lg font-semibold">Write the first one</span>
                            <span className="text-sm leading-normal text-[#4c5c54]">
                                The plugin guide shows how a column, field, widget or page becomes a package.
                            </span>
                        </a>
                    )}
                    {plugins.map((plugin) => (
                        <a
                            key={plugin.slug}
                            href={`/plugins/${plugin.slug}`}
                            className="flex flex-col gap-2.5 rounded-xl border-[1.5px] border-ink bg-white p-5"
                        >
                            <div className="flex items-center justify-between gap-2">
                                <span className="text-lg font-semibold">{plugin.name}</span>
                                {plugin.aiReady && <AiBadge />}
                            </div>
                            <span className="text-sm leading-normal text-[#4c5c54]">{plugin.summary}</span>
                            <span className="text-[13px] text-[#5b6b63]">{plugin.languages.join(' · ')}</span>
                        </a>
                    ))}
                </div>
            </section>
        </Layout>
    );
}
