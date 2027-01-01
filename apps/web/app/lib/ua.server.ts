export type ClientInfo = {
    clientType: string;
    deviceType: string;
    os: string | null;
    browser: string | null;
};

const IN_APP_PATTERNS: Array<[RegExp, string]> = [
    [/wxwork/i, 'WeCom'],
    [/MicroMessenger/i, 'WeChat'],
    [/DingTalk/i, 'DingTalk'],
    [/AlipayClient/i, 'Alipay'],
    [/Weibo/i, 'Weibo'],
    [/aweme|BytedanceWebview/i, 'Douyin'],
    [/ QQ\//, 'QQ'],
    [/baiduboxapp/i, 'Baidu'],
];

const BOT_PATTERN =
    /bot|crawler|spider|crawling|slurp|bingpreview|facebookexternalhit|headlesschrome|curl\/|wget\/|python-requests|go-http-client/i;

export function parseUserAgent(userAgent: string): ClientInfo {
    const ua = userAgent.trim();
    if (!ua) {
        return { clientType: 'unknown', deviceType: 'unknown', os: null, browser: null };
    }

    const isBot = BOT_PATTERN.test(ua);
    const inApp = IN_APP_PATTERNS.find(([pattern]) => pattern.test(ua));

    let clientType: string;
    if (isBot) {
        clientType = 'bot';
    } else if (inApp) {
        clientType = 'mobile_app';
    } else if (/Mozilla\/|Chrome\/|Safari\/|Firefox\/|Edg\//i.test(ua)) {
        clientType = 'browser';
    } else {
        clientType = 'other';
    }

    let deviceType: string;
    if (isBot) {
        deviceType = 'bot';
    } else if (/iPad|Tablet|Kindle|Silk|PlayBook/i.test(ua) || (/Android/i.test(ua) && !/Mobile/i.test(ua))) {
        deviceType = 'tablet';
    } else if (/Mobi|iPhone|iPod|Android|Windows Phone|BlackBerry|IEMobile|Opera Mini/i.test(ua)) {
        deviceType = 'mobile';
    } else if (/Windows NT|Macintosh|X11|Linux/i.test(ua)) {
        deviceType = 'desktop';
    } else {
        deviceType = 'unknown';
    }

    let os: string | null = null;
    if (/Windows/i.test(ua)) {
        os = 'Windows';
    } else if (/iPhone|iPad|iPod/i.test(ua)) {
        os = 'iOS';
    } else if (/Android/i.test(ua)) {
        os = 'Android';
    } else if (/HarmonyOS|OpenHarmony/i.test(ua)) {
        os = 'HarmonyOS';
    } else if (/Mac OS X|Macintosh/i.test(ua)) {
        os = 'macOS';
    } else if (/CrOS/i.test(ua)) {
        os = 'ChromeOS';
    } else if (/Linux/i.test(ua)) {
        os = 'Linux';
    }

    let browser: string | null = null;
    if (inApp) {
        browser = inApp[1];
    } else if (isBot) {
        if (/curl\//i.test(ua)) {
            browser = 'curl';
        } else if (/wget\//i.test(ua)) {
            browser = 'wget';
        }
    } else if (/Edg[A-Z]*\/|EdgiOS/i.test(ua)) {
        browser = 'Edge';
    } else if (/OPR\/|Opera/i.test(ua)) {
        browser = 'Opera';
    } else if (/Firefox\/|FxiOS/i.test(ua)) {
        browser = 'Firefox';
    } else if (/Chrome\/|CriOS/i.test(ua)) {
        browser = 'Chrome';
    } else if (/Safari\//i.test(ua)) {
        browser = 'Safari';
    }

    return { clientType, deviceType, os, browser };
}
