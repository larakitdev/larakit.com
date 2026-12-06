/** Puts text on the clipboard, also where the Clipboard API is missing (http). */
export async function copyText(text: string) {
    try {
        await navigator.clipboard.writeText(text);
        return;
    } catch {
        const area = document.createElement('textarea');
        area.value = text;
        area.setAttribute('readonly', '');
        area.style.position = 'fixed';
        area.style.opacity = '0';
        document.body.appendChild(area);
        area.select();
        document.execCommand('copy');
        area.remove();
    }
}

/** The code of a rendered docs code block, without line numbers or prompts. */
export function codeOf(editor: Element) {
    // A terminal block that runs npm holds the commands of each package manager: copy the one on show.
    const shown = editor.querySelector(`.pm-code[data-pm="${packageManager()}"]`) ?? editor;
    const cells = shown.querySelectorAll('.hl-lntd');
    const pre = cells.length > 1 ? cells[cells.length - 1].querySelector('pre') : shown.querySelector('pre');
    const code = (pre?.textContent ?? '').replace(/\n$/, '');
    const lang = editor.getAttribute('data-lang') ?? '';
    if (['bash', 'sh', 'shell', 'console'].includes(lang)) {
        return code.replace(/^\$ /gm, '');
    }
    return code;
}

/** The package managers a terminal block can show its commands for; npm is the default. */
export const packageManagers = ['npm', 'pnpm', 'bun'] as const;

/** The package manager the reader picked, kept in the browser. */
export function packageManager(): string {
    try {
        const picked = localStorage.getItem('larakit-docs-pm') ?? '';
        if ((packageManagers as readonly string[]).includes(picked)) return picked;
    } catch {
        // Storage may be off; npm it is.
    }
    return 'npm';
}

/** Shows every terminal block for this package manager, and remembers it. */
export function pickPackageManager(pm: string, remember = true) {
    document.documentElement.dataset.pm = pm;
    if (remember) {
        try {
            localStorage.setItem('larakit-docs-pm', pm);
        } catch {
            // Storage may be off; the pick lasts until the page is left.
        }
    }
    document.querySelectorAll<HTMLButtonElement>('.pm-tab').forEach((tab) => {
        tab.setAttribute('aria-pressed', String(tab.dataset.pm === pm));
    });
}
