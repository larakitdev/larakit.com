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
            onClick={() => void copyText(text.replace(/^\n+|\n+$/g, '')).then(() => setCopied(true))}
            className={`copy-code copy-code-dark ${copied ? 'is-copied' : ''} ${className}`}
        >
            <span aria-live="polite">{copied ? 'Copied' : 'Copy'}</span>
        </button>
    );
}
