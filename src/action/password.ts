'use server';
import prisma from '@/util/database';
import { env } from '@/util/env';
import * as argon2 from 'argon2';

export const verifyPassword = async (slug: string, password: string, token: string) => {
    const link = await prisma.link.findUnique({
        where: { slug },
    });
    if (!link) {
        return { message: '链接不存在' };
    }
    if (!link.password) {
        return { message: '该链接不受密码保护' };
    }
    if (!slug || !password || !token) {
        return { message: '缺少必要参数' };
    }
    const res = await fetch('https://www.google.com/recaptcha/api/siteverify', {
        method: 'POST',
        body: new URLSearchParams({
            secret: env.RECAPTCHA_SECRET,
            response: token,
        }),
    });
    const data = await res.json();
    if (!data.success || data.score < 0.5) {
        return { message: 'reCAPTCHA验证失败，请稍后再试' };
    }
    if (!(await argon2.verify(link.password, atob(password)))) {
        return { message: '密码错误' };
    }
    return {
        url: link.url,
    };
};
