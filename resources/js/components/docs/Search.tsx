import { router } from '@inertiajs/react';
import { useEffect, useId, useMemo, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { address, words } from './words';
import type { Locale } from './words';

type IndexPage = { p: string; t: string; s: { h?: string; a?: string; x: string }[] };

type Entry = {
    page: string;
    title: string;
    heading: string;
    anchor: string;
    text: string;
    find: { title: string; heading: string; text: string };
};

type Result = Entry & { score: number };

/**
 * Folds text for matching: lower case, no accents, Turkish ı as i. The result
 * has the same length as text, so a match points into the original.
 */
function fold(text: string) {
    return text
        .replace(/İ/g, 'i')
        .toLowerCase()
        .replace(/[\u0080-\uffff]/g, (ch) => (ch === 'ı' ? 'i' : ch.normalize('NFD')[0]));
}

const indexes = new Map<string, Promise<Entry[]>>();

function load(url: string) {
    let index = indexes.get(url);
    if (!index) {
        index = fetch(url, { headers: { Accept: 'application/json' } })
            .then((res) => {
                if (!res.ok) throw new Error(res.statusText);
                return res.json() as Promise<IndexPage[]>;
            })
            .then((pages) =>
                pages.flatMap((page) =>
                    page.s.map((s) => {
                        const heading = s.h ?? '';
                        return {
                            page: page.p,
                            title: page.t,
                            heading,
                            anchor: s.a ?? '',
                            text: s.x,
                            find: { title: fold(page.t), heading: fold(heading), text: fold(s.x) },
                        };
                    }),
                ),
            );
        index.catch(() => indexes.delete(url));
        indexes.set(url, index);
    }
    return index;
}

function startsWord(text: string, at: number) {
    return at === 0 || /[^\p{L}\p{N}]/u.test(text[at - 1]);
}

function search(entries: Entry[], query: string): Result[] {
    const terms = fold(query).split(/\s+/).filter(Boolean);
    if (terms.length === 0) return [];
    const results: Result[] = [];
    for (const entry of entries) {
        let score = 0;
        let all = true;
        for (const term of terms) {
            const { title, heading, text } = entry.find;
            const h = heading.indexOf(term);
            const t = title.indexOf(term);
            const x = text.indexOf(term);
            if (h < 0 && t < 0 && x < 0) {
                all = false;
                break;
            }
            if (h >= 0) score += startsWord(heading, h) ? 14 : 8;
            if (t >= 0) score += (startsWord(title, t) ? 8 : 4) + (entry.heading === '' ? 6 : 0);
            if (x >= 0) score += startsWord(text, x) ? 2 : 1;
        }
        if (all) results.push({ ...entry, score });
    }
    return results.sort((a, b) => b.score - a.score).slice(0, 40);
}

/** Marks every term in text. */
function marked(text: string, terms: string[]): ReactNode[] {
    const folded = fold(text);
    const ranges: [number, number][] = [];
    for (const term of terms) {
        for (let at = folded.indexOf(term); at >= 0; at = folded.indexOf(term, at + term.length)) {
            ranges.push([at, at + term.length]);
        }
    }
    ranges.sort((a, b) => a[0] - b[0]);
    const out: ReactNode[] = [];
    let from = 0;
    for (const [start, end] of ranges) {
        if (start < from) continue;
        out.push(text.slice(from, start), <mark key={start}>{text.slice(start, end)}</mark>);
        from = end;
    }
    out.push(text.slice(from));
    return out;
}

/** About 150 characters of text around the first term it holds. */
function snippet(entry: Entry, terms: string[]) {
    const at = Math.min(...terms.map((t) => entry.find.text.indexOf(t)).filter((i) => i >= 0));
    if (!Number.isFinite(at)) return entry.text.slice(0, 150) + (entry.text.length > 150 ? '…' : '');
    const start = Math.max(0, entry.text.lastIndexOf(' ', Math.max(0, at - 50)) + 1);
    const end = Math.min(entry.text.length, start + 150);
    return (start > 0 ? '…' : '') + entry.text.slice(start, end) + (end < entry.text.length ? '…' : '');
}

const isMac = typeof navigator !== 'undefined' && /Mac|iPhone|iPad/.test(navigator.platform);

export function shortcutLabel() {
    return isMac ? '⌘K' : 'Ctrl K';
}

type Props = {
    open: boolean;
    onClose: () => void;
    locale: Locale;
    edition: string;
    lang: string;
    path: string;
};

/** A spotlight over the docs of one edition, language and locale. */
export default function Search({ open, onClose, locale, edition, lang, path }: Props) {
    const t = words[locale];
    const dialog = useRef<HTMLDialogElement>(null);
    const input = useRef<HTMLInputElement>(null);
    const list = useRef<HTMLUListElement>(null);
    const id = useId();
    const [entries, setEntries] = useState<Entry[] | null>(null);
    const [failed, setFailed] = useState(false);
    const [query, setQuery] = useState('');
    const [active, setActive] = useState(0);
    const url = `${address(locale, edition, lang, '')}/search.json`;

    useEffect(() => {
        const el = dialog.current;
        if (!el) return;
        if (open && !el.open) {
            el.showModal();
            input.current?.select();
        } else if (!open && el.open) {
            el.close();
        }
    }, [open]);

    useEffect(() => {
        if (!open) return;
        let live = true;
        setFailed(false);
        load(url).then(
            (list) => live && setEntries(list),
            () => live && setFailed(true),
        );
        return () => {
            live = false;
        };
    }, [open, url]);

    const terms = useMemo(() => fold(query).split(/\s+/).filter(Boolean), [query]);
    const results = useMemo(() => (entries ? search(entries, query) : []), [entries, query]);

    useEffect(() => setActive(0), [query, url]);
    useEffect(() => {
        list.current?.querySelector(`[data-index="${active}"]`)?.scrollIntoView({ block: 'nearest' });
    }, [active]);

    const go = (result: Result) => {
        onClose();
        const hash = result.anchor ? `#${result.anchor}` : '';
        if (result.page === path) {
            if (result.anchor) {
                history.replaceState(history.state, '', hash);
                document.getElementById(result.anchor)?.scrollIntoView();
            } else {
                window.scrollTo(0, 0);
            }
            return;
        }
        router.visit(address(locale, edition, lang, result.page) + hash);
    };

    const onKeyDown = (e: React.KeyboardEvent) => {
        if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
            e.preventDefault();
            if (results.length === 0) return;
            const step = e.key === 'ArrowDown' ? 1 : -1;
            setActive((i) => (i + step + results.length) % results.length);
        } else if (e.key === 'Enter' && results[active]) {
            e.preventDefault();
            go(results[active]);
        }
    };

    const option = (i: number) => `${id}-option-${i}`;
    let status: ReactNode = null;
    if (failed) status = t.searchFailed;
    else if (!entries) status = t.searching;
    else if (query.trim() === '') status = t.typeToSearch;
    else if (results.length === 0) status = `${t.noResults} “${query.trim()}”`;

    return (
        <dialog
            ref={dialog}
            aria-label={t.searchLabel}
            onClose={onClose}
            onClick={(e) => e.target === dialog.current && onClose()}
            className="docs-search m-0 mx-auto mt-[min(12vh,96px)] w-[calc(100%-32px)] max-w-[640px] overflow-hidden rounded-xl border border-[#d5ded9] bg-white p-0 text-ink shadow-[0_24px_64px_rgba(12,26,20,0.28)] backdrop:bg-[rgba(12,26,20,0.45)]"
        >
            <div className="flex items-center gap-3 border-b border-[#e3eae6] px-4">
                <svg aria-hidden="true" viewBox="0 0 20 20" className="size-5 flex-none text-[#7a8a82]">
                    <circle cx="8.5" cy="8.5" r="5.5" fill="none" stroke="currentColor" strokeWidth="1.8" />
                    <path d="m13 13 4 4" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
                </svg>
                <input
                    ref={input}
                    type="search"
                    role="combobox"
                    aria-expanded={results.length > 0}
                    aria-controls={`${id}-results`}
                    aria-activedescendant={results[active] ? option(active) : undefined}
                    aria-autocomplete="list"
                    aria-label={t.searchDocs}
                    placeholder={t.searchDocs}
                    value={query}
                    onChange={(e) => setQuery(e.target.value)}
                    onKeyDown={onKeyDown}
                    autoComplete="off"
                    spellCheck={false}
                    className="h-14 min-w-0 flex-1 border-0 bg-transparent text-[17px] outline-none placeholder:text-[#8a9a92]"
                />
                <kbd className="hidden rounded border border-[#d5ded9] px-1.5 py-0.5 font-mono text-[11px] text-[#6a7a72] sm:block">
                    Esc
                </kbd>
            </div>
            <ul
                ref={list}
                id={`${id}-results`}
                role="listbox"
                aria-label={t.searchDocs}
                className="m-0 max-h-[min(60vh,480px)] list-none overflow-y-auto p-2"
            >
                {results.map((r, i) => (
                    <li
                        key={`${r.page}#${r.anchor}`}
                        id={option(i)}
                        role="option"
                        aria-selected={i === active}
                        data-index={i}
                        onMouseMove={() => setActive(i)}
                        onClick={() => go(r)}
                        className={`cursor-pointer rounded-lg px-3 py-2.5 ${i === active ? 'bg-[#eaf8f1]' : ''}`}
                    >
                        <div className="truncate text-xs text-[#6a7a72]">{r.title}</div>
                        <div className={`font-medium ${i === active ? 'text-[#0b6b42]' : 'text-ink'}`}>
                            {marked(r.heading || r.title, terms)}
                        </div>
                        {r.text && (
                            <div className="mt-0.5 line-clamp-2 text-sm leading-snug text-[#5b6b63]">
                                {marked(snippet(r, terms), terms)}
                            </div>
                        )}
                    </li>
                ))}
            </ul>
            <div role="status" className={`px-5 text-sm text-[#5b6b63] ${status ? 'pt-1 pb-6' : 'sr-only'}`}>
                {status ?? (query.trim() ? t.results(results.length) : '')}
            </div>
            <div className="hidden items-center gap-4 border-t border-[#e3eae6] bg-[#f7faf8] px-4 py-2 text-xs text-[#6a7a72] sm:flex">
                <span>
                    <kbd className="font-mono">↑↓</kbd> {t.toSelect}
                </span>
                <span>
                    <kbd className="font-mono">↵</kbd> {t.toOpen}
                </span>
                <span>
                    <kbd className="font-mono">Esc</kbd> {t.toClose}
                </span>
            </div>
        </dialog>
    );
}
