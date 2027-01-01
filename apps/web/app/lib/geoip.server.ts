import fs from 'node:fs';
import path from 'node:path';
import maxmind, { type CityResponse, type Reader } from 'maxmind';
import { env } from '~/lib/env.server';

export type GeoResult = {
    country: string | null;
    city: string | null;
};

const EMPTY_GEO: GeoResult = { country: null, city: null };

let readerPromise: Promise<Reader<CityResponse> | null> | null = null;

function resolveDatabasePath(): string | null {
    const configured = env.GEOIP_DB_PATH?.trim();
    const candidates: string[] = [];

    if (configured) {
        if (path.isAbsolute(configured)) {
            candidates.push(configured);
        } else {
            // 相对路径同时兼容在 apps/web 或仓库根目录下运行
            candidates.push(path.resolve(process.cwd(), configured));
            candidates.push(path.resolve(process.cwd(), '../..', configured));
        }
    } else {
        for (const base of [process.cwd(), path.resolve(process.cwd(), '../..'), '/app']) {
            candidates.push(
                path.join(base, 'data', 'GeoLite2-City.mmdb'),
                path.join(base, 'data', 'GeoLite2-Country.mmdb'),
                path.join(base, 'data', 'Country.mmdb'),
            );
        }
    }

    return candidates.find((candidate) => fs.existsSync(candidate)) ?? null;
}

async function getReader(): Promise<Reader<CityResponse> | null> {
    if (!readerPromise) {
        readerPromise = (async () => {
            const dbPath = resolveDatabasePath();
            if (!dbPath) {
                console.warn('[geoip] 未找到 MaxMind mmdb 数据库，将跳过地理位置解析');
                return null;
            }
            try {
                return await maxmind.open<CityResponse>(dbPath);
            } catch (error) {
                console.error('[geoip] 加载 mmdb 数据库失败:', error);
                return null;
            }
        })();
    }
    return readerPromise;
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
        console.error('[geoip] 解析 IP 地理位置失败:', error);
        return EMPTY_GEO;
    }
}
