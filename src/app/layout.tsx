import { BaseProvider } from '@/component/provider';
import '@/style/globals.css';
import React from 'react';
import { Metadata } from 'next';

export const metadata: Metadata = {
    title: 'Kipfel Link Shorter',
    description: '个人自建短链平台',
    icons: {
        icon: '/favicon.ico',
    }
};

const Layout = ({ children }: React.PropsWithChildren) => {
    return (
        <html lang="zh">
            <body>
                <BaseProvider>{children}</BaseProvider>
            </body>
        </html>
    );
};

export default Layout;
