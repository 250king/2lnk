import { Button } from '@heroui/button';
import { Card, CardBody, CardFooter, CardHeader } from '@heroui/card';
import Link from 'next/link';
import React from 'react';

const Page = () => {
    return (
        <Card className="w-full max-w-sm shadow-lg">
            <CardHeader className="flex flex-col gap-1">
                <h1 className="text-lg font-bold">该链接不存在</h1>
            </CardHeader>
            <CardBody>
                <p className="text-default-600 text-sm leading-relaxed">请确保该链接输入无误，或返回至官网了解更多。</p>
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
