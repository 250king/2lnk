import { Button, Card, Form, Input, Label, Spinner, TextField, toast } from '@heroui/react';
import { ReCaptchaProvider, useGoogleReCaptcha } from '@wojtekmaj/react-recaptcha-v3';
import { useEffect } from 'react';
import { useNavigation, useSubmit } from 'react-router';

type ActionResult = { error?: string } | null | undefined;

const Component = ({ result }: { result?: ActionResult }) => {
    const { executeRecaptcha } = useGoogleReCaptcha();
    const navigation = useNavigation();
    const submit = useSubmit();
    const isPending = navigation.state !== 'idle';

    useEffect(() => {
        if (result?.error) {
            toast.danger('错误', {
                description: result.error || '发生未知错误，请稍后再试。',
            });
        }
    }, [result]);

    const onSubmit = async (event: React.FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        if (isPending) {
            return;
        }
        const formData = new FormData(event.currentTarget);
        const password = String(formData.get('password') ?? '');

        if (!executeRecaptcha) {
            toast.danger('错误', {
                description: '无法执行reCAPTCHA，请稍后再试或刷新页面。',
            });
            return;
        }

        try {
            const token = await executeRecaptcha('password_protect');
            if (!token) {
                toast.danger('错误', {
                    description: '无法执行reCAPTCHA，请稍后再试或刷新页面。',
                });
                return;
            }
            submit({ password, token }, { method: 'post' });
        } catch (error) {
            console.error(error);
            toast.danger('错误', {
                description: '无法执行reCAPTCHA，请稍后再试或刷新页面。',
            });
        }
    };

    return (
        <Card className="w-full max-w-sm shadow-lg">
            <Card.Header className="flex flex-col gap-1">
                <Card.Title className="text-center text-lg">该链接受到密码保护</Card.Title>
            </Card.Header>
            <Form onSubmit={onSubmit} className="flex flex-col gap-4">
                <Card.Content>
                    <TextField fullWidth isDisabled={isPending} isRequired variant="secondary" name="password" type="password">
                        <Label>密码</Label>
                        <Input fullWidth />
                    </TextField>
                </Card.Content>
                <Card.Footer className="justify-end">
                    <Button type="submit" isDisabled={isPending} isPending={isPending}>
                        {({ isPending: pending }) => (
                            <>
                                {pending && <Spinner color="current" size="sm" />}
                                继续
                            </>
                        )}
                    </Button>
                </Card.Footer>
            </Form>
        </Card>
    );
};

export function PasswordForm({ captchaKey, result }: { captchaKey: string; result?: ActionResult }) {
    return (
        <ReCaptchaProvider reCaptchaKey={captchaKey} useRecaptchaNet={true}>
            <Component result={result} />
        </ReCaptchaProvider>
    );
}
