import { Head } from '@inertiajs/react';
import Layout from '../components/Layout';

export default function Page({ title, html }: { title: string; html: string }) {
    return (
        <Layout>
            <Head title={title} />
            <main className="mx-auto max-w-[760px] px-8 pt-16 pb-24">
                <h1 className="m-0 text-[44px] leading-[1.1] font-semibold tracking-[-0.02em]">{title}</h1>
                <article className="readme mt-10" dangerouslySetInnerHTML={{ __html: html }} />
            </main>
        </Layout>
    );
}
