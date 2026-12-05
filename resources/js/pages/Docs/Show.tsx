import { Head, Link, router } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import Layout from '../../components/Layout';

type Item = { title: string; page?: string; href?: string };
type Group = { name: string; items: Item[] | null };
type Heading = { id: string; title: string; level: number };

type Props = {
    editions: { name: string; ref: string }[];
    edition: string;
    lang: 'go' | 'rust';
    path: string;
    title: string;
    description: string;
    html: string;
    headings: Heading[] | null;
    nav: Group[] | null;
    source: string;
    file: string;
};

function address(edition: string, lang: string, page: string) {
    return `/docs/${edition}/${lang}${page ? `/${page}` : ''}`;
}

function LanguageSwitch({ lang, edition, path }: Pick<Props, 'lang' | 'edition' | 'path'>) {
    const option = (value: 'go' | 'rust', label: string) => (
        <Link
            href={`${address(edition, value, path)}${typeof window === 'undefined' ? '' : window.location.hash}`}
            preserveScroll
            aria-current={lang === value ? 'true' : undefined}
            className={`flex h-[30px] items-center justify-center rounded-md text-sm font-semibold ${
                lang === value ? 'bg-white text-ink shadow-[0_1px_2px_rgba(12,26,20,0.15)]' : 'text-[#5b6b63]'
            }`}
        >
            {label}
        </Link>
    );
    return (
        <div role="group" aria-label="Language" className="grid flex-1 grid-cols-2 rounded-lg bg-[#eef2f0] p-[3px]">
            {option('go', 'Go')}
            {option('rust', 'Rust')}
        </div>
    );
}

function OnThisPage({ headings }: { headings: Heading[] }) {
    const [current, setCurrent] = useState('');
    useEffect(() => {
        const seen = new IntersectionObserver(
            (entries) => {
                const top = entries
                    .filter((e) => e.isIntersecting)
                    .sort((a, b) => a.boundingClientRect.top - b.boundingClientRect.top)[0];
                if (top) setCurrent(top.target.id);
            },
            { rootMargin: '0px 0px -70% 0px' },
        );
        headings.forEach((h) => {
            const el = document.getElementById(h.id);
            if (el) seen.observe(el);
        });
        return () => seen.disconnect();
    }, [headings]);

    if (headings.length === 0) return null;
    return (
        <nav aria-label="On this page" className="sticky top-8 hidden w-[220px] flex-none self-start xl:block">
            <p className="m-0 mb-3 text-sm font-semibold">On this page</p>
            <ul className="m-0 flex list-none flex-col gap-2 border-l border-[#e3eae6] p-0 text-sm">
                {headings.map((h) => (
                    <li key={h.id} className={h.level === 3 ? 'pl-7' : 'pl-4'}>
                        <a
                            href={`#${h.id}`}
                            className={`-ml-px block border-l pl-0 ${current === h.id ? 'border-deep font-medium text-deep' : 'border-transparent text-[#5b6b63] hover:text-ink'}`}
                        >
                            <span className="-ml-px pl-3">{h.title}</span>
                        </a>
                    </li>
                ))}
            </ul>
        </nav>
    );
}

export default function Show(props: Props) {
    const { editions, edition, lang, path, title, description, html, source, file } = props;
    const nav = props.nav ?? [];
    const headings = props.headings ?? [];
    const language = lang === 'go' ? 'Go' : 'Rust';

    return (
        <Layout>
            <Head title={`${title} · ${language} · Larakit ${edition}`}>
                {description && <meta name="description" content={description} />}
            </Head>
            <div className="mx-auto flex max-w-[1440px] items-stretch">
                <aside className="hidden w-[290px] flex-none border-r border-[#e3eae6] px-6 pt-7 pb-12 lg:block">
                    <div className="sticky top-6 flex max-h-[calc(100vh-48px)] flex-col">
                        <div className="flex items-center gap-2">
                            <LanguageSwitch lang={lang} edition={edition} path={path} />
                            <label className="flex h-9 items-center rounded-lg border border-[#d5ded9] pr-1 pl-2.5">
                                <span className="sr-only">Version</span>
                                <select
                                    value={edition}
                                    onChange={(e) => router.visit(address(e.target.value, lang, path))}
                                    className="cursor-pointer border-0 bg-transparent font-mono text-[13px] text-ink outline-none"
                                >
                                    {editions.map((e) => (
                                        <option key={e.name} value={e.name}>
                                            {e.name}
                                        </option>
                                    ))}
                                </select>
                            </label>
                        </div>
                        <nav
                            aria-label="Documentation"
                            className="mt-7 flex flex-col gap-5 overflow-y-auto pr-1 text-[15px]"
                        >
                            {nav.map((group) => (
                                <div key={group.name} className="flex flex-col gap-0.5">
                                    <span className="pt-1 pb-1.5 font-semibold">{group.name}</span>
                                    {(group.items ?? []).map((item) =>
                                        item.page !== undefined ? (
                                            <Link
                                                key={item.title}
                                                href={address(edition, lang, item.page)}
                                                aria-current={item.page === path ? 'page' : undefined}
                                                className={`rounded-md px-3 py-1.5 ${
                                                    item.page === path
                                                        ? 'bg-[#eaf8f1] font-medium text-[#0b6b42]'
                                                        : 'text-[#4c5c54] hover:text-ink'
                                                }`}
                                            >
                                                {item.title}
                                            </Link>
                                        ) : (
                                            <a
                                                key={item.title}
                                                href={item.href}
                                                className="px-3 py-1.5 text-[#4c5c54] hover:text-ink"
                                            >
                                                {item.title} ↗
                                            </a>
                                        ),
                                    )}
                                </div>
                            ))}
                        </nav>
                    </div>
                </aside>

                <main className="flex min-w-0 flex-1 gap-14 px-8 pt-14 pb-24 lg:px-14">
                    <article className="min-w-0 flex-1 lg:max-w-[760px]">
                        {edition === 'main' && (
                            <p className="m-0 mb-6 rounded-lg border border-[#f0d9a8] bg-[#fdf6e7] px-4 py-3 text-sm text-[#7a5300]">
                                These are the docs of the next release. Pick a version above for what is out today.
                            </p>
                        )}
                        <h1 className="m-0 mb-5 text-[44px] leading-[1.1] font-semibold tracking-[-0.02em]">{title}</h1>
                        <div className="doc" dangerouslySetInnerHTML={{ __html: html }} />
                        <div className="mt-14 flex flex-wrap justify-between gap-4 border-t border-[#e3eae6] pt-5 text-sm text-[#5b6b63]">
                            <a href={source} className="font-medium text-deep">
                                {edition === 'main' ? 'Edit this page on GitHub' : 'View this page on GitHub'}
                            </a>
                            <span className="font-mono text-xs">
                                {file} · {editions.find((e) => e.name === edition)?.ref}
                            </span>
                        </div>
                    </article>
                    <OnThisPage headings={headings} />
                </main>
            </div>
        </Layout>
    );
}
