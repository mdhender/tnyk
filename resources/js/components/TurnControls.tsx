import { Alert, AlertActions, AlertDescription, AlertTitle } from '@/components/catalyst/alert';
import { Button } from '@/components/catalyst/button';
import { Subheading } from '@/components/catalyst/heading';
import { Select } from '@/components/catalyst/select';
import { Text } from '@/components/catalyst/text';
import { router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';

export type TurnInspection = {
    inputs?: { orders: number; designs: number; corrections: number };
    stale?: boolean;
    engineLog?: string;
    characters?: { id: number; name: string }[];
    character?: number;
    report?: string;
};

export function TurnControls({
    turn,
    ran,
    inputs,
    stale,
    engineLog,
    characters,
    character,
    report,
}: TurnInspection & { turn: number; ran: boolean }) {
    const form = useForm({});
    const { errors } = usePage().props;
    const [confirming, setConfirming] = useState<'release' | 'discard' | null>(null);
    const path = `/gamemaster/turns/${turn}`;

    function confirm() {
        if (confirming === 'release' && !stale) {
            form.post(`${path}/release`);
        } else if (confirming === 'discard') {
            form.delete(`${path}/run`);
        }
        setConfirming(null);
    }

    return (
        <>
            <section className="col-span-full space-y-4 rounded-xl border border-zinc-950/10 p-6 dark:border-white/10">
                <Subheading>Turn {turn} inputs</Subheading>
                {inputs && (
                    <Text>
                        Order files: {inputs.orders} · Character designs: {inputs.designs} · Active corrections:{' '}
                        {inputs.corrections}
                    </Text>
                )}
                {stale && (
                    <p role="alert" className="text-sm text-amber-800 dark:text-amber-300">
                        Inputs have changed since this run. Rerun the turn before releasing results.
                    </p>
                )}
                {errors.turn && (
                    <p role="alert" className="text-sm text-red-600 dark:text-red-400">
                        {errors.turn}
                    </p>
                )}
                <div className="flex flex-wrap gap-3">
                    <Button disabled={form.processing} onClick={() => form.post(`${path}/run`)}>
                        {ran ? 'Rerun turn' : 'Run turn'}
                    </Button>
                    <Button outline href="/gamemaster/corrections">
                        Corrections
                    </Button>
                    {ran && (
                        <>
                            <Button outline disabled={form.processing} onClick={() => setConfirming('discard')}>
                                Discard results
                            </Button>
                            <Button
                                color="emerald"
                                disabled={stale || form.processing}
                                onClick={() => setConfirming('release')}
                            >
                                Release turn
                            </Button>
                        </>
                    )}
                </div>
            </section>
            {ran && (
                <section className="col-span-full min-w-0 space-y-4 rounded-xl border border-zinc-950/10 p-6 dark:border-white/10">
                    <Subheading>Provisional results</Subheading>
                    <Text>
                        The original log and reports label turn {turn} by its starting point, turn {turn - 1}.
                    </Text>
                    <details className="text-sm text-zinc-950 dark:text-white">
                        <summary className="cursor-pointer font-medium">Engine log</summary>
                        <pre className="mt-3 max-h-96 overflow-auto text-xs/5">
                            {engineLog || 'No engine log entries.'}
                        </pre>
                    </details>
                    {characters?.length ? (
                        <>
                            <Select
                                aria-label="Character report"
                                value={character}
                                disabled={form.processing}
                                onChange={(event) =>
                                    router.get(
                                        '/gamemaster',
                                        { character: event.target.value },
                                        { preserveScroll: true, preserveState: true },
                                    )
                                }
                            >
                                {characters.map(({ id, name }) => (
                                    <option key={id} value={id}>
                                        {name} [{id}]
                                    </option>
                                ))}
                            </Select>
                            <pre className="overflow-auto text-xs/5 text-zinc-950 dark:text-white">{report}</pre>
                        </>
                    ) : (
                        <Text>No character reports.</Text>
                    )}
                </section>
            )}
            <Alert open={confirming !== null} onClose={() => setConfirming(null)}>
                <AlertTitle>
                    {confirming === 'release' ? `Release turn ${turn}?` : `Discard turn ${turn} results?`}
                </AlertTitle>
                <AlertDescription>
                    {confirming === 'release'
                        ? `Players will see their reports and turn ${turn + 1} will open. This cannot be undone.`
                        : 'The provisional results will be removed. All inputs will be kept for the next run.'}
                </AlertDescription>
                <AlertActions>
                    <Button plain onClick={() => setConfirming(null)}>
                        Cancel
                    </Button>
                    <Button
                        color={confirming === 'release' ? 'emerald' : 'red'}
                        onClick={confirm}
                        disabled={form.processing}
                    >
                        {confirming === 'release' ? 'Release turn' : 'Discard results'}
                    </Button>
                </AlertActions>
            </Alert>
        </>
    );
}
