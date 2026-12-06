import type { ReactNode } from 'react';
import { CopyButton } from './CopyButton';

export type Lang = 'go' | 'rust' | 'json';

const keywords: Record<Lang, string[]> = {
    go: ['func', 'return', 'package', 'import', 'type', 'struct', 'var'],
    rust: ['pub', 'fn', 'let', 'use', 'impl', 'mut', 'struct'],
    json: [],
};

const colors = {
    text: '#d7efe3',
    muted: '#55705f',
    keyword: '#ff9b8a',
    string: '#8fe3b8',
    call: '#9cc9ff',
    number: '#f0c27a',
};

const token = /("(?:[^"\\]|\\.)*")|(\b\d+\b)|([A-Za-z_]\w*)(?=\s*[([<])|([A-Za-z_]\w*)|(\s+)|(.)/g;

function highlight(line: string, lang: Lang): ReactNode[] {
    const out: ReactNode[] = [];
    let i = 0;
    for (const [, str, num, call, word, space, other] of line.matchAll(token)) {
        const key = i++;
        if (str)
            out.push(
                <span key={key} style={{ color: colors.string }}>
                    {str}
                </span>,
            );
        else if (num)
            out.push(
                <span key={key} style={{ color: colors.number }}>
                    {num}
                </span>,
            );
        else if (call)
            out.push(
                <span key={key} style={{ color: keywords[lang].includes(call) ? colors.keyword : colors.call }}>
                    {call}
                </span>,
            );
        else if (word && keywords[lang].includes(word))
            out.push(
                <span key={key} style={{ color: colors.keyword }}>
                    {word}
                </span>,
            );
        else out.push(word ?? space?.replaceAll('\t', '    ') ?? other);
    }
    return out;
}

/** Line numbers and highlighted code, without a frame. */
export function CodeBody({ code, lang, size = 13 }: { code: string; lang: Lang; size?: number }) {
    const lines = code.replace(/^\n+|\n+$/g, '').split('\n');
    const text = { fontSize: size, lineHeight: 1.75 };
    return (
        <div className="grid min-h-0 flex-1 grid-cols-[auto_minmax(0,1fr)] overflow-x-auto font-mono">
            <pre
                aria-hidden="true"
                className="m-0 py-4 pr-3 pl-4 text-right select-none"
                style={{ ...text, color: colors.muted }}
            >
                {lines.map((_, n) => n + 1).join('\n')}
            </pre>
            <pre className="m-0 py-4 pr-[18px] pl-1.5 whitespace-pre" style={{ ...text, color: colors.text }}>
                {lines.map((line, n) => (
                    <span key={n}>
                        {highlight(line, lang)}
                        {n < lines.length - 1 && '\n'}
                    </span>
                ))}
            </pre>
        </div>
    );
}

const labels: Record<Lang, string> = { go: 'Go', rust: 'Rust', json: 'JSON' };

/** A code editor window: a file tab, line numbers and highlighted code. */
export function Editor({
    file,
    code,
    lang,
    label,
    size,
    className = '',
}: {
    file: string;
    code: string;
    lang: Lang;
    label?: string;
    size?: number;
    className?: string;
}) {
    return (
        <div
            className={`flex min-w-0 flex-col overflow-hidden rounded-[10px] border border-line-dark bg-[#0b1712] ${className}`}
        >
            <div className="flex items-stretch justify-between border-b border-line-dark bg-[#0f1f18] font-mono text-xs">
                <span className="-mb-px border-r border-b border-r-line-dark border-b-ink-2 bg-ink-2 px-3.5 py-[9px] text-[#d7efe3]">
                    {file}
                </span>
                <span className="flex items-center gap-2.5 pr-2 pl-3.5 text-[#55705f]">
                    {label ?? labels[lang]}
                    <CopyButton text={code} />
                </span>
            </div>
            <CodeBody code={code} lang={lang} size={size} />
        </div>
    );
}

export function Terminal({ command, className = '' }: { command: string; className?: string }) {
    return (
        <div
            className={`flex flex-col overflow-hidden rounded-[10px] border border-line-dark bg-[#0b1712] ${className}`}
        >
            <div className="flex items-center justify-between border-b border-line-dark bg-[#0f1f18] py-1.5 pr-2 pl-3.5 font-mono text-xs text-[#55705f]">
                Terminal
                <CopyButton text={command} />
            </div>
            <pre className="m-0 flex-1 px-[18px] py-4 font-mono text-sm leading-[1.75] text-[#d7efe3]">
                <span className="text-[#8fe3b8]">$</span> {command}
            </pre>
        </div>
    );
}
