'use client';
import { Footer } from '@/component/footer';
import { HeroUIProvider, ToastProvider } from '@heroui/react';
import { ThemeProvider } from 'next-themes';
import React from 'react';

export const BaseProvider = ({ children }: React.PropsWithChildren) => {
    return (
        <ThemeProvider attribute="class">
            <HeroUIProvider>
                <ToastProvider />
                <div className="min-h-screen flex flex-col items-center justify-center gap-8 p-4 bg-gray-50/50 dark:bg-background">
                    {children}
                    <Footer />
                </div>
            </HeroUIProvider>
        </ThemeProvider>
    );
};
