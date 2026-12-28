import { Badge } from '@/components/catalyst/badge';
import { Subheading } from '@/components/catalyst/heading';
import { Text } from '@/components/catalyst/text';
import { TurnControls, type TurnInspection } from '@/components/TurnControls';
import AppLayout from '@/layouts/AppLayout';

type GameProps = TurnInspection & {
    open: number | null;
    released: number | null;
    lunesPerYear: number;
    ran?: boolean;
};

export default function Game({ open, released, lunesPerYear, ran, ...inspection }: GameProps) {
    const gm = ran !== undefined;

    function calendar(turn: number) {
        return `Year ${Math.floor((turn - 1) / lunesPerYear) + 1}, Lune ${((turn - 1) % lunesPerYear) + 1}`;
    }

    return (
        <AppLayout title={gm ? 'Gamemaster dashboard' : 'Player dashboard'}>
            {open === null || open === 0 ? (
                <section className="rounded-xl border border-zinc-950/10 p-6 dark:border-white/10">
                    <Subheading>Waiting for game setup</Subheading>
                    <Text className="mt-2">
                        {gm
                            ? 'Import the starting world with game:import to open turn 1.'
                            : 'The first turn has not opened yet.'}
                    </Text>
                </section>
            ) : (
                <div className="grid gap-6 sm:grid-cols-2">
                    <section className="rounded-xl border border-zinc-950/10 p-6 dark:border-white/10">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                            <Subheading>Open turn</Subheading>
                            <Badge color={ran ? 'amber' : 'emerald'}>
                                {gm ? (ran ? 'Provisional results' : 'Not yet run') : 'Open for orders'}
                            </Badge>
                        </div>
                        <p className="mt-5 text-3xl font-semibold tracking-tight text-zinc-950 dark:text-white">
                            Turn {open}
                        </p>
                        <Text className="mt-1">{calendar(open)}</Text>
                    </section>
                    <section className="rounded-xl border border-zinc-950/10 p-6 dark:border-white/10">
                        <Subheading>Latest release</Subheading>
                        <p className="mt-5 text-3xl font-semibold tracking-tight text-zinc-950 dark:text-white">
                            {released ? `Turn ${released}` : 'Game setup'}
                        </p>
                        <Text className="mt-1">{released ? calendar(released) : 'No turn results released yet.'}</Text>
                    </section>
                    {gm && <TurnControls key={open} turn={open} ran={ran} {...inspection} />}
                </div>
            )}
        </AppLayout>
    );
}
