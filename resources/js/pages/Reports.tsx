import { router } from '@inertiajs/react';
import { Field, Label } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Select } from '@/components/catalyst/select';
import { Text } from '@/components/catalyst/text';
import { WorldMap } from '@/components/WorldMap';
import AppLayout from '@/layouts/AppLayout';

type Choice = { turn: number; character: number; name: string };
type Exit = {
    direction: number;
    name: string;
    terrain: string;
    destination: number;
    destinationName: string;
    days: number | null;
    sublocation: boolean;
    turn: number;
};
type Place = {
    id: number;
    name: string;
    terrain: string;
    population: number;
    sublocation: boolean;
    turn: number;
    exits: Exit[];
};
type ReportsProps = {
    choices: Choice[];
    selected?: Choice;
    report?: string;
    places?: Place[];
};

export default function Reports({ choices, selected, report, places = [] }: ReportsProps) {
    if (!selected) {
        return (
            <AppLayout title="Turn reports">
                <Text>No reports have been released for your characters yet.</Text>
            </AppLayout>
        );
    }

    const turns = [...new Set(choices.map((choice) => choice.turn))];
    const characters = choices.filter((choice) => choice.turn === selected.turn);

    function changeTurn(turn: number) {
        const keepCharacter = choices.some(
            (choice) => choice.turn === turn && choice.character === selected?.character,
        );
        router.get('/player/reports', keepCharacter ? { turn, character: selected?.character } : { turn });
    }

    return (
        <AppLayout title="Turn reports">
            <div className="grid max-w-xl gap-4 sm:grid-cols-2">
                <Field>
                    <Label>Released turn</Label>
                    <Select value={selected.turn} onChange={(event) => changeTurn(Number(event.target.value))}>
                        {turns.map((turn) => (
                            <option key={turn} value={turn}>
                                Turn {turn}
                            </option>
                        ))}
                    </Select>
                </Field>
                <Field>
                    <Label>Character</Label>
                    <Select
                        value={selected.character}
                        onChange={(event) =>
                            router.get('/player/reports', { turn: selected.turn, character: event.target.value })
                        }
                    >
                        {characters.map(({ character, name }) => (
                            <option key={character} value={character}>
                                {name} [{character}]
                            </option>
                        ))}
                    </Select>
                </Field>
            </div>
            {places.length > 0 && (
                <section className="mt-8">
                    <Subheading>Map</Subheading>
                    <Text className="mb-4">
                        What {selected.name} knows of the world through turn {selected.turn}.
                    </Text>
                    <WorldMap places={places} />
                </section>
            )}
            <div className="mt-8 grid gap-8 xl:grid-cols-[minmax(0,2fr)_minmax(20rem,1fr)]">
                <section className="min-w-0">
                    <Subheading>Turn {selected.turn} report</Subheading>
                    <Text>The original report labels this turn by its starting point, turn {selected.turn - 1}.</Text>
                    <pre className="mt-4 rounded-xl bg-zinc-950/5 p-4 text-sm/6 wrap-anywhere whitespace-pre-wrap text-zinc-900 dark:bg-white/5 dark:text-zinc-100">
                        {report}
                    </pre>
                </section>
                <section>
                    <Subheading>Known map</Subheading>
                    <Text>
                        Places and exits last seen by {selected.name} through turn {selected.turn}.
                    </Text>
                    {places.length === 0 && <Text className="mt-4">No places sighted yet.</Text>}
                    {places.map((place) => (
                        <article
                            key={place.id}
                            className="mt-4 rounded-xl border border-zinc-950/10 p-4 dark:border-white/10"
                        >
                            <Subheading level={3}>
                                {place.name} [{place.id}]
                            </Subheading>
                            <Text>
                                {place.terrain} · Population {place.population} · Turn {place.turn}
                            </Text>
                            {place.exits.length === 0 && <Text className="mt-2">No known exits</Text>}
                            <ul className="mt-2 divide-y divide-zinc-950/10 dark:divide-white/10">
                                {place.exits.map((exit) => (
                                    <li key={exit.direction} className="py-2 last:pb-0">
                                        <p className="text-sm font-medium text-zinc-950 dark:text-white">
                                            {exit.name} ({exit.direction}) → {exit.destinationName} [{exit.destination}]
                                        </p>
                                        <Text>
                                            {exit.terrain}
                                            {exit.days !== null &&
                                                ` · ${exit.days} ${exit.days === 1 ? 'day' : 'days'}`}{' '}
                                            · Turn {exit.turn}
                                        </Text>
                                    </li>
                                ))}
                            </ul>
                        </article>
                    ))}
                </section>
            </div>
        </AppLayout>
    );
}
