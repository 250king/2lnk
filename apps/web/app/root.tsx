import { Toast } from '@heroui/react';
import { ThemeProvider } from '@wrksz/themes';
import type { ReactNode } from 'react';
import {
    isRouteErrorResponse,
    Links,
    Meta,
    Outlet,
    Scripts,
    ScrollRestoration,
} from 'react-router';
import type { Route } from './+types/root';
import { Footer } from '~/components/Footer';
import { MessageCard } from '~/components/MessageCard';
import { PageLayout } from '~/components/PageLayout';
import { env } from '~/lib/env.server';
import { warmupGeoip } from '~/lib/geoip.server';
import { NO_STORE_HEADERS } from '~/lib/headers';
import './globals.css';

export const links: Route.LinksFunction = () => [{ rel: 'icon', href: '/favicon.ico' }];

export const meta: Route.MetaFunction = () => [
    { title: 'Kipfel Link Shorter' },
    { name: 'description', content: '个人自建短链平台' },
];

export function headers() {
    return NO_STORE_HEADERS;
}

export async function loader() {
    warmupGeoip();
    return {
        recordNum: env.RECORD_NUM || null,
    };
}

export function Layout({ children }: { children: ReactNode }) {
    return (
        <html lang="zh" suppressHydrationWarning>
            <head>
                <meta charSet="utf-8" />
                <meta name="viewport" content="width=device-width, initial-scale=1" />
                <Meta />
                <Links />
            </head>
            <body className="bg-background text-foreground">
                <ThemeProvider>
                    <Toast.Provider />
                    {children}
                </ThemeProvider>
                <ScrollRestoration />
                <Scripts />
            </body>
        </html>
    );
}

export default function App() {
    return <Outlet />;
}

export function ErrorBoundary({ error }: Route.ErrorBoundaryProps) {
    let title = '出错了';
    let description = '发生未知错误，请稍后再试。';

    if (isRouteErrorResponse(error)) {
        if (error.status === 404) {
            title = '该链接不存在';
            description = '请确保该链接输入无误。';
        } else {
            title = `${error.status} ${error.statusText || '出错了'}`;
            description = typeof error.data === 'string' ? error.data : description;
        }
    } else if (error instanceof Error) {
        description = error.message;
    }

    return (
        <PageLayout>
            <div className="absolute inset-0 flex flex-col items-center justify-center gap-6">
                <MessageCard title={title} description={description} />
                <Footer />
            </div>
        </PageLayout>
    );
}
