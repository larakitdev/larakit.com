export type PluginCard = {
    slug: string;
    name: string;
    summary: string;
    author: string;
    brings: string;
    version: string;
    aiReady: boolean;
    languages: string[];
};

export type SharedProps = {
    name: string;
    version: string;
    status: string | null;
    notice: { text: string; url: string };
    footer: { title: string; href: string }[];
    user: { name: string; login: string; avatar: string | null; isAdmin: boolean } | null;
};
