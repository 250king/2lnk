import { createRequire } from 'node:module';
import path from 'node:path';
import { pathToFileURL } from 'node:url';
import { config as loadEnv } from 'dotenv';
import { initializeGeoipAtStartup } from './geoip.mjs';

// Match @react-router/serve's bin.js: load React in production mode unless set otherwise.
process.env.NODE_ENV = process.env.NODE_ENV ?? 'production';

for (const envPath of [
    path.resolve(process.cwd(), '.env'),
    path.resolve(process.cwd(), '../../.env'),
    path.resolve(process.cwd(), '../.env'),
]) {
    loadEnv({ path: envPath, quiet: true });
}

try {
    await initializeGeoipAtStartup();
} catch (error) {
    console.error('[geoip] startup initialization failed:', error);
}

const require = createRequire(import.meta.url);
const serveDir = path.dirname(require.resolve('@react-router/serve/package.json'));
await import(pathToFileURL(path.join(serveDir, 'dist', 'cli.js')).href);
