'use client';
import { verifyPassword } from '@/action/password';
import { Button } from '@heroui/button';
import { Card, CardBody, CardFooter, CardHeader } from '@heroui/card';
import { Input } from '@heroui/input';
import { addToast } from '@heroui/toast';
import { ReCaptchaProvider, useGoogleReCaptcha } from '@wojtekmaj/react-recaptcha-v3';
import { useRouter } from 'next/navigation';
import React from 'react';

const Component = ({ slug }: { slug: string }) => {
    const [loading, setLoading] = React.useState(false);
    const { executeRecaptcha } = useGoogleReCaptcha();
    const router = useRouter();
    const onSubmit = async (e: React.SubmitEvent<HTMLFormElement>) => {
        e.preventDefault();
        if (loading) {
            return;
        }
        const form = e.target;
        const data = new FormData(form);
        const password = btoa(data.get('password') as string);
        setLoading(true);
        if (!executeRecaptcha) {
            addToast({
                title: '错误',
                description: '无法执行reCAPTCHA，请稍后再试或刷新页面。',
                color: 'danger',
            });
            setLoading(false);
            return;
        }
        const token = await executeRecaptcha('password_protect');
        if (!token) {
            addToast({
                title: '错误',
                description: '无法执行reCAPTCHA，请稍后再试或刷新页面。',
                color: 'danger',
            });
            setLoading(false);
            return;
        }
        const res = await verifyPassword(slug, password, token);
        if (res.url) {
            router.replace(res.url);
        } else {
            addToast({
                title: '错误',
                description: res.message || '发生未知错误，请稍后再试。',
                color: 'danger',
            });
        }
        setLoading(false);
    };

    return (
        <Card className="w-full max-w-sm shadow-lg">
            <form onSubmit={onSubmit}>
                <CardHeader className="flex flex-col gap-1">
                    <h1 className="text-lg font-bold">该链接受到密码保护</h1>
                </CardHeader>
                <CardBody>
                    <Input label="密码" name="password" type="password" className="mt-4" disabled={loading} required />
                </CardBody>
                <CardFooter className="justify-end">
                    <Button
                        color="primary"
                        size="sm"
                        variant="flat"
                        type="submit"
                        isLoading={loading}
                        disabled={loading}
                    >
                        继续
                    </Button>
                </CardFooter>
            </form>
        </Card>
    );
};

export const PasswordForm = ({ slug, captchaKey }: { slug: string; captchaKey: string }) => {
    return (
        <ReCaptchaProvider reCaptchaKey={captchaKey} useRecaptchaNet={true}>
            <Component slug={slug} />
        </ReCaptchaProvider>
    );
};
