import { Footer } from '@/component/footer';
import { Layout } from '@/component/layout';
import { PasswordForm } from '@/component/password';
import prisma from '@/util/database';
import { env } from '@/util/env';
import { Card } from '@heroui/react';
import { Metadata } from 'next';
import { notFound, redirect } from 'next/navigation';
import React from 'react';

export const generateMetadata = async ({
    params,
}: {
    params: Promise<{
        slug: string;
    }>;
}): Promise<Metadata> => {
    const slug = (await params).slug;
    const link = await prisma.link.findUnique({
        where: { slug },
    });
    if (!link) {
        return {
            title: '2lnk Platform · 该链接不存在',
        };
    }
    if (link.expiresAt && link.expiresAt < new Date()) {
        return {
            title: '2lnk Platform · 该链接已过期',
        };
    }
    if (!link.password) {
        return {};
    }
    return {
        title: '2lnk Platform · 该链接受到密码保护',
    };
};

const Page = async ({
    params,
}: {
    params: Promise<{
        slug: string;
    }>;
}) => {
    const slug = (await params).slug;
    const link = await prisma.link.findUnique({
        where: { slug },
    });
    if (!link) {
        return notFound();
    }
    if (link.expiresAt && link.expiresAt < new Date()) {
        return (
            <Layout>
                <div className="absolute inset-0 flex flex-col items-center justify-center gap-6">
                    <Card className="w-full max-w-sm shadow-lg">
                        <Card.Header className="flex flex-col gap-1">
                            <h1 className="text-lg text-center">该链接已过期</h1>
                        </Card.Header>
                        <Card.Content>
                            <p className="text-muted text-sm leading-relaxed">请联系管理员获取更多信息。</p>
                        </Card.Content>
                    </Card>
                    <Footer />
                </div>
            </Layout>
        );
    }
    if (!link.password) {
        return redirect(link.url);
    }
    return (
        <Layout>
            <div className="absolute inset-0 flex flex-col items-center justify-center gap-6">
                <PasswordForm captchaKey={env.RECAPTCHA_KEY} slug={slug} />
                <Footer />
            </div>
        </Layout>
    );
};

export default Page;
