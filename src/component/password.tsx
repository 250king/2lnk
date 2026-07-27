'use client';
import { verifyPassword } from '@/action/password';
import { Button, Card, Input, Label, Spinner, TextField, toast } from '@heroui/react';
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
            toast.danger('错误', {
                description: '无法执行reCAPTCHA，请稍后再试或刷新页面。',
            });
            setLoading(false);
            return;
        }
        const token = await executeRecaptcha('password_protect');
        if (!token) {
            toast.danger('错误', {
                description: '无法执行reCAPTCHA，请稍后再试或刷新页面。',
            });
            setLoading(false);
            return;
        }
        const res = await verifyPassword(slug, password, token);
        if (res.url) {
            router.replace(res.url);
        } else {
            toast.danger('错误', {
                description: res.message || '发生未知错误，请稍后再试。',
            });
        }
        setLoading(false);
    };

    return (
        <Card className="w-full max-w-sm shadow-lg">
            <form onSubmit={onSubmit}>
                <Card.Header className="flex flex-col gap-1">
                    <Card.Title className="text-lg">该链接受到密码保护</Card.Title>
                </Card.Header>
                <Card.Content>
                    <TextField fullWidth className="mt-4" isDisabled={loading} isRequired name="password" type="password">
                        <Label>密码</Label>
                        <Input fullWidth />
                    </TextField>
                </Card.Content>
                <Card.Footer className="justify-end">
                    <Button
                        size="sm"
                        variant="tertiary"
                        type="submit"
                        isDisabled={loading}
                        isPending={loading}
                    >
                        {({ isPending }) => (
                            <>
                                {isPending && <Spinner color="current" size="sm" />}
                                继续
                            </>
                        )}
                    </Button>
                </Card.Footer>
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
