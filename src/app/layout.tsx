import '@/style/globals.css';
import { Toast } from '@heroui/react';
import { ThemeProvider } from '@wrksz/themes';
import { Metadata } from 'next';
import React from 'react';

export const metadata: Metadata = {
    title: 'Kipfel Link Shorter',
    description: '个人自建短链平台',
    icons: {
        icon: '/favicon.ico',
    },
};

const Layout = ({ children }: React.PropsWithChildren) => {
    return (
        <html lang="zh" suppressHydrationWarning>
            <body className="bg-background text-foreground">
                <ThemeProvider>
                    <Toast.Provider />
                    {children}
                </ThemeProvider>
            </body>
        </html>
    );
};

export default Layout;
