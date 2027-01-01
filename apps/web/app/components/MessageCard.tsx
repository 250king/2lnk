import { Card } from '@heroui/react';

export function MessageCard({ title, description }: { title: string; description: string }) {
    return (
        <Card className="w-full max-w-sm shadow-lg">
            <Card.Header className="flex flex-col gap-1">
                <h1 className="text-center text-lg">{title}</h1>
            </Card.Header>
            <Card.Content>
                <p className="text-sm leading-relaxed text-muted">{description}</p>
            </Card.Content>
        </Card>
    );
}
