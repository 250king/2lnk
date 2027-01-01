import fs from 'node:fs';
import fsp from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import { Readable } from 'node:stream';
import { pipeline } from 'node:stream/promises';
import type { ReadableStream as WebReadableStream } from 'node:stream/web';
import maxmind, { type CityResponse, type Reader } from 'maxmind';
import { env } from '~/lib/env.server';

export type GeoResult = {
    country: string | null;
    city: string | null;
};

const EMPTY_GEO: GeoResult = { country: null, city: null };

const DB_FILENAMES = ['GeoLite2-City.mmdb', 'GeoLite2-Country.mmdb', 'Country.mmdb'];

const DOWNLOAD_TARGETS = [
    {
        filename: 'GeoLite2-City.mmdb',
        kind: 'city',
        urls: [
            'https://github.com/P3TERX/GeoLite.mmdb/raw/download/GeoLite2-City.mmdb',
            'https://raw.githubusercontent.com/P3TERX/GeoLite.mmdb/download/GeoLite2-City.mmdb',
        ],
    },
    {
        filename: 'GeoLite2-Country.mmdb',
        kind: 'country',
        urls: [
            'https://cdn.jsdelivr.net/gh/P3TERX/GeoLite.mmdb@download/GeoLite2-Country.mmdb',
            'https://fastly.jsdelivr.net/gh/P3TERX/GeoLite.mmdb@download/GeoLite2-Country.mmdb',
            'https://github.com/P3TERX/GeoLite.mmdb/raw/download/GeoLite2-Country.mmdb',
            'https://raw.githubusercontent.com/P3TERX/GeoLite.mmdb/download/GeoLite2-Country.mmdb',
        ],
    },
] as const;

const DOWNLOAD_TIMEOUT_MS = 5 * 60 * 1000;
const RETRY_COOLDOWN_MS = 10 * 60 * 1000;
const STALE_AFTER_MS = 24 * 60 * 60 * 1000;
const MIN_DB_BYTES = 512 * 1024;
const DEFAULT_UPDATE_HOUR = 4;
const MAXMIND_METADATA_MARKER = Buffer.concat([Buffer.from([0xab, 0xcd, 0xef]), Buffer.from('MaxMind.com')]);

let readerPromise: Promise<Reader<CityResponse> | null> | null = null;
let readerPath: string | null = null;
let downloadPromise: Promise<boolean> | null = null;
let lastDownloadFailedAt = 0;
let bootstrapped = false;

type SchedulerState = {
    started: boolean;
    timer: NodeJS.Timeout | null;
};

const globalForGeoip = globalThis as typeof globalThis & {
    __2lnkGeoipScheduler?: SchedulerState;
};

function isWritableDirectory(dir: string): boolean {
    try {
        if (!fs.statSync(dir).isDirectory()) {
            return false;
        }
        fs.accessSync(dir, fs.constants.W_OK);
        return true;
    } catch {
        return false;
    }
}

function dedupePaths(paths: string[]): string[] {
    return [...new Set(paths)];
}

function configuredDbPaths(): string[] {
    const configured = env.GEOIP_DB_PATH?.trim();
    if (!configured) {
        return [];
    }
    if (path.isAbsolute(configured)) {
        return [configured];
    }
    return dedupePaths([
        path.resolve(process.cwd(), configured),
        path.resolve(process.cwd(), '../..', configured),
    ]);
}

function resolveManagedDir(): string {
    const configured = env.GEOIP_CACHE_DIR?.trim();
    if (configured) {
        return path.isAbsolute(configured) ? configured : path.resolve(process.cwd(), configured);
    }

    const repoDataDir = path.resolve(process.cwd(), '../..', 'data');
    const cwdDataDir = path.resolve(process.cwd(), 'data');
    for (const dir of [repoDataDir, cwdDataDir, '/app/.cache/geoip', '/app/data']) {
        if (isWritableDirectory(dir)) {
            return dir;
        }
    }
    return path.join(os.tmpdir(), '2lnk-geoip');
}

function legacyDataDirs(): string[] {
    return dedupePaths([
        path.resolve(process.cwd(), '../..', 'data'),
        path.resolve(process.cwd(), 'data'),
        '/app/data',
    ]);
}

function findDatabasePath(): string | null {
    const configured = configuredDbPaths();
    if (env.GEOIP_DB_PATH?.trim()) {
        return configured.find((candidate) => fs.existsSync(candidate)) ?? null;
    }

    const managedDir = resolveManagedDir();
    for (const dir of dedupePaths([managedDir, ...legacyDataDirs()])) {
        for (const filename of DB_FILENAMES) {
            const candidate = path.join(dir, filename);
            if (fs.existsSync(candidate)) {
                return candidate;
            }
        }
    }
    return null;
}

async function getReader(): Promise<Reader<CityResponse> | null> {
    const dbPath = findDatabasePath();
    if (!dbPath) {
        if (!env.GEOIP_DB_PATH?.trim()) {
            void refreshManagedDatabase('missing');
        }
        return null;
    }

    if (readerPromise && readerPath === dbPath) {
        return readerPromise;
    }

    readerPath = dbPath;
    const loading = maxmind
        .open<CityResponse>(dbPath)
        .then((reader) => {
            console.info(`[geoip] loaded database: ${dbPath}`);
            return reader;
        })
        .catch((error: unknown) => {
            console.error(`[geoip] failed to load database ${dbPath}:`, error);
            return null;
        });
    readerPromise = loading;

    const reader = await loading;
    if (!reader && readerPromise === loading) {
        readerPromise = null;
        readerPath = null;
    }
    return reader;
}

async function validateDatabaseFile(filePath: string): Promise<void> {
    const stat = await fsp.stat(filePath);
    const tailLength = Math.min(stat.size, 128 * 1024);
    const handle = await fsp.open(filePath, 'r');
    try {
        const buffer = Buffer.alloc(tailLength);
        await handle.read(buffer, 0, tailLength, stat.size - tailLength);
        if (!buffer.includes(MAXMIND_METADATA_MARKER)) {
            throw new Error('invalid mmdb file: metadata marker not found');
        }
    } finally {
        await handle.close();
    }

    try {
        await maxmind.open<CityResponse>(filePath);
    } catch (error) {
        throw new Error(
            `invalid mmdb file: ${error instanceof Error ? error.message : String(error)}`,
        );
    }
}

async function downloadFile(url: string, destination: string): Promise<void> {
    const tempPath = `${destination}.${process.pid}.${Date.now()}.tmp`;
    const controller = new AbortController();
    const timeout = setTimeout(() => controller.abort(), DOWNLOAD_TIMEOUT_MS);

    try {
        const response = await fetch(url, {
            redirect: 'follow',
            signal: controller.signal,
            headers: { 'user-agent': '2lnk-geoip-updater/1.0' },
        });
        if (!response.ok || !response.body) {
            throw new Error(`HTTP ${response.status}`);
        }

        const expectedLength = Number(response.headers.get('content-length') ?? '0');
        const encoding = response.headers.get('content-encoding');
        const stream = Readable.fromWeb(
            response.body as unknown as WebReadableStream<Uint8Array>,
        );
        await pipeline(stream, fs.createWriteStream(tempPath));

        const stat = await fsp.stat(tempPath);
        if (stat.size < MIN_DB_BYTES) {
            throw new Error(`file too small: ${stat.size} bytes`);
        }
        if (
            expectedLength > 0 &&
            (!encoding || encoding === 'identity') &&
            stat.size !== expectedLength
        ) {
            throw new Error(`incomplete download: expected ${expectedLength}, got ${stat.size}`);
        }

        await validateDatabaseFile(tempPath);
        await fsp.rename(tempPath, destination);
    } catch (error) {
        await fsp.rm(tempPath, { force: true }).catch(() => undefined);
        if (controller.signal.aborted) {
            throw new Error('download timeout');
        }
        throw error;
    } finally {
        clearTimeout(timeout);
    }
}

function refreshManagedDatabase(reason: string, force = false): Promise<boolean> {
    if (downloadPromise) {
        return downloadPromise;
    }
    if (!force && lastDownloadFailedAt && Date.now() - lastDownloadFailedAt < RETRY_COOLDOWN_MS) {
        return Promise.resolve(false);
    }

    downloadPromise = (async () => {
        try {
            const dir = resolveManagedDir();
            await fsp.mkdir(dir, { recursive: true });

            const existing = findDatabasePath();
            const existingIsCity = existing ? /City\.mmdb$/i.test(path.basename(existing)) : false;
            const targets = existingIsCity
                ? DOWNLOAD_TARGETS.filter((target) => target.kind === 'city')
                : DOWNLOAD_TARGETS;

            for (const target of targets) {
                const destination = path.join(dir, target.filename);
                for (const url of target.urls) {
                    try {
                        await downloadFile(url, destination);
                        if (target.kind === 'city') {
                            await fsp
                                .rm(path.join(dir, 'GeoLite2-Country.mmdb'), { force: true })
                                .catch(() => undefined);
                        }
                        lastDownloadFailedAt = 0;
                        console.info(`[geoip] database updated (${reason}): ${destination}`);
                        readerPromise = null;
                        readerPath = null;
                        void getReader();
                        return true;
                    } catch (error) {
                        console.warn(
                            `[geoip] download failed (${reason}) from ${url}: ${
                                error instanceof Error ? error.message : String(error)
                            }`,
                        );
                    }
                }
            }

            lastDownloadFailedAt = Date.now();
            console.error(`[geoip] all download sources failed (${reason})`);
            return false;
        } catch (error) {
            lastDownloadFailedAt = Date.now();
            console.error(`[geoip] update failed (${reason}):`, error);
            return false;
        } finally {
            downloadPromise = null;
        }
    })();

    return downloadPromise;
}

function getUpdateHour(): number {
    const raw = env.GEOIP_UPDATE_HOUR?.trim();
    if (!raw) {
        return DEFAULT_UPDATE_HOUR;
    }
    const hour = Number(raw);
    if (!Number.isInteger(hour) || hour < 0 || hour > 23) {
        console.warn(
            `[geoip] invalid GEOIP_UPDATE_HOUR="${raw}", using ${DEFAULT_UPDATE_HOUR}`,
        );
        return DEFAULT_UPDATE_HOUR;
    }
    return hour;
}

function scheduleDailyUpdate(): void {
    const state = (globalForGeoip.__2lnkGeoipScheduler ??= { started: false, timer: null });
    if (state.started) {
        return;
    }
    state.started = true;
    const hour = getUpdateHour();

    const scheduleNext = () => {
        const now = new Date();
        const next = new Date(now);
        next.setHours(hour, 0, 0, 0);
        if (next.getTime() <= now.getTime()) {
            next.setDate(next.getDate() + 1);
        }
        const delay = next.getTime() - now.getTime();
        console.info(`[geoip] next database update scheduled at ${next.toString()}`);
        state.timer = setTimeout(() => {
            void (async () => {
                try {
                    await refreshManagedDatabase('scheduled', true);
                } catch (error) {
                    console.error('[geoip] scheduled update failed:', error);
                } finally {
                    scheduleNext();
                }
            })();
        }, delay);
        state.timer.unref?.();
    };

    scheduleNext();
}

async function bootstrapGeoip(): Promise<void> {
    if (env.GEOIP_DB_PATH?.trim()) {
        const dbPath = findDatabasePath();
        if (dbPath) {
            await getReader();
        } else {
            console.warn('[geoip] GEOIP_DB_PATH is set but file not found; GeoIP is disabled');
        }
        return;
    }

    try {
        const existing = findDatabasePath();
        if (existing) {
            await getReader();
            const stat = await fsp.stat(existing).catch(() => null);
            if (stat && Date.now() - stat.mtimeMs > STALE_AFTER_MS) {
                void refreshManagedDatabase('stale', true);
            }
        } else {
            void refreshManagedDatabase('startup', true);
        }
    } catch (error) {
        console.error('[geoip] bootstrap failed:', error);
    } finally {
        scheduleDailyUpdate();
    }
}

export function warmupGeoip(): void {
    if (bootstrapped) {
        return;
    }
    bootstrapped = true;
    void bootstrapGeoip();
}

export async function lookupGeo(ip: string): Promise<GeoResult> {
    if (!ip || !maxmind.validate(ip)) {
        return EMPTY_GEO;
    }

    const reader = await getReader();
    if (!reader) {
        return EMPTY_GEO;
    }

    try {
        const result = reader.get(ip);
        if (!result) {
            return EMPTY_GEO;
        }
        const country = result.country?.iso_code ?? result.registered_country?.iso_code ?? null;
        const city = result.city?.names?.['zh-CN'] ?? result.city?.names?.en ?? null;
        return { country, city };
    } catch (error) {
        console.error('[geoip] lookup failed:', error);
        return EMPTY_GEO;
    }
}
