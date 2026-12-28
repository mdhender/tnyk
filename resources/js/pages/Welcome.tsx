import { Head, usePage } from '@inertiajs/react';
import { Button } from '@/components/catalyst/button';
import type { SharedProps } from '@/types';
import goldenCity from '../../images/golden-city.webp';

export default function Welcome() {
    const { name, auth } = usePage<SharedProps>().props;

    return (
        <main
            className="relative isolate flex min-h-dvh flex-col bg-[#efe8cf] bg-cover bg-center"
            style={{ backgroundImage: `url(${goldenCity})` }}
        >
            <Head title={name} />

            <div className="absolute inset-0 -z-10 bg-[#f4ecd2]/55" />

            <div className="flex grow items-center justify-center p-6">
                <div className="w-full max-w-md rounded-2xl bg-[#fbf7e8]/90 p-10 text-center shadow-xl ring-1 ring-[#1c2b24]/15 backdrop-blur-sm">
                    <img src="/favicon.svg" alt="" className="mx-auto size-16" />

                    <h1 className="mt-6 font-serif text-6xl text-[#1c2b24]">{name}</h1>

                    <p className="mt-4 text-base/7 text-[#1c2b24]/75">
                        A hex-map game run by gamemasters and played by invitation.
                    </p>

                    <div className="mt-8 flex flex-wrap justify-center gap-3">
                        {auth.user ? (
                            <Button color="dark" href="/dashboard">
                                Go to dashboard
                            </Button>
                        ) : (
                            <Button color="dark" href="/login">
                                Sign in
                            </Button>
                        )}
                        <Button outline href="/rulebook.html">
                            Rulebook
                        </Button>
                    </div>
                </div>
            </div>
        </main>
    );
}
