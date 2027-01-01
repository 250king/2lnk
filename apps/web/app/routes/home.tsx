import type { Route } from './+types/home';
import { Footer } from '~/components/Footer';
import { PageLayout } from '~/components/PageLayout';
import { NO_STORE_HEADERS } from '~/lib/headers';

export function meta(): Route.MetaDescriptors {
    return [
        { title: 'Kipfel Link Shorter' },
        { name: 'description', content: '个人自建短链平台' },
    ];
}

export function headers() {
    return NO_STORE_HEADERS;
}

export default function Home() {
    return (
        <PageLayout>
            <div className="absolute inset-0 flex flex-col items-center justify-center gap-6">
                <div className="text-6xl font-bold text-[#9ead68]">Kipf.cc</div>
                <Footer />
            </div>
            <img
                alt="logo"
                className="pointer-events-none absolute bottom-0 left-1/2 w-full max-w-xl -translate-x-1/2"
                src="https://static.250king.top/image/2026/07/os8ulwfk.png"
            />
        </PageLayout>
    );
}
