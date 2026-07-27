'use client';
import { Toast } from '@heroui/react';
import { ThemeProvider } from '@wrksz/themes';
import React from 'react';

export const BaseProvider = ({ children }: React.PropsWithChildren) => {
    return (
        <ThemeProvider attribute="class">
            <Toast.Provider />
            {children}
        </ThemeProvider>
    );
};
