import { Button } from '@heroui/button';
import { Card, CardBody, CardFooter, CardHeader } from '@heroui/card';
import { Image } from '@heroui/image';
import { Metadata } from 'next';
import Link from 'next/link';
import React from 'react';

export const metadata: Metadata = {
    title: '2lnk Platform · 耀的短链平台',
    description: '个人自建短链平台',
};

const Page = () => {
    return (
        <Card className="w-full max-w-sm shadow-lg">
            <CardHeader className="flex gap-3">
                <Image
                    alt="heroui logo"
                    height={40}
                    radius="full"
                    src="https://s1.250king.top/image/2025/08/yqwfnbsi.png"
                    width={40}
                />
                <div className="flex flex-col">
                    <p className="text-md font-bold">2lnk Platform</p>
                    <p className="text-small text-default-500">耀的短链平台</p>
                </div>
            </CardHeader>
            <CardBody>
                <p className="text-default-600 text-sm leading-relaxed">
                    2lnk Platform，即To Link
                    Platform，是250king™所使用的短链系统，意在缩短过于冗长的源链接，使得在分享的过程中变得更加方便。且在一定程度上保护用户免受恶意链接的攻击。
                </p>
            </CardBody>
            <CardFooter className="justify-end">
                <Link href="https://250king.top">
                    <Button color="primary" size="sm" variant="flat">
                        前往官网
                    </Button>
                </Link>
            </CardFooter>
        </Card>
    );
};

export default Page;
