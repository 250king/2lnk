import { PasswordForm } from '@/component/password';
import prisma from '@/util/database';
import { env } from '@/util/env';
import { Button, Card } from '@heroui/react';
import { Metadata } from 'next';
import Link from 'next/link';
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
            <Card className="w-full max-w-sm shadow-lg">
                <Card.Header className="flex flex-col gap-1">
                    <h1 className="text-lg font-bold">该链接已过期</h1>
                </Card.Header>
                <Card.Content>
                    <p className="text-muted text-sm leading-relaxed">请联系管理员获取更多信息，或返回至官网。</p>
                </Card.Content>
                <Card.Footer className="justify-end">
                    <Link href="https://250king.top">
                        <Button size="sm" variant="tertiary">
                            前往官网
                        </Button>
                    </Link>
                </Card.Footer>
            </Card>
        );
    }
    if (!link.password) {
        return redirect(link.url);
    }
    return <PasswordForm captchaKey={env.RECAPTCHA_KEY} slug={slug} />;
};

export default Page;
