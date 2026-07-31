import Layout from '@/app/layout';
import { Footer } from '@/component/footer';
import { Card } from '@heroui/react';
import React from 'react';

const Page = () => {
    return (
        <Layout>
            <div className="absolute inset-0 flex flex-col items-center justify-center gap-6">
                <Card className="w-full max-w-sm shadow-lg">
                    <Card.Header className="flex flex-col gap-1">
                        <h1 className="text-lg text-center">该链接不存在</h1>
                    </Card.Header>
                    <Card.Content>
                        <p className="text-muted text-sm leading-relaxed">请确保该链接输入无误。</p>
                    </Card.Content>
                </Card>
                <Footer />
            </div>
        </Layout>
    );
};

export default Page;
