import { Form } from '@inertiajs/react';
import { useState } from 'react';
import { Button } from '@/components/catalyst/button';
import { Field, Label } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Select } from '@/components/catalyst/select';
import { Text } from '@/components/catalyst/text';
import { Textarea } from '@/components/catalyst/textarea';
import AppLayout from '@/layouts/AppLayout';

type Design = {
    design_id: number;
    name: string;
    armor: number;
    attitude: number;
    start_location: string;
    description: string;
    rumors: string;
    skills: { id: number; level: number }[];
};
type Player = { player_id: number; name: string; orders: string };
type Skills = Record<string, string>;
type Props = { open: number | null; designs: Design[]; players: Player[]; skills: Skills };

const card = 'grid gap-5 rounded-xl border border-zinc-950/10 p-6 dark:border-white/10';

function Errors({ errors }: { errors: Record<string, string> }) {
    return Object.entries(errors).map(([field, message]) => (
        <p key={field} role="alert" className="text-sm text-red-600 dark:text-red-400">
            {message}
        </p>
    ));
}

export default function Submissions({ open, designs, players, skills }: Props) {
    return (
        <AppLayout title="Submissions">
            {!open ? (
                <Text>The first turn has not opened yet.</Text>
            ) : (
                <div key={open} className="grid max-w-3xl gap-6">
                    <Text>Turn {open} is open. You can change your submissions until the turn is released.</Text>
                    <Subheading>Character designs</Subheading>
                    {designs.map((d) => (
                        <DesignForm key={d.design_id} turn={open} design={d} skills={skills} />
                    ))}
                    <DesignForm turn={open} skills={skills} />
                    <Subheading>Orders</Subheading>
                    {!players.length && (
                        <Text>
                            No characters are eligible for orders yet. New characters can receive orders after release.
                        </Text>
                    )}
                    {players.map((p) => (
                        <OrderForm key={`${p.player_id}:${p.orders}`} turn={open} player={p} />
                    ))}
                </div>
            )}
        </AppLayout>
    );
}

function DesignForm({ turn, design, skills }: { turn: number; design?: Design; skills: Skills }) {
    const [editing, setEditing] = useState(false);
    if (!editing)
        return (
            <section className={card}>
                {design && (
                    <div>
                        <Subheading>{design.name}</Subheading>
                        <Text>{design.skills.map((s) => `${skills[s.id]} ${s.level}`).join(' · ')}</Text>
                    </div>
                )}
                <div className="flex flex-wrap items-center gap-3">
                    <Button onClick={() => setEditing(true)}>{design ? 'Edit design' : 'New character'}</Button>
                    {design && (
                        <Form
                            action={`/player/designs/${design.design_id}`}
                            method="delete"
                            transform={() => ({ turn })}
                            onBefore={() => window.confirm(`Withdraw ${design.name}?`)}
                        >
                            {({ errors, processing }) => (
                                <>
                                    <Button type="submit" outline disabled={processing}>
                                        Withdraw
                                    </Button>
                                    <Errors errors={errors} />
                                </>
                            )}
                        </Form>
                    )}
                </div>
            </section>
        );
    return <DesignEditor turn={turn} design={design} skills={skills} close={() => setEditing(false)} />;
}

function DesignEditor({
    turn,
    design,
    skills,
    close,
}: {
    turn: number;
    design?: Design;
    skills: Skills;
    close: () => void;
}) {
    const [rows, setRows] = useState(() =>
        Array.from({ length: 7 }, (_, i) => design?.skills[i] ?? { id: 0, level: 0 }),
    );
    const total = rows.reduce((sum, row) => sum + row.level, 0);
    return (
        <Form
            action="/player/designs"
            method="post"
            className={card}
            onSuccess={close}
            transform={(data) => ({
                ...data,
                turn,
                design_id: design?.design_id,
                armor: Number(data.armor),
                attitude: Number(data.attitude),
                skills: rows.filter((row) => row.id),
            })}
        >
            {({ errors, processing }) => (
                <>
                    <Subheading>{design ? `Edit ${design.name}` : 'New character'}</Subheading>
                    <Field>
                        <Label>Name</Label>
                        <Input name="name" required defaultValue={design?.name} />
                    </Field>
                    <div className="grid gap-4 sm:grid-cols-3">
                        <Field>
                            <Label>Armor (1–9)</Label>
                            <Input
                                type="number"
                                name="armor"
                                required
                                min={1}
                                max={9}
                                defaultValue={design?.armor ?? 3}
                            />
                        </Field>
                        <Field>
                            <Label>Attitude</Label>
                            <Select name="attitude" defaultValue={design?.attitude || 2}>
                                <option value="1">Friendly</option>
                                <option value="2">Neutral</option>
                                <option value="3">Hostile</option>
                            </Select>
                        </Field>
                        <Field>
                            <Label>Starting location</Label>
                            <Select name="start_location" defaultValue={design?.start_location || 'capital'}>
                                <option value="capital">Capital</option>
                                <option value="random">Random</option>
                            </Select>
                        </Field>
                    </div>
                    <div className="grid gap-2">
                        <Text>
                            Assign 25 points across up to seven skills, 1–10 each. Starting silver is 8,000, or 4,000 if
                            any skill reaches level 9.
                        </Text>
                        {rows.map((row, i) => (
                            <div key={i} className="grid grid-cols-[1fr_5rem] gap-3">
                                <Select
                                    aria-label={`Skill ${i + 1}`}
                                    value={row.id}
                                    onChange={(e) => {
                                        const id = Number(e.target.value);
                                        setRows(rows.with(i, { id, level: id ? row.level || 1 : 0 }));
                                    }}
                                >
                                    <option value="0">Choose a skill</option>
                                    {Object.entries(skills).map(([id, name]) => (
                                        <option
                                            key={id}
                                            value={id}
                                            disabled={rows.some((s) => s.id === Number(id) && s.id !== row.id)}
                                        >
                                            {name}
                                        </option>
                                    ))}
                                </Select>
                                <Input
                                    aria-label={`Level ${i + 1}`}
                                    type="number"
                                    min={1}
                                    max={10}
                                    required
                                    disabled={!row.id}
                                    value={row.level || ''}
                                    onChange={(e) => setRows(rows.with(i, { ...row, level: Number(e.target.value) }))}
                                />
                            </div>
                        ))}
                        <Text aria-live="polite">{total} / 25 points assigned</Text>
                    </div>
                    <Field>
                        <Label>Description (optional)</Label>
                        <Textarea name="description" defaultValue={design?.description} />
                    </Field>
                    <Field>
                        <Label>Rumors (optional)</Label>
                        <Textarea name="rumors" defaultValue={design?.rumors} />
                    </Field>
                    <Errors errors={errors} />
                    <div className="flex gap-3">
                        <Button type="submit" disabled={processing || total !== 25}>
                            {design ? 'Save changes' : 'Submit design'}
                        </Button>
                        <Button type="button" plain disabled={processing} onClick={close}>
                            Cancel
                        </Button>
                    </div>
                </>
            )}
        </Form>
    );
}

function OrderForm({ turn, player }: { turn: number; player: Player }) {
    const [upload, setUpload] = useState(false);
    return (
        <Form
            className={card}
            action={`/player/orders/${player.player_id}`}
            method="put"
            transform={(data) => ({ ...data, turn })}
            onSuccess={() => setUpload(false)}
        >
            {({ errors, processing }) => (
                <>
                    <Subheading>
                        {player.name} [{player.player_id}]
                    </Subheading>
                    <Text>
                        {player.orders ? 'Submitting again replaces all saved orders.' : 'No orders submitted.'}
                    </Text>
                    <Field className={upload ? 'hidden' : ''}>
                        <Label>Order text</Label>
                        <Textarea
                            name="orders"
                            className="font-mono"
                            rows={7}
                            required
                            disabled={upload}
                            defaultValue={player.orders}
                            placeholder={`Entity ${player.player_id}, ${player.name}\nOrders: 1\nMOVE 1`}
                        />
                    </Field>
                    {upload && (
                        <label className="grid gap-2 text-sm text-zinc-950 dark:text-white">
                            Upload p{player.player_id}.txt (UTF-8)
                            <input
                                name="file"
                                type="file"
                                accept=".txt"
                                required
                                className="file:mr-3 file:rounded-lg file:border file:border-zinc-500 file:px-3 file:py-2"
                            />
                        </label>
                    )}
                    <Errors errors={errors} />
                    <div className="flex flex-wrap gap-3">
                        <Button type="submit" disabled={processing}>
                            {player.orders ? 'Replace orders' : 'Submit orders'}
                        </Button>
                        <Button type="button" outline disabled={processing} onClick={() => setUpload(!upload)}>
                            {upload ? 'Enter text instead' : 'Upload a file instead'}
                        </Button>
                    </div>
                </>
            )}
        </Form>
    );
}
