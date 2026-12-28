import { Form, router } from '@inertiajs/react';
import { Button } from '@/components/catalyst/button';
import { ErrorMessage, Field, Fieldset, Label, Legend } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import { Text } from '@/components/catalyst/text';
import { RoleBadges } from '@/components/RoleBadges';
import { RoleCheckboxes } from '@/components/RoleCheckboxes';
import AppLayout from '@/layouts/AppLayout';
import type { Invitation } from '@/types';

type InvitationsIndexProps = {
    invitations: Invitation[];
};

function formatDate(value: string): string {
    return new Date(value).toLocaleDateString(undefined, { dateStyle: 'medium' });
}

export default function Index({ invitations }: InvitationsIndexProps) {
    const now = Date.now();

    return (
        <AppLayout title="Invitations">
            <section className="rounded-xl border border-zinc-950/10 p-6 dark:border-white/10">
                <Subheading>Invite a user</Subheading>
                <Text className="mt-1">They get an email with a link to set their name and password.</Text>

                <Form action="/admin/invitations" method="post" resetOnSuccess className="mt-6 grid max-w-xl gap-6">
                    {({ errors, processing }) => (
                        <>
                            <Field>
                                <Label>Email</Label>
                                <Input name="email" type="email" required invalid={Boolean(errors.email)} />
                                {errors.email && <ErrorMessage>{errors.email}</ErrorMessage>}
                            </Field>

                            <Fieldset>
                                <Legend>Roles</Legend>
                                <RoleCheckboxes
                                    defaults={{ is_player: true }}
                                    className="mt-3 flex flex-wrap gap-x-6 gap-y-2"
                                />
                                {errors.roles && (
                                    <p role="alert" className="mt-2 text-sm/6 text-red-600 dark:text-red-500">
                                        {errors.roles}
                                    </p>
                                )}
                            </Fieldset>

                            <div>
                                <Button type="submit" disabled={processing}>
                                    {processing ? 'Sending…' : 'Send invitation'}
                                </Button>
                            </div>
                        </>
                    )}
                </Form>
            </section>

            <Subheading className="mt-10">Pending invitations</Subheading>

            {invitations.length === 0 ? (
                <Text className="mt-2">No pending invitations.</Text>
            ) : (
                <Table className="mt-4" dense>
                    <TableHead>
                        <TableRow>
                            <TableHeader>Email</TableHeader>
                            <TableHeader>Roles</TableHeader>
                            <TableHeader>Invited by</TableHeader>
                            <TableHeader>Expires</TableHeader>
                            <TableHeader>
                                <span className="sr-only">Actions</span>
                            </TableHeader>
                        </TableRow>
                    </TableHead>
                    <TableBody>
                        {invitations.map((invitation) => (
                            <TableRow key={invitation.id}>
                                <TableCell className="font-medium">{invitation.email}</TableCell>
                                <TableCell>
                                    <RoleBadges roles={invitation} />
                                </TableCell>
                                <TableCell className="text-zinc-500">{invitation.inviter?.name ?? '—'}</TableCell>
                                <TableCell className="text-zinc-500">
                                    {new Date(invitation.expires_at).getTime() <= now
                                        ? 'Expired'
                                        : formatDate(invitation.expires_at)}
                                </TableCell>
                                <TableCell className="text-right">
                                    <Button
                                        outline
                                        onClick={() =>
                                            router.delete(`/admin/invitations/${invitation.id}`, {
                                                preserveScroll: true,
                                            })
                                        }
                                    >
                                        Revoke
                                    </Button>
                                </TableCell>
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
            )}
        </AppLayout>
    );
}
