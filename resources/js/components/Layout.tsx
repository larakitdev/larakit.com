import { Link, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import type { ReactNode } from 'react';
import type { SharedProps } from '../types';

const github = 'https://github.com/larakitdev/larakit';
const demo = 'https://demo.larakit.com';

function Notice({ notice }: { notice: SharedProps['notice'] }) {
    if (!notice.text) return null;
    const text = <span className="font-medium">{notice.text}</span>;
    return (
        <div className="bg-mint text-center text-sm text-ink">
            <div className="mx-auto max-w-[1280px] px-8 py-2">
                {notice.url ? (
                    <a href={notice.url} className="hover:underline">
                        {text} →
                    </a>
                ) : (
                    text
                )}
            </div>
        </div>
    );
}

function Account({ user }: { user: SharedProps['user'] }) {
    if (!user) {
        return (
            <a href="/account" className="text-[15px] font-medium hover:text-mint">
                Sign in
            </a>
        );
    }
    return (
        <a
            href="/account"
            className="flex items-center gap-2 text-[15px] font-medium hover:text-mint"
            title={user.name}
        >
            {user.avatar ? (
                <img src={user.avatar} alt="" className="size-7 rounded-full border border-code-line" />
            ) : (
                <span className="flex size-7 items-center justify-center rounded-full bg-ink-2 text-xs text-mint">
                    {user.name.slice(0, 1).toUpperCase()}
                </span>
            )}
            <span>{user.login || user.name}</span>
        </a>
    );
}

type Theme = 'system' | 'light' | 'dark';
const themes: Theme[] = ['system', 'light', 'dark'];
const themeLabels: Record<Theme, string> = { system: 'Theme: system', light: 'Theme: light', dark: 'Theme: dark' };

/** Puts the site in the theme picked, or the system's when it is "system". app.html does the same before drawing. */
function applyTheme(theme: Theme) {
    const dark = theme === 'dark' || (theme === 'system' && matchMedia('(prefers-color-scheme: dark)').matches);
    document.documentElement.dataset.theme = dark ? 'dark' : 'light';
}

/** A button in the header that moves through the system's theme, light and dark, and keeps the pick. */
function ThemeButton() {
    const [theme, setTheme] = useState<Theme>('system');
    useEffect(() => {
        try {
            const picked = localStorage.getItem('larakit-site-theme');
            if (picked === 'light' || picked === 'dark') setTheme(picked);
        } catch {
            // Storage may be off: the system's theme it is.
        }
    }, []);
    useEffect(() => {
        applyTheme(theme);
        if (theme !== 'system') return;
        const media = matchMedia('(prefers-color-scheme: dark)');
        const follow = () => applyTheme('system');
        media.addEventListener('change', follow);
        return () => media.removeEventListener('change', follow);
    }, [theme]);
    const next = () => {
        const t = themes[(themes.indexOf(theme) + 1) % themes.length];
        setTheme(t);
        try {
            if (t === 'system') localStorage.removeItem('larakit-site-theme');
            else localStorage.setItem('larakit-site-theme', t);
        } catch {
            // The pick lasts until the page is left.
        }
    };
    return (
        <button
            type="button"
            onClick={next}
            title={themeLabels[theme]}
            aria-label={themeLabels[theme]}
            className="grid size-8 flex-none cursor-pointer place-items-center rounded-md text-[#b6cbc0] hover:text-mint focus-visible:outline-2 focus-visible:outline-mint"
        >
            <svg
                aria-hidden="true"
                viewBox="0 0 20 20"
                fill="none"
                stroke="currentColor"
                strokeWidth="1.6"
                className="size-[18px]"
            >
                {theme === 'light' && (
                    <>
                        <circle cx="10" cy="10" r="3.5" />
                        <path
                            d="M10 2.5v1.8M10 15.7v1.8M2.5 10h1.8M15.7 10h1.8M4.7 4.7l1.3 1.3M14 14l1.3 1.3M4.7 15.3 6 14M14 6l1.3-1.3"
                            strokeLinecap="round"
                        />
                    </>
                )}
                {theme === 'dark' && (
                    <path d="M16 12.2A6.5 6.5 0 0 1 7.8 4a6.5 6.5 0 1 0 8.2 8.2Z" strokeLinejoin="round" />
                )}
                {theme === 'system' && (
                    <>
                        <rect x="2.75" y="3.75" width="14.5" height="10" rx="1.5" />
                        <path d="M7 17h6M10 13.75V17" strokeLinecap="round" />
                    </>
                )}
            </svg>
        </button>
    );
}

function Header({ version, user }: { version: string; user: SharedProps['user'] }) {
    return (
        <header className="border-b border-line-dark bg-ink text-[#e7f3ed]">
            <div className="mx-auto flex max-w-[1280px] flex-wrap items-center gap-x-8 px-4 sm:px-8 md:h-[68px] md:flex-nowrap">
                <Link href="/" aria-label="Larakit home" className="flex h-[60px] flex-none items-center md:h-auto">
                    <img src="/images/logo-dark.svg" alt="Larakit" className="h-[36px] w-auto" />
                </Link>
                <nav className="order-last -mx-4 flex w-[calc(100%+32px)] gap-7 overflow-x-auto border-t border-line-dark px-4 py-3 text-[15px] font-medium whitespace-nowrap text-[#b6cbc0] sm:-mx-8 sm:w-[calc(100%+64px)] sm:px-8 md:order-none md:mx-0 md:w-auto md:border-0 md:p-0">
                    <a href="/docs" className="hover:text-mint">
                        Docs
                    </a>
                    <a href="/plugins" className="hover:text-mint">
                        Plugins
                    </a>
                    <a href="/blog" className="hover:text-mint">
                        Blog
                    </a>
                    <a href={demo} className="hover:text-mint">
                        Demo
                    </a>
                </nav>
                <div className="flex-1" />
                {version && (
                    <a
                        href={`${github}/releases`}
                        className="hidden rounded border border-code-line px-2 py-1 font-mono text-xs text-mint hover:border-mint sm:block"
                    >
                        v{version}
                    </a>
                )}
                <a href={github} className="hidden text-[15px] font-medium hover:text-mint sm:block">
                    GitHub ↗
                </a>
                <ThemeButton />
                <Account user={user} />
            </div>
        </header>
    );
}

function Footer({ pages }: { pages: SharedProps['footer'] }) {
    const column = 'flex flex-[1_1_140px] flex-col gap-2.5 text-sm';
    return (
        <footer className="bg-ink text-[#b6cbc0]">
            <div className="mx-auto flex max-w-[1280px] flex-wrap gap-10 px-8 py-16">
                <div className="flex flex-[2_1_300px] flex-col gap-3.5">
                    <img src="/images/logo-dark.svg" alt="Larakit" className="h-9 w-auto self-start" />
                    <p className="m-0 max-w-[380px] text-[13px] leading-relaxed">
                        MIT licensed. Laravel is a trademark of Laravel Holdings Inc. Larakit is an independent project,
                        not made by or affiliated with Laravel.
                    </p>
                </div>
                <div className={column}>
                    <b className="text-[#e7f3ed]">Docs</b>
                    <a href="/docs/go">Go</a>
                    <a href="/docs/rust">Rust</a>
                    <a href={`${github}/tree/main/protocol`}>Protocol</a>
                </div>
                <div className={column}>
                    <b className="text-[#e7f3ed]">Ecosystem</b>
                    <a href="/plugins">Plugins</a>
                    <a href="/account">Submit a plugin</a>
                    <a href="/blog">Blog</a>
                    <a href={demo}>Demo</a>
                </div>
                <div className={column}>
                    <b className="text-[#e7f3ed]">Project</b>
                    <a href={github}>GitHub</a>
                    <a href={`${github}/blob/main/CHANGELOG.md`}>Changelog</a>
                    <a href={`${github}/security`}>Security</a>
                    {pages.map((page) => (
                        <a key={page.href} href={page.href}>
                            {page.title}
                        </a>
                    ))}
                </div>
            </div>
        </footer>
    );
}

export default function Layout({ children }: { children: ReactNode }) {
    const { version, notice, footer, user, status } = usePage<SharedProps>().props;
    return (
        <div className="min-h-screen bg-surface font-sans text-fg">
            <Notice notice={notice} />
            <Header version={version} user={user} />
            {status && (
                <div role="status" className="border-b border-tint-line bg-tint text-sm">
                    <div className="mx-auto max-w-[1280px] px-8 py-3">{status}</div>
                </div>
            )}
            {children}
            <Footer pages={footer} />
        </div>
    );
}
