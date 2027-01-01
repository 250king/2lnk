import path from 'node:path';
import { config as loadEnv } from 'dotenv';
import { z } from 'zod/v4';

// 本地开发统一从仓库根目录 .env 读取（在 apps/web 下运行时向上查找）。
for (const envPath of [
    path.resolve(process.cwd(), '.env'),
    path.resolve(process.cwd(), '../../.env'),
    path.resolve(process.cwd(), '../.env'),
]) {
    loadEnv({ path: envPath, quiet: true });
}

export const envSchema = z.object({
    DATABASE_URL: z.string().url(),
    RECORD_NUM: z.string().optional(),
    RECAPTCHA_KEY: z.string(),
    RECAPTCHA_SECRET: z.string(),
    GEOIP_DB_PATH: z.string().optional(),
    GEOIP_CACHE_DIR: z.string().optional(),
    GEOIP_UPDATE_HOUR: z.string().optional(),
});

const parsed = envSchema.safeParse(process.env);

if (!parsed.success) {
    console.error('Invalid environment variables:\n', z.prettifyError(parsed.error));
    if (process.env.SKIP_ENV_VALIDATION) {
        console.warn('Skipping env validation for build process.');
    } else {
        throw new Error('Invalid environment variables');
    }
}

export const env = (parsed.success ? parsed.data : process.env) as z.infer<typeof envSchema>;
