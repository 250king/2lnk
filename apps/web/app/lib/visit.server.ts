import prisma from '~/lib/database.server';
import { lookupGeo } from '~/lib/geoip.server';
import { parseUserAgent } from '~/lib/ua.server';

function normalizeIp(raw: string | null | undefined): string | null {
    if (!raw) {
        return null;
    }
    let ip = raw.trim();
    if (!ip) {
        return null;
    }
    if (ip.startsWith('::ffff:')) {
        ip = ip.slice(7);
    }
    if (ip.startsWith('[')) {
        const end = ip.indexOf(']');
        if (end !== -1) {
            ip = ip.slice(1, end);
        }
    } else if (/^\d{1,3}(\.\d{1,3}){3}:\d+$/.test(ip)) {
        ip = ip.slice(0, ip.lastIndexOf(':'));
    }
    return ip;
}

export function getClientIp(request: Request): string {
    const headers = request.headers;
    const candidates = [
        headers.get('cf-connecting-ip'),
        headers.get('x-forwarded-for')?.split(',')[0],
        headers.get('x-real-ip'),
    ];
    for (const candidate of candidates) {
        const ip = normalizeIp(candidate);
        if (ip) {
            return ip;
        }
    }
    return '127.0.0.1';
}

export async function recordVisit(linkId: string, request: Request): Promise<void> {
    const userAgent = request.headers.get('user-agent') ?? '';
    const ipAddress = getClientIp(request);
    const client = parseUserAgent(userAgent);

    let geo = { country: null as string | null, city: null as string | null };
    try {
        geo = await lookupGeo(ipAddress);
    } catch (error) {
        console.error('[visit] 解析 IP 地理位置失败:', error);
    }

    try {
        await prisma.log.create({
            data: {
                linkId,
                ipAddress,
                userAgent,
                clientType: client.clientType,
                deviceType: client.deviceType,
                os: client.os,
                browser: client.browser,
                country: geo.country,
                city: geo.city,
            },
        });
    } catch (error) {
        // 统计失败不应影响正常跳转
        console.error('[visit] 写入访问日志失败:', error);
    }
}
