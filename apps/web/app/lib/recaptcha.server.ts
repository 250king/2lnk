import { env } from '~/lib/env.server';

type RecaptchaResponse = {
    success?: boolean;
    score?: number;
    action?: string;
};

export async function verifyRecaptcha(token: string): Promise<boolean> {
    const response = await fetch('https://www.google.com/recaptcha/api/siteverify', {
        method: 'POST',
        body: new URLSearchParams({
            secret: env.RECAPTCHA_SECRET,
            response: token,
        }),
        signal: AbortSignal.timeout(8000),
    });
    if (!response.ok) {
        return false;
    }
    const data = (await response.json()) as RecaptchaResponse;
    if (!data.success) {
        return false;
    }
    if (typeof data.score === 'number' && data.score < 0.5) {
        return false;
    }
    if (data.action && data.action !== 'password_protect') {
        return false;
    }
    return true;
}
