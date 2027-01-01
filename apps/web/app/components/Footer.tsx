import { Button, Link, Separator } from '@heroui/react';
import { useRouteLoaderData } from 'react-router';
import type { loader as rootLoader } from '~/root';

export function Footer() {
    const data = useRouteLoaderData<typeof rootLoader>('root');
    const recordNum = data?.recordNum;

    return (
        <div className="flex w-full flex-col items-center gap-4 px-4">
            <Separator className="w-full max-w-md bg-separator" />
            <div className="flex flex-wrap items-center justify-center gap-1 text-xs text-muted">
                Powered by <Link href="https://github.com/250king/2lnk">2Lnk Platform</Link>
                <span className="mx-1">·</span>
                <Link href="https://kipf.cc/usage">接入指南</Link>
                <span className="mx-1">·</span>
                <Link href="https://250king.top/">主站点</Link>
                <span className="mx-1">·</span>
                <Link href="https://status.250king.top/">状态监控</Link>
                {recordNum ? (
                    <>
                        <span className="mx-1">·</span>
                        <Link href="https://beian.miit.gov.cn/">
                            <Button variant="tertiary" size="sm" className="text-xs text-muted">
                                {recordNum}
                            </Button>
                        </Link>
                    </>
                ) : null}
            </div>
        </div>
    );
}
