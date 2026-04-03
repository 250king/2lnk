import { BaseProvider } from '@/component/provider';
import '@/style/globals.css';
import React from 'react';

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
