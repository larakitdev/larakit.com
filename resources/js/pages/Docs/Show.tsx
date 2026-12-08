import { Link, router } from '@inertiajs/react';
import { useEffect, useId, useRef, useState } from 'react';
import Layout from '../../components/Layout';
import { codeOf, copyText, packageManager, pickPackageManager } from '../../components/copy';
import Search, { shortcutLabel } from '../../components/docs/Search';
import { address, localeNames, words } from '../../components/docs/words';
import type { Locale } from '../../components/docs/words';

type Item = { title: string; page?: string; href?: string; items?: Item[] };
type Group = { name: string; items: Item[] | null };
type Heading = { id: string; title: string; level: number };
type Lang = 'go' | 'rust';

type Props = {
    editions: { name: string; ref: string }[];
    edition: string;
    locale: Locale;
    locales: Locale[];
    translated: Locale[] | null;
    lang: Lang;
    path: string;
    title: string;
    description: string;
    html: string;
    headings: Heading[] | null;
    nav: Group[] | null;
    source: string;
    file: string;
};

const segment = (on: boolean) =>
    `flex h-7 items-center justify-center rounded-md px-3 text-[13px] font-medium focus-visible:outline-2 focus-visible:outline-link ${
        on ? 'bg-surface text-fg shadow-[0_1px_2px_rgba(12,26,20,0.12)]' : 'text-muted hover:text-fg'
    }`;

function LanguageSwitch({ locale, lang, edition, path }: Pick<Props, 'locale' | 'lang' | 'edition' | 'path'>) {
    const option = (value: Lang, label: string) => (
        <Link
            href={`${address(locale, edition, value, path)}${typeof window === 'undefined' ? '' : window.location.hash}`}
            preserveScroll
            aria-current={lang === value ? 'true' : undefined}
            className={segment(lang === value)}
        >
            {label}
        </Link>
    );
    return (
        <div
            role="group"
            aria-label={words[locale].language}
            className="grid flex-1 grid-cols-2 rounded-lg bg-surface-3 p-0.5"
        >
            {option('go', 'Go')}
            {option('rust', 'Rust')}
        </div>
    );
}

function Flag({ locale }: { locale: Locale }) {
    const clip = useId();
    if (locale === 'tr') {
        return (
            <svg aria-hidden="true" viewBox="0 0 30 20" className="h-3.5 w-[21px] flex-none rounded-[2px]">
                <rect width="30" height="20" fill="#e30a17" />
                <circle cx="11.25" cy="10" r="5" fill="#fff" />
                <circle cx="12.5" cy="10" r="4" fill="#e30a17" />
                <path fill="#fff" d="m14.6 10 3.92-1.27-2.42 3.33V7.94l2.42 3.33z" transform="rotate(-18 16.4 10)" />
            </svg>
        );
    }
    return (
        <svg aria-hidden="true" viewBox="0 0 60 40" className="h-3.5 w-[21px] flex-none rounded-[2px]">
            <clipPath id={clip}>
                <path d="M0 0h60v40H0z" />
            </clipPath>
            <g clipPath={`url(#${clip})`}>
                <path fill="#012169" d="M0 0h60v40H0z" />
                <path stroke="#fff" strokeWidth="8" d="m0 0 60 40m0-40L0 40" />
                <path stroke="#c8102e" strokeWidth="3" d="m0 0 60 40m0-40L0 40" />
                <path stroke="#fff" strokeWidth="12" d="M30 0v40M0 20h60" />
                <path stroke="#c8102e" strokeWidth="7" d="M30 0v40M0 20h60" />
            </g>
        </svg>
    );
}

/** The docs language: a button with the current flag that opens the others. */
function LocaleSelect({
    locale,
    locales,
    lang,
    edition,
    path,
}: Pick<Props, 'locale' | 'locales' | 'lang' | 'edition' | 'path'>) {
    const [open, setOpen] = useState(false);
    const root = useRef<HTMLDivElement>(null);
    useEffect(() => {
        if (!open) return;
        const away = (e: MouseEvent) => !root.current?.contains(e.target as Node) && setOpen(false);
        const esc = (e: KeyboardEvent) => {
            if (e.key === 'Escape') {
                setOpen(false);
                root.current?.querySelector('button')?.focus();
            }
        };
        document.addEventListener('mousedown', away);
        document.addEventListener('keydown', esc);
        return () => {
            document.removeEventListener('mousedown', away);
            document.removeEventListener('keydown', esc);
        };
    }, [open]);
    useEffect(() => setOpen(false), [locale]);

    return (
        <div ref={root} className="relative flex-none">
            <button
                type="button"
                onClick={() => setOpen((o) => !o)}
                aria-expanded={open}
                aria-controls="docs-locales"
                aria-label={`${words[locale].docsLanguage}: ${localeNames[locale]}`}
                className="flex h-9 cursor-pointer items-center gap-2 rounded-lg border border-line-2 bg-surface pr-2 pl-2.5 text-sm font-semibold hover:border-line-3 focus-visible:outline-2 focus-visible:outline-link"
            >
                <Flag locale={locale} />
                {locale.toUpperCase()}
                <svg aria-hidden="true" viewBox="0 0 12 12" className="size-3 text-muted">
                    <path d="m3 4.5 3 3 3-3" fill="none" stroke="currentColor" strokeWidth="1.5" />
                </svg>
            </button>
            {open && (
                <ul
                    id="docs-locales"
                    aria-label={words[locale].docsLanguage}
                    className="absolute top-[calc(100%+6px)] right-0 z-30 m-0 w-44 list-none rounded-lg border border-line-2 bg-surface p-1 shadow-[0_12px_32px_rgba(12,26,20,0.16)]"
                >
                    {locales.map((value) => (
                        <li key={value}>
                            <Link
                                href={address(value, edition, lang, path)}
                                lang={value}
                                hrefLang={value}
                                aria-current={locale === value ? 'true' : undefined}
                                className={`flex items-center gap-2.5 rounded-md px-2.5 py-2 text-sm focus-visible:outline-2 focus-visible:outline-link ${
                                    locale === value ? 'bg-tint font-semibold text-link' : 'text-fg hover:bg-surface-3'
                                }`}
                            >
                                <Flag locale={value} />
                                <span className="w-6 font-semibold">{value.toUpperCase()}</span>
                                <span className="text-muted">{localeNames[value]}</span>
                            </Link>
                        </li>
                    ))}
                </ul>
            )}
        </div>
    );
}

function VersionSelect({
    editions,
    edition,
    locale,
    lang,
    path,
}: Pick<Props, 'editions' | 'edition' | 'locale' | 'lang' | 'path'>) {
    return (
        <label className="flex h-8 items-center rounded-lg border border-line-2 pr-1 pl-2.5 focus-within:outline-2 focus-within:outline-link">
            <span className="sr-only">{words[locale].version}</span>
            <select
                value={edition}
                onChange={(e) => router.visit(address(locale, e.target.value, lang, path))}
                className="cursor-pointer border-0 bg-transparent font-mono text-[13px] text-fg outline-none"
            >
                {editions.map((e) => (
                    <option key={e.name} value={e.name}>
                        {e.name}
                    </option>
                ))}
            </select>
        </label>
    );
}

function SearchButton({ locale, onOpen, className = '' }: { locale: Locale; onOpen: () => void; className?: string }) {
    return (
        <button
            type="button"
            onClick={onOpen}
            aria-haspopup="dialog"
            aria-keyshortcuts="Meta+K Control+K"
            className={`flex h-9 cursor-pointer items-center gap-2.5 rounded-lg border border-line-2 bg-surface px-3 text-left text-sm text-muted hover:border-line-3 focus-visible:outline-2 focus-visible:outline-link ${className}`}
        >
            <svg aria-hidden="true" viewBox="0 0 20 20" className="size-4 flex-none">
                <circle cx="8.5" cy="8.5" r="5.5" fill="none" stroke="currentColor" strokeWidth="1.8" />
                <path d="m13 13 4 4" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
            </svg>
            <span className="flex-1">{words[locale].searchDocs}</span>
            <kbd className="hidden rounded border border-line-2 px-1.5 font-mono text-[11px] sm:block">
                {shortcutLabel()}
            </kbd>
        </button>
    );
}

const sectionKey = (group: Group) => `section:${group.name}`;
const pageKey = (item: Item) => `page:${item.page ?? item.href ?? item.title}`;

const holds = (item: Item, path: string): boolean =>
    item.page === path || (item.items ?? []).some((child) => holds(child, path));

/** The keys of the section and the page that hold the current page, so they open by themselves. */
function trail(nav: Group[], path: string): string[] {
    const keys: string[] = [];
    for (const group of nav) {
        for (const item of group.items ?? []) {
            if (!holds(item, path)) continue;
            keys.push(sectionKey(group));
            if (item.items?.length) keys.push(pageKey(item));
        }
    }
    return keys;
}

/** Where the menu keeps the sections a reader opened, for the rest of the visit. */
const openedKey = 'larakit-docs-menu';

function readOpened(): string[] {
    try {
        const saved: unknown = JSON.parse(sessionStorage.getItem(openedKey) ?? '[]');
        return Array.isArray(saved) ? saved.filter((key): key is string => typeof key === 'string') : [];
    } catch {
        return [];
    }
}

function saveOpened(keys: Set<string>) {
    try {
        sessionStorage.setItem(openedKey, JSON.stringify([...keys]));
    } catch {
        // Storage may be off; the menu then only forgets.
    }
}

function Chevron({ open }: { open: boolean }) {
    return (
        <svg
            aria-hidden="true"
            viewBox="0 0 16 16"
            className={`size-4 flex-none text-muted transition-transform duration-150 motion-reduce:transition-none ${open ? 'rotate-90' : ''}`}
        >
            <path
                d="m6 4 4 4-4 4"
                fill="none"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinecap="round"
                strokeLinejoin="round"
            />
        </svg>
    );
}

const ring = 'focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-link';

/**
 * The docs menu: each section is a row that opens and closes its pages, and a
 * page with sub-pages opens and closes them the same way. The section and page
 * that hold the current page open by themselves.
 */
function Nav({
    nav,
    locale,
    edition,
    lang,
    path,
}: { nav: Group[] } & Pick<Props, 'locale' | 'edition' | 'lang' | 'path'>) {
    const base = useId();
    const here = trail(nav, path);
    const [open, setOpen] = useState(() => new Set(here));
    const hereKey = here.join('\n');
    useEffect(() => {
        setOpen((prev) => {
            const next = new Set([...prev, ...readOpened(), ...hereKey.split('\n').filter(Boolean)]);
            saveOpened(next);
            return next;
        });
    }, [hereKey]);

    const toggle = (key: string) =>
        setOpen((prev) => {
            const next = new Set(prev);
            if (!next.delete(key)) next.add(key);
            saveOpened(next);
            return next;
        });

    const link = (item: Item, size: string) =>
        item.page !== undefined ? (
            <Link
                href={address(locale, edition, lang, item.page)}
                aria-current={item.page === path ? 'page' : undefined}
                className={`block min-w-0 flex-1 rounded-md px-3 py-1.5 ${size} ${ring} ${
                    item.page === path ? 'bg-tint font-medium text-link' : 'text-fg-3 hover:text-fg'
                }`}
            >
                {item.title}
            </Link>
        ) : (
            <a
                href={item.href}
                className={`block min-w-0 flex-1 rounded-md px-3 py-1.5 text-fg-3 hover:text-fg ${size} ${ring}`}
            >
                {item.title} ↗
            </a>
        );

    return (
        <nav aria-label={words[locale].docs} className="flex flex-col gap-1 text-[15px]">
            {nav.map((group, g) => {
                const id = `${base}-${g}`;
                const shown = open.has(sectionKey(group));
                return (
                    <div key={group.name}>
                        <button
                            type="button"
                            aria-expanded={shown}
                            aria-controls={id}
                            onClick={() => toggle(sectionKey(group))}
                            className={`flex w-full cursor-pointer items-center justify-between gap-2 rounded-md px-3 py-2 text-left font-semibold hover:bg-surface-3 ${ring}`}
                        >
                            <span>{group.name}</span>
                            <Chevron open={shown} />
                        </button>
                        <ul
                            id={id}
                            hidden={!shown}
                            className={`m-0 mt-0.5 mb-2 list-none flex-col gap-0.5 p-0 pl-3 ${shown ? 'flex' : 'hidden'}`}
                        >
                            {(group.items ?? []).map((item, i) => {
                                const children = item.items ?? [];
                                if (children.length === 0) {
                                    return (
                                        <li key={item.title} className="flex">
                                            {link(item, '')}
                                        </li>
                                    );
                                }
                                const subId = `${id}-${i}`;
                                const subShown = open.has(pageKey(item));
                                return (
                                    <li key={item.title}>
                                        <div className="flex items-center gap-0.5">
                                            {link(item, '')}
                                            <button
                                                type="button"
                                                aria-expanded={subShown}
                                                aria-controls={subId}
                                                aria-label={`${item.title}: ${words[locale].subPages}`}
                                                onClick={() => toggle(pageKey(item))}
                                                className={`flex size-8 flex-none cursor-pointer items-center justify-center rounded-md hover:bg-surface-3 ${ring}`}
                                            >
                                                <Chevron open={subShown} />
                                            </button>
                                        </div>
                                        <ul
                                            id={subId}
                                            hidden={!subShown}
                                            className={`m-0 mt-0.5 ml-3 list-none flex-col gap-0.5 border-l border-line p-0 pl-2 ${subShown ? 'flex' : 'hidden'}`}
                                        >
                                            {children.map((child) => (
                                                <li key={child.title} className="flex">
                                                    {link(child, 'text-[14px]')}
                                                </li>
                                            ))}
                                        </ul>
                                    </li>
                                );
                            })}
                        </ul>
                    </div>
                );
            })}
        </nav>
    );
}

function OnThisPage({ headings, locale }: { headings: Heading[]; locale: Locale }) {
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
        <nav
            aria-label={words[locale].onThisPage}
            className="sticky top-[89px] hidden w-[240px] flex-none self-start xl:block"
        >
            <p className="m-0 mb-3 text-sm font-semibold">{words[locale].onThisPage}</p>
            <ul className="m-0 flex list-none flex-col gap-2 border-l border-line p-0 text-sm">
                {headings.map((h) => (
                    <li key={h.id} className={h.level === 3 ? 'pl-7' : 'pl-4'}>
                        <a
                            href={`#${h.id}`}
                            className={`-ml-px block border-l pl-0 ${current === h.id ? 'border-link font-medium text-link' : 'border-transparent text-muted hover:text-fg'}`}
                        >
                            <span className="-ml-px pl-3">{h.title}</span>
                        </a>
                    </li>
                ))}
            </ul>
        </nav>
    );
}

/** Copies a code block when its button is pressed, and says so for a moment. */
function useCopyButtons(root: React.RefObject<HTMLDivElement | null>) {
    useEffect(() => {
        const el = root.current;
        if (!el) return;
        const onClick = (e: MouseEvent) => {
            const button = (e.target as Element).closest<HTMLButtonElement>('button.copy-code');
            const editor = button?.closest('.editor');
            if (!button || !editor) return;
            const status = button.querySelector('.copy-status');
            void copyText(codeOf(editor)).then(() => {
                if (status) status.textContent = button.dataset.done ?? '';
                button.classList.add('is-copied');
                window.clearTimeout(Number(button.dataset.timer));
                button.dataset.timer = String(
                    window.setTimeout(() => {
                        if (status) status.textContent = '';
                        button.classList.remove('is-copied');
                    }, 2000),
                );
            });
        };
        el.addEventListener('click', onClick);
        return () => el.removeEventListener('click', onClick);
    }, [root]);
}

/** Lets the reader pick npm, pnpm or bun once for every terminal block. */
function usePackageManagerTabs(root: React.RefObject<HTMLDivElement | null>, html: string) {
    useEffect(() => {
        pickPackageManager(packageManager(), false);
    }, [html]);
    useEffect(() => {
        const el = root.current;
        if (!el) return;
        const onClick = (e: MouseEvent) => {
            const tab = (e.target as Element).closest<HTMLButtonElement>('button.pm-tab');
            if (tab?.dataset.pm) pickPackageManager(tab.dataset.pm);
        };
        el.addEventListener('click', onClick);
        return () => el.removeEventListener('click', onClick);
    }, [root]);
}

export default function Show(props: Props) {
    const { editions, edition, locale, locales, lang, path, title, html, source, file } = props;
    const nav = props.nav ?? [];
    const headings = props.headings ?? [];
    const t = words[locale];
    const translated = (props.translated ?? []).includes(locale);
    const [searching, setSearching] = useState(false);
    const [menu, setMenu] = useState(false);
    const doc = useRef<HTMLDivElement>(null);
    useCopyButtons(doc);
    usePackageManagerTabs(doc, html);

    useEffect(() => {
        document.documentElement.lang = locale;
        return () => {
            document.documentElement.lang = 'en';
        };
    }, [locale]);

    useEffect(() => {
        const onKey = (e: KeyboardEvent) => {
            if ((e.metaKey || e.ctrlKey) && !e.altKey && e.key.toLowerCase() === 'k') {
                e.preventDefault();
                setSearching(true);
            }
        };
        window.addEventListener('keydown', onKey);
        return () => window.removeEventListener('keydown', onKey);
    }, []);

    useEffect(() => setMenu(false), [path, lang, locale, edition]);

    const at = { locale, edition, lang, path };
    const switches = (
        <div className="flex items-center gap-3">
            <LanguageSwitch {...at} />
            <VersionSelect editions={editions} {...at} />
        </div>
    );

    return (
        <Layout>
            <div className="sticky top-0 z-20 border-b border-line bg-surface/95 backdrop-blur">
                <div className="mx-auto flex max-w-[1760px] items-center gap-2 px-4 py-2.5 sm:px-8 lg:px-6">
                    <button
                        type="button"
                        onClick={() => setMenu((m) => !m)}
                        aria-expanded={menu}
                        aria-controls="docs-menu"
                        className="flex h-9 flex-none cursor-pointer items-center gap-2 rounded-lg border border-line-2 px-3 text-sm font-semibold focus-visible:outline-2 focus-visible:outline-link lg:hidden"
                    >
                        <svg aria-hidden="true" viewBox="0 0 20 20" className="size-4">
                            {menu ? (
                                <path
                                    d="m5 5 10 10M15 5 5 15"
                                    stroke="currentColor"
                                    strokeWidth="1.8"
                                    strokeLinecap="round"
                                />
                            ) : (
                                <path
                                    d="M3 6h14M3 10h14M3 14h14"
                                    stroke="currentColor"
                                    strokeWidth="1.8"
                                    strokeLinecap="round"
                                />
                            )}
                        </svg>
                        <span className="sr-only sm:not-sr-only">{menu ? t.closeMenu : t.menu}</span>
                    </button>
                    <span className="hidden text-xl font-semibold tracking-[-0.01em] lg:block">{t.docs}</span>
                    <div className="hidden w-[230px] lg:ml-8 lg:block">{switches}</div>
                    <div className="ml-auto flex min-w-0 flex-1 items-center justify-end gap-2">
                        <SearchButton
                            locale={locale}
                            onOpen={() => setSearching(true)}
                            className="w-full min-w-0 sm:max-w-[300px]"
                        />
                        <LocaleSelect locales={locales} {...at} />
                    </div>
                </div>
                {menu && (
                    <div
                        id="docs-menu"
                        className="max-h-[calc(100vh-57px)] overflow-y-auto border-t border-line px-4 pt-4 pb-8 sm:px-8"
                    >
                        <div className="max-w-[420px]">{switches}</div>
                        <div className="mt-6">
                            <Nav nav={nav} {...at} />
                        </div>
                    </div>
                )}
            </div>

            <div className="mx-auto flex max-w-[1760px] items-stretch">
                {/* The menu scrolls on its own, and a scroll that reaches its end stays in it. */}
                <aside className="sticky top-[57px] hidden h-[calc(100dvh-57px)] w-[280px] flex-none self-start overflow-y-auto overscroll-contain border-r border-line px-6 pt-7 pb-28 lg:block">
                    <Nav nav={nav} {...at} />
                </aside>

                <main className="flex min-w-0 flex-1 justify-center gap-16 px-4 pt-8 pb-24 sm:px-8 sm:pt-14 lg:px-14">
                    <article className="min-w-0 flex-1 lg:max-w-[900px]">
                        {!translated && t.notTranslated && (
                            <p
                                lang={locale}
                                className="m-0 mb-6 rounded-lg border border-[#cfe3f7] bg-[#eef6fd] px-4 py-3 text-sm text-[#1d4f80] dark:border-[#1f3a57] dark:bg-[#0f1f2e] dark:text-[#9cc9ff]"
                            >
                                {t.notTranslated}
                            </p>
                        )}
                        {edition === 'main' && (
                            <p className="m-0 mb-6 rounded-lg border border-[#f0d9a8] bg-[#fdf6e7] px-4 py-3 text-sm text-[#7a5300] dark:border-[#4a3a14] dark:bg-[#231c0b] dark:text-[#f0c27a]">
                                {t.nextRelease}
                            </p>
                        )}
                        <div lang={translated ? locale : 'en'}>
                            <h1 className="m-0 mb-5 text-[32px] leading-[1.15] font-semibold tracking-[-0.02em] break-words sm:text-[44px] sm:leading-[1.1]">
                                {title}
                            </h1>
                            <div ref={doc} className="doc" dangerouslySetInnerHTML={{ __html: html }} />
                        </div>
                        <div className="mt-14 flex flex-wrap justify-between gap-4 border-t border-line pt-5 text-sm text-muted">
                            <a href={source} className="font-medium text-link">
                                {edition === 'main' ? t.edit : t.view}
                            </a>
                            <span className="font-mono text-xs break-all">
                                {file} · {editions.find((e) => e.name === edition)?.ref}
                            </span>
                        </div>
                    </article>
                    <OnThisPage headings={headings} locale={locale} />
                </main>
            </div>
            <Search open={searching} onClose={() => setSearching(false)} {...at} />
        </Layout>
    );
}
