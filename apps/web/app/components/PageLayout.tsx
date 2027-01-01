import type { PropsWithChildren } from 'react';

export function PageLayout({ children }: PropsWithChildren) {
    return (
        <div className="relative flex min-h-screen items-center justify-center overflow-hidden p-4">
            {children}
        </div>
    );
}
