import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

const github = 'https://github.com/larakitdev/larakit';
const demo = 'https://demo.larakit.com';

function Header({ version }: { version: string }) {
    return (
        <header className="border-b border-line-dark bg-ink text-[#e7f3ed]">
            <div className="mx-auto flex h-[68px] max-w-[1280px] items-center gap-8 px-8">
                <Link href="/" aria-label="Larakit home" className="flex">
                    <img src="/images/logo-dark.svg" alt="Larakit" className="h-[30px] w-auto" />
                </Link>
                <nav className="flex gap-7 text-[15px] font-medium text-[#b6cbc0]">
                    <a href="/docs" className="hover:text-mint">
                        Docs
                    </a>
                    <a href="/plugins" className="hover:text-mint">
                        Plugins
                    </a>
                    <a href={demo} className="hover:text-mint">
                        Demo
                    </a>
                    <a href={`${github}/blob/main/CHANGELOG.md`} className="hover:text-mint">
                        Changelog
                    </a>
                </nav>
                <div className="flex-1" />
                <span className="rounded border border-[#2a4a3a] px-2 py-1 font-mono text-xs text-mint">
                    v{version}
                </span>
                <a href={github} className="text-[15px] font-medium hover:text-mint">
                    GitHub ↗
                </a>
            </div>
        </header>
    );
}

function Footer() {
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
                    <a href="/plugins/submit">Submit a plugin</a>
                    <a href={demo}>Demo</a>
                </div>
                <div className={column}>
                    <b className="text-[#e7f3ed]">Project</b>
                    <a href={github}>GitHub</a>
                    <a href={`${github}/blob/main/CHANGELOG.md`}>Changelog</a>
                    <a href={`${github}/security`}>Security</a>
                </div>
            </div>
        </footer>
    );
}

export default function Layout({ children }: { children: ReactNode }) {
    const { version } = usePage<{ version: string }>().props;
    return (
        <div className="min-h-screen bg-white font-sans text-ink">
            <Header version={version} />
            {children}
            <Footer />
        </div>
    );
}
