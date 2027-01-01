import { data } from 'react-router';
import type { Route } from './+types/not-found';
import { Footer } from '~/components/Footer';
import { MessageCard } from '~/components/MessageCard';
import { PageLayout } from '~/components/PageLayout';
import { NO_STORE_HEADERS } from '~/lib/headers';

export function meta(): Route.MetaDescriptors {
    return [
        { title: '2lnk Platform · 该链接不存在' },
        { name: 'description', content: '个人自建短链平台' },
    ];
}

export function headers() {
    return NO_STORE_HEADERS;
}

export function loader() {
    return data({}, { status: 404 });
}

export default function NotFound() {
    return (
        <PageLayout>
            <div className="absolute inset-0 flex flex-col items-center justify-center gap-6">
                <MessageCard title="该链接不存在" description="请确保该链接输入无误。" />
                <Footer />
            </div>
        </PageLayout>
    );
}
