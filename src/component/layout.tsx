import React from 'react';

export const Layout = ({children}: React.PropsWithChildren) => {
    return (
        <div className="relative flex min-h-screen items-center justify-center overflow-hidden bg-gray-50/50 p-4">{children}</div>
    )
}
