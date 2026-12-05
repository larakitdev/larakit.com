import { Head, Link } from '@inertiajs/react';
import Layout from '../../components/Layout';

export type PostCard = { slug: string; title: string; excerpt: string; publishedAt: string };

export const longDate = (iso: string) =>
    new Date(iso).toLocaleDateString('en-US', { year: 'numeric', month: 'long', day: 'numeric' });

export default function Index({ posts }: { posts: PostCard[] }) {
    return (
        <Layout>
            <Head title="Blog" />
            <section className="grid-paper border-b border-[#dfe6e2]">
                <div className="mx-auto flex max-w-[1280px] flex-col gap-4 px-8 pt-20 pb-10">
                    <h1 className="m-0 text-[56px] leading-none font-semibold tracking-[-0.03em]">Blog</h1>
                    <p className="m-0 max-w-[640px] text-[17px] leading-relaxed text-[#44544c]">
                        Releases, plans and how Larakit is made.
                    </p>
                </div>
            </section>
            <main className="mx-auto max-w-[1280px] px-8 py-12">
                {posts.map((post) => (
                    <Link
                        key={post.slug}
                        href={`/blog/${post.slug}`}
                        className="grid grid-cols-[160px_minmax(0,1fr)] gap-8 border-b border-[#dfe6e2] py-7 transition-colors hover:bg-[#f4fbf7] max-sm:grid-cols-1 max-sm:gap-2"
                    >
                        <time dateTime={post.publishedAt} className="pt-1 font-mono text-sm text-[#5b6b63]">
                            {longDate(post.publishedAt)}
                        </time>
                        <span className="flex max-w-[720px] flex-col gap-2">
                            <b className="text-2xl font-semibold tracking-[-0.01em]">{post.title}</b>
                            {post.excerpt && (
                                <span className="text-[16px] leading-relaxed text-[#44544c]">{post.excerpt}</span>
                            )}
                        </span>
                    </Link>
                ))}
                {posts.length === 0 && (
                    <p className="m-0 py-16 text-center text-[15px] text-[#5b6b63]">Nothing written yet.</p>
                )}
            </main>
        </Layout>
    );
}
