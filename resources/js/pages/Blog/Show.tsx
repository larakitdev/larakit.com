import { Head, Link } from '@inertiajs/react';
import Layout from '../../components/Layout';
import { longDate, type PostCard } from './Index';

export default function Show({ post, html }: { post: PostCard; html: string }) {
    return (
        <Layout>
            <Head title={post.title}>{post.excerpt && <meta name="description" content={post.excerpt} />}</Head>
            <main className="mx-auto max-w-[760px] px-8 pt-16 pb-24">
                <Link href="/blog" className="font-mono text-sm text-[#5b6b63] hover:text-ink">
                    ← Blog
                </Link>
                <h1 className="mt-6 mb-3 text-[44px] leading-[1.1] font-semibold tracking-[-0.02em]">{post.title}</h1>
                <time dateTime={post.publishedAt} className="font-mono text-sm text-[#5b6b63]">
                    {longDate(post.publishedAt)}
                </time>
                <article className="readme mt-10" dangerouslySetInnerHTML={{ __html: html }} />
            </main>
        </Layout>
    );
}
