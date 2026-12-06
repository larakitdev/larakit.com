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
    const cells = editor.querySelectorAll('.hl-lntd');
    const pre = cells.length > 1 ? cells[cells.length - 1].querySelector('pre') : editor.querySelector('pre');
    const code = (pre?.textContent ?? '').replace(/\n$/, '');
    const lang = editor.getAttribute('data-lang') ?? '';
    if (['bash', 'sh', 'shell', 'console'].includes(lang)) {
        return code.replace(/^\$ /gm, '');
    }
    return code;
}
