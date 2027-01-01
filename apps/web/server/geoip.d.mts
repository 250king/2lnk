export type GeoResult = {
    country: string | null;
    city: string | null;
};

export function initializeGeoipAtStartup(): Promise<void>;
export function warmupGeoip(): void;
export function lookupGeo(ip: string): Promise<GeoResult>;
