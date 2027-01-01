import * as argon2 from 'argon2';
import { useEffect } from 'react';
import { data, redirect } from 'react-router';
import type { Route } from './+types/link';
import { Footer } from '~/components/Footer';
import { MessageCard } from '~/components/MessageCard';
import { PageLayout } from '~/components/PageLayout';
import { PasswordForm } from '~/components/PasswordForm';
import prisma from '~/lib/database.server';
import { env } from '~/lib/env.server';
import { NO_STORE_HEADERS } from '~/lib/headers';
import { verifyRecaptcha } from '~/lib/recaptcha.server';
import { recordVisit } from '~/lib/visit.server';

export function meta({ loaderData }: Route.MetaArgs): Route.MetaDescriptors {
    let title = 'Kipfel Link Shorter';
    if (loaderData?.state === 'not-found') {
        title = '2lnk Platform · 该链接不存在';
    } else if (loaderData?.state === 'expired') {
        title = '2lnk Platform · 该链接已过期';
    } else if (loaderData?.state === 'protected') {
        title = '2lnk Platform · 该链接受到密码保护';
    }
    return [
        { title },
        { name: 'description', content: '个人自建短链平台' },
    ];
}

export function headers() {
    return NO_STORE_HEADERS;
}

export async function loader({ params, request }: Route.LoaderArgs) {
    const slug = params.slug;
    const link = await prisma.link.findUnique({
        where: { slug },
    });

    if (!link) {
        return data({ state: 'not-found' as const }, { status: 404 });
    }

    if (link.expiresAt && link.expiresAt < new Date()) {
        return { state: 'expired' as const };
    }

    if (!link.password) {
        await recordVisit(link.id, request);
        return redirect(link.url, { headers: { ...NO_STORE_HEADERS } });
    }

    return {
        state: 'protected' as const,
        captchaKey: env.RECAPTCHA_KEY,
    };
}

export async function action({ params, request }: Route.ActionArgs) {
    const formData = await request.formData();
    const slug = params.slug;
    const password = String(formData.get('password') ?? '');
    const token = String(formData.get('token') ?? '');

    if (!slug || !password || !token) {
        return { error: '缺少必要参数' };
    }

    const link = await prisma.link.findUnique({
        where: { slug },
    });
    if (!link) {
        return { error: '链接不存在' };
    }
    if (!link.password) {
        return { error: '该链接不受密码保护' };
    }
    if (link.expiresAt && link.expiresAt < new Date()) {
        return { error: '该链接已过期' };
    }

    try {
        if (!(await verifyRecaptcha(token))) {
            return { error: 'reCAPTCHA验证失败，请稍后再试' };
        }
    } catch (error) {
        console.error('[recaptcha] 验证请求失败:', error);
        return { error: 'reCAPTCHA验证失败，请稍后再试' };
    }

    const passwordValid = await argon2.verify(link.password, password).catch(() => false);
    if (!passwordValid) {
        return { error: '密码错误' };
    }

    await recordVisit(link.id, request);
    return { url: link.url };
}

export default function LinkRoute({ loaderData, actionData }: Route.ComponentProps) {
    const redirectUrl = actionData && 'url' in actionData ? actionData.url : null;

    useEffect(() => {
        if (redirectUrl) {
            window.location.replace(redirectUrl);
        }
    }, [redirectUrl]);

    if (loaderData.state === 'not-found') {
        return (
            <PageLayout>
                <div className="absolute inset-0 flex flex-col items-center justify-center gap-6">
                    <MessageCard title="该链接不存在" description="请确保该链接输入无误。" />
                    <Footer />
                </div>
            </PageLayout>
        );
    }

    if (loaderData.state === 'expired') {
        return (
            <PageLayout>
                <div className="absolute inset-0 flex flex-col items-center justify-center gap-6">
                    <MessageCard title="该链接已过期" description="请联系管理员获取更多信息。" />
                    <Footer />
                </div>
            </PageLayout>
        );
    }

    return (
        <PageLayout>
            <div className="absolute inset-0 flex flex-col items-center justify-center gap-6">
                <PasswordForm captchaKey={loaderData.captchaKey} result={actionData} />
                <Footer />
            </div>
        </PageLayout>
    );
}
