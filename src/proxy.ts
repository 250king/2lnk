import {NextResponse} from "next/server";

export const proxy = async () => {
    const response = NextResponse.next();
    response.headers.set('X-Robots-Tag', 'noindex, follow');
    response.headers.set('Cache-Control', 'private, no-cache, no-store, must-revalidate');
    response.headers.set('Expires', '0');
    return response;
}

export const config = {
    matcher: '/((?!api|_next/static|_next/image|favicon.ico).*)',
};
