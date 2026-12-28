import { Head } from '@inertiajs/react';
import { AuthLayout } from '@/components/catalyst/auth-layout';
import { Button } from '@/components/catalyst/button';
import { Heading } from '@/components/catalyst/heading';
import { Text } from '@/components/catalyst/text';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    return (
        <AuthLayout>
            <Head title={`${error.status}`} />

            <div className="text-center">
                <Text>{error.status}</Text>
                <Heading className="mt-2">{error.message}</Heading>
                <Button outline href="/" className="mt-8">
                    Back to home
                </Button>
            </div>
        </AuthLayout>
    );
}
