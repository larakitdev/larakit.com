import { useEffect, useState } from 'react';
import { copyText } from './copy';

/** A small "Copy" button for the dark code windows; it says "Copied" for a moment. */
export function CopyButton({ text, className = '' }: { text: string; className?: string }) {
    const [copied, setCopied] = useState(false);
    useEffect(() => {
        if (!copied) return;
        const done = setTimeout(() => setCopied(false), 2000);
        return () => clearTimeout(done);
    }, [copied]);

    return (
        <button
            type="button"
            aria-label="Copy code"
            title="Copy code"
            onClick={() => void copyText(text.replace(/^\n+|\n+$/g, '')).then(() => setCopied(true))}
            className={`copy-code copy-code-dark ${copied ? 'is-copied' : ''} ${className}`}
        >
            <svg
                className="copy-icon"
                aria-hidden="true"
                viewBox="0 0 16 16"
                fill="none"
                stroke="currentColor"
                strokeWidth="1.4"
            >
                <rect x="5.5" y="5.5" width="8" height="8" rx="1.5" />
                <path d="M10.5 3.5v-.5A1.5 1.5 0 0 0 9 1.5H4A1.5 1.5 0 0 0 2.5 3v5A1.5 1.5 0 0 0 4 9.5h.5" />
            </svg>
            <svg
                className="copied-icon"
                aria-hidden="true"
                viewBox="0 0 16 16"
                fill="none"
                stroke="currentColor"
                strokeWidth="1.8"
            >
                <path d="m3.5 8.5 3 3 6-7" strokeLinecap="round" strokeLinejoin="round" />
            </svg>
            <span className="copy-status" aria-live="polite">
                {copied ? 'Copied' : ''}
            </span>
        </button>
    );
}
