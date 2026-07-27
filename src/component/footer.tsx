import { Button, Separator, Link } from '@heroui/react';
import { env } from 'std-env';

export const Footer = () => {
    return (
        <div className="flex flex-col items-center gap-4 w-full px-4">
            <Separator className="w-full max-w-md bg-separator" />
            <div className="flex flex-wrap justify-center items-center gap-1 text-xs text-muted">
                Powered by <Link href="https://github.com/250king/2lnk">2Lnk Platform</Link>
                <span className="mx-1">·</span>
                <Link href="https://kipf.cc/usage">接入指南</Link>
                <span className="mx-1">·</span>
                <Link href="https://250king.top/">主站点</Link>
                <span className="mx-1">·</span>
                <Link href="https://status.250king.top/">状态监控</Link>
                {env.RECORD_NUM ? (
                    <>
                        <span className="mx-1">·</span>
                        <Link href="https://beian.miit.gov.cn/">
                            <Button variant="tertiary" size="sm" className="text-xs text-muted">
                                {env.RECORD_NUM}
                            </Button>
                        </Link>
                    </>
                ) : null}
            </div>
        </div>
    );
};
