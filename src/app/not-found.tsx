import { Button, Card } from '@heroui/react';
import Link from 'next/link';
import React from 'react';

const Page = () => {
    return (
        <Card className="w-full max-w-sm shadow-lg">
            <Card.Header className="flex flex-col gap-1">
                <h1 className="text-lg font-bold">该链接不存在</h1>
            </Card.Header>
            <Card.Content>
                <p className="text-muted text-sm leading-relaxed">请确保该链接输入无误，或返回至官网了解更多。</p>
            </Card.Content>
            <Card.Footer className="justify-end">
                <Link href="https://250king.top">
                    <Button size="sm" variant="tertiary">
                        前往官网
                    </Button>
                </Link>
            </Card.Footer>
        </Card>
    );
};

export default Page;
