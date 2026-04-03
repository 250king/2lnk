import 'dotenv/config';
import { z } from 'zod/v4';

export const envSchema = z.object({
    DATABASE_URL: z.string().url(),
    RECORD_NUM: z.string().optional(),
    RECAPTCHA_KEY: z.string(),
    RECAPTCHA_SECRET: z.string(),
});

const _env = envSchema.safeParse(process.env);

if (!_env.success) {
    console.error('Invalid environment variables:\n', z.prettifyError(_env.error));
    if (!!process.env.SKIP_ENV_VALIDATION) {
        console.warn('Skipping env validation for build process.');
        exports.env = process.env;
    } else {
        throw new Error('Invalid environment variables');
    }
} else {
    exports.env = _env.data;
}

export const env = (_env.success ? _env.data : process.env) as z.infer<typeof envSchema>;
