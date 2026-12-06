import { Link, usePage } from '@inertiajs/react';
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
                <img src={user.avatar} alt="" className="size-7 rounded-full border border-[#2a4a3a]" />
            ) : (
                <span className="flex size-7 items-center justify-center rounded-full bg-[#1d3a2c] text-xs text-mint">
                    {user.name.slice(0, 1).toUpperCase()}
                </span>
            )}
            <span>{user.login || user.name}</span>
        </a>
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
                        className="hidden rounded border border-[#2a4a3a] px-2 py-1 font-mono text-xs text-mint hover:border-mint sm:block"
                    >
                        v{version}
                    </a>
                )}
                <a href={github} className="hidden text-[15px] font-medium hover:text-mint sm:block">
                    GitHub ↗
                </a>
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
        <div className="min-h-screen bg-white font-sans text-ink">
            <Notice notice={notice} />
            <Header version={version} user={user} />
            {status && (
                <div role="status" className="border-b border-[#bfe8d3] bg-[#eaf8f1] text-sm">
                    <div className="mx-auto max-w-[1280px] px-8 py-3">{status}</div>
                </div>
            )}
            {children}
            <Footer pages={footer} />
        </div>
    );
}
