import { Form } from '@inertiajs/react';
import { useState } from 'react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Field, Label } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Select } from '@/components/catalyst/select';
import { Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';

const fields = {
    silver: 'Unit silver',
    level: 'Unit skill',
    population: 'Place population',
    attitude: 'Entity attitude',
};
type Kind = keyof typeof fields;
const attitudes = ['Unset', 'Friendly', 'Neutral', 'Hostile'];
type Target = {
    id: number;
    name: string;
    silver: number | null;
    population: number | null;
    skills: Record<number, number>;
    attitudes: Record<number, number>;
};
type Entry = {
    id: number;
    turn: number;
    entity: number;
    slot: number;
    field: Kind;
    operation: string;
    value: number | null;
    expected: number | null;
    creator: string;
    created: string;
    reason: string;
    voider: string | null;
    voided: string | null;
    voidReason: string | null;
    seq: number | null;
    applied: string | null;
    before: number | null;
    after: number | null;
};
type Props = {
    turn: number | null;
    ran: boolean;
    stale: boolean;
    targets: Target[];
    skills: Record<number, string>;
    entries: Entry[];
};

function display(field: Kind, value: number | null | undefined) {
    if (value == null) return 'Absent';
    return field === 'attitude' ? attitudes[value] : String(value);
}

function Ruling({ field, targets, skills, turn, ran, stale }: Omit<Props, 'entries'> & { field: Kind }) {
    const eligible = targets.filter(
        (t) => field === 'attitude' || (field === 'population' ? t.population != null : t.silver != null),
    );
    const [id, setID] = useState(eligible[0]?.id);
    const [slot, setSlot] = useState(field === 'level' ? Number(Object.keys(skills)[0]) : targets[0]?.id);
    const [operation, setOperation] = useState('update');
    const [value, setValue] = useState('');
    const selected = eligible.find((t) => t.id === id);
    if (!selected) return <Text>No eligible records for this correction.</Text>;
    const current =
        field === 'level'
            ? selected.skills?.[slot]
            : field === 'attitude'
              ? selected.attitudes?.[slot]
              : selected[field];
    const after =
        operation === 'delete' ? null : operation === 'adjust' ? (current ?? 0) + Number(value) : Number(value);
    const relation = field === 'level' || field === 'attitude';
    const options = targets.map((t) => (
        <option key={t.id} value={t.id}>
            {t.name} [{t.id}]
        </option>
    ));
    return (
        <Form
            action="/gamemaster/corrections"
            method="post"
            className="grid gap-4 sm:grid-cols-2"
            onSuccess={() => setValue('')}
        >
            {({ processing, errors }) => (
                <>
                    <input type="hidden" name="turn" value={turn ?? ''} />
                    <input type="hidden" name="field" value={field} />
                    <Field>
                        <Label>{field === 'population' ? 'Place' : field === 'attitude' ? 'Entity' : 'Unit'}</Label>
                        <Select name="entity" value={id} onChange={(e) => setID(Number(e.target.value))}>
                            {eligible.map((t) => (
                                <option key={t.id} value={t.id}>
                                    {t.name} [{t.id}]
                                </option>
                            ))}
                        </Select>
                    </Field>
                    {relation && (
                        <Field>
                            <Label>{field === 'level' ? 'Skill' : 'Toward'}</Label>
                            <Select name="slot" value={slot} onChange={(e) => setSlot(Number(e.target.value))}>
                                {field === 'level'
                                    ? Object.entries(skills).map(([key, name]) => (
                                          <option key={key} value={key}>
                                              {name}
                                          </option>
                                      ))
                                    : options}
                            </Select>
                        </Field>
                    )}
                    <Field>
                        <Label>Operation</Label>
                        <Select
                            name="operation"
                            value={operation}
                            onChange={(e) => {
                                setOperation(e.target.value);
                                setValue('');
                            }}
                        >
                            <option value="update">Set existing value</option>
                            {field !== 'attitude' && <option value="adjust">Add or subtract</option>}
                            {relation && (
                                <>
                                    <option value="insert">Add new record</option>
                                    <option value="delete">Remove record</option>
                                </>
                            )}
                        </Select>
                    </Field>
                    {operation !== 'delete' && (
                        <Field>
                            <Label>{operation === 'adjust' ? 'Signed change' : 'New value'}</Label>
                            {field === 'attitude' ? (
                                <Select name="value" required value={value} onChange={(e) => setValue(e.target.value)}>
                                    <option value="">Choose attitude</option>
                                    {attitudes.slice(1).map((a, i) => (
                                        <option key={a} value={i + 1}>
                                            {a}
                                        </option>
                                    ))}
                                </Select>
                            ) : (
                                <Input
                                    name="value"
                                    type="number"
                                    min={operation === 'adjust' ? undefined : field === 'level' ? 1 : 0}
                                    max={field === 'level' && operation !== 'adjust' ? 10 : undefined}
                                    value={value}
                                    onChange={(e) => setValue(e.target.value)}
                                    required
                                />
                            )}
                        </Field>
                    )}
                    {operation !== 'insert' && (
                        <Field>
                            <Label>Require previous value (optional)</Label>
                            {field === 'attitude' ? (
                                <Select name="expected">
                                    <option value="">Any existing attitude</option>
                                    {attitudes.slice(1).map((a, i) => (
                                        <option key={a} value={i + 1}>
                                            {a}
                                        </option>
                                    ))}
                                </Select>
                            ) : (
                                <Input
                                    type="number"
                                    name="expected"
                                    min={field === 'level' ? 1 : 0}
                                    max={field === 'level' ? 10 : undefined}
                                />
                            )}
                        </Field>
                    )}
                    <div className="sm:col-span-2 rounded-lg bg-zinc-50 p-4 dark:bg-white/5">
                        <Subheading>
                            {ran ? 'Last run' : 'Last release'}: {display(field, current)}
                            {(value !== '' || operation === 'delete') && ` → ${display(field, after)}`}
                        </Subheading>
                        <Text>
                            {!ran || stale
                                ? 'Preview only. The simulation and earlier corrections can change this value.'
                                : 'The next run applies this change after simulation.'}
                        </Text>
                    </div>
                    <Field className="sm:col-span-2">
                        <Label>Reason for correction</Label>
                        <Input name="reason" required />
                    </Field>
                    {Object.values(errors).map((message) => (
                        <p key={message} role="alert" className="text-sm text-red-600 sm:col-span-2">
                            {message}
                        </p>
                    ))}
                    <div>
                        <Button type="submit" disabled={processing}>
                            Record correction
                        </Button>
                    </div>
                </>
            )}
        </Form>
    );
}

export default function Corrections(props: Props) {
    const { turn, stale, entries, skills } = props;
    const [field, setField] = useState<Kind>('silver');
    if (!turn)
        return (
            <AppLayout title="Corrections">
                <Text>Import a game to open the first turn.</Text>
            </AppLayout>
        );
    return (
        <AppLayout title="Corrections">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <div className="flex items-center gap-3">
                    <Subheading>Turn {turn}</Subheading>
                    {stale && <Badge color="amber">Rerun required</Badge>}
                </div>
                <Button outline href="/gamemaster">
                    Turn management
                </Button>
            </div>
            <section className="mt-5 space-y-5 rounded-xl border border-zinc-950/10 p-5 dark:border-white/10">
                <div className="flex flex-wrap gap-2">
                    {(Object.keys(fields) as Kind[]).map((k) => (
                        <Button
                            key={k}
                            {...(field === k ? { color: 'dark/white' as const } : { outline: true as const })}
                            aria-pressed={field === k}
                            onClick={() => setField(k)}
                        >
                            {fields[k]}
                        </Button>
                    ))}
                </div>
                <Text>Choose an entity from the last release. New identities can change on a rerun.</Text>
                <Ruling key={`${turn}-${field}-${entries?.length ?? 0}`} {...props} field={field} />
            </section>
            <Subheading className="mt-8">Correction history</Subheading>
            {!entries?.length && <Text className="mt-2">No corrections recorded.</Text>}
            {entries?.map((e) => (
                <section key={e.id} className="space-y-2 border-b border-zinc-950/10 py-5 dark:border-white/10">
                    <div className="flex flex-wrap items-center gap-3">
                        <Subheading level={3}>
                            Turn {e.turn} · #{e.id} · {fields[e.field]} [{e.entity}]{' '}
                            {e.slot ? (e.field === 'level' ? skills[e.slot] : `toward [${e.slot}]`) : ''}
                        </Subheading>
                        <Badge color={e.voided ? 'zinc' : e.seq ? 'emerald' : 'amber'}>
                            {e.voided ? 'Voided' : e.seq ? `Applied · version ${e.seq}` : 'Pending'}
                        </Badge>
                    </div>
                    <Text className="break-words">
                        {e.operation} {e.value != null && display(e.field, e.value)}
                        {e.expected != null && ` (requires ${display(e.field, e.expected)})`} · {e.reason}
                    </Text>
                    <Text>
                        Recorded by {e.creator} · {new Date(e.created).toLocaleString()}
                    </Text>
                    {e.applied && (
                        <Text>
                            Applied {new Date(e.applied).toLocaleString()} · {display(e.field, e.before)} →{' '}
                            {display(e.field, e.after)}
                        </Text>
                    )}
                    {e.voided ? (
                        <Text>
                            Voided by {e.voider} · {new Date(e.voided).toLocaleString()} · {e.voidReason}
                        </Text>
                    ) : (
                        e.turn === turn && (
                            <details className="text-sm text-zinc-900 dark:text-white">
                                <summary className="cursor-pointer">Void correction</summary>
                                <Form
                                    className="mt-3 flex flex-wrap items-end gap-3"
                                    action={`/gamemaster/corrections/${e.id}`}
                                    method="delete"
                                >
                                    {({ errors, processing }) => (
                                        <>
                                            <Field>
                                                <Label>Reason for voiding</Label>
                                                <Input name="reason" required />
                                            </Field>
                                            <Button color="red" type="submit" disabled={processing}>
                                                Confirm void
                                            </Button>
                                            {errors.reason && <p role="alert">{errors.reason}</p>}
                                        </>
                                    )}
                                </Form>
                            </details>
                        )
                    )}
                </section>
            ))}
        </AppLayout>
    );
}
