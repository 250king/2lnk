import { Layout } from '@/component/layout';
import React from 'react';
import { Footer } from '@/component/footer';

const Page = () => {
    return (
        <Layout>
            <div className="absolute inset-0 flex flex-col items-center justify-center gap-6">
                <div className="text-[#9ead68] font-bold text-6xl">Kipf.cc</div>
                <Footer/>
            </div>
            <img
                alt="logo"
                className="pointer-events-none absolute bottom-0 left-1/2 w-full max-w-xl -translate-x-1/2"
                src="https://static.250king.top/image/2026/07/os8ulwfk.png"
            />
        </Layout>
    );
};

export default Page;
