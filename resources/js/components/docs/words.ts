export type Locale = 'en' | 'tr';

export const localeNames: Record<Locale, string> = { en: 'English', tr: 'Türkçe' };

/** The words of the docs pages around the docs themselves. */
export const words = {
    en: {
        docs: 'Documentation',
        onThisPage: 'On this page',
        language: 'Programming language',
        docsLanguage: 'Docs language',
        version: 'Version',
        menu: 'Menu',
        closeMenu: 'Close the menu',
        subPages: 'sub-pages',
        nextRelease: 'These are the docs of the next release. Pick a version above for what is out today.',
        notTranslated: '',
        edit: 'Edit this page on GitHub',
        view: 'View this page on GitHub',
        search: 'Search',
        searchDocs: 'Search the docs',
        searchLabel: 'Search the Larakit docs',
        searching: 'Loading the index…',
        searchFailed: 'The search index could not be loaded.',
        noResults: 'Nothing found for',
        typeToSearch: 'Type to search page titles, headings and text.',
        toSelect: 'to select',
        toOpen: 'to open',
        toClose: 'to close',
        results: (n: number) => (n === 1 ? '1 result' : `${n} results`),
    },
    tr: {
        docs: 'Belgeler',
        onThisPage: 'Bu sayfada',
        language: 'Programlama dili',
        docsLanguage: 'Belge dili',
        version: 'Sürüm',
        menu: 'Menü',
        closeMenu: 'Menüyü kapat',
        subPages: 'alt sayfalar',
        nextRelease: 'Bunlar bir sonraki sürümün belgeleri. Bugün yayında olan için yukarıdan bir sürüm seçin.',
        notTranslated: 'Bu sayfa henüz Türkçeye çevrilmedi; İngilizcesini okuyorsunuz.',
        edit: "Bu sayfayı GitHub'da düzenle",
        view: "Bu sayfayı GitHub'da gör",
        search: 'Ara',
        searchDocs: 'Belgelerde ara',
        searchLabel: 'Larakit belgelerinde ara',
        searching: 'Dizin yükleniyor…',
        searchFailed: 'Arama dizini yüklenemedi.',
        noResults: 'Sonuç yok:',
        typeToSearch: 'Sayfa başlıklarında, başlıklarda ve metinde aramak için yazın.',
        toSelect: 'seç',
        toOpen: 'aç',
        toClose: 'kapat',
        results: (n: number) => `${n} sonuç`,
    },
} satisfies Record<Locale, Record<string, unknown>>;

/** The address of a docs page: /docs/0.5/go/resources/tables, or /tr/docs/... in Turkish. */
export function address(locale: Locale, edition: string, lang: string, page: string) {
    return `${locale === 'en' ? '' : `/${locale}`}/docs/${edition}/${lang}${page ? `/${page}` : ''}`;
}
