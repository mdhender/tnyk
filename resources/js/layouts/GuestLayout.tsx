import { Head, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { AuthLayout } from '@/components/catalyst/auth-layout';
import { Heading } from '@/components/catalyst/heading';
import { Link } from '@/components/catalyst/link';
import { Text } from '@/components/catalyst/text';
import type { SharedProps } from '@/types';

type GuestLayoutProps = {
    title: string;
    description: ReactNode;
    children: ReactNode;
};

export default function GuestLayout({ title, description, children }: GuestLayoutProps) {
    const { name } = usePage<SharedProps>().props;

    return (
        <AuthLayout>
            <Head title={`${title} · ${name}`} />

            <div className="w-full max-w-sm">
                <Link href="/" className="inline-flex items-center gap-3" aria-label={`${name} home`}>
                    <img src="/favicon.svg" alt="" className="size-9" />
                    <span className="font-serif text-2xl text-zinc-950 dark:text-white">{name}</span>
                </Link>

                <Heading className="mt-8">{title}</Heading>
                <Text className="mt-1">{description}</Text>

                {children}
            </div>
        </AuthLayout>
    );
}
