import { Form, router, usePage } from '@inertiajs/react';
import { Button } from '@/components/catalyst/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import { Text } from '@/components/catalyst/text';
import { RoleCheckboxes } from '@/components/RoleCheckboxes';
import AppLayout from '@/layouts/AppLayout';
import type { SharedProps, User } from '@/types';

type UsersIndexProps = {
    users: User[];
};

export default function Index({ users }: UsersIndexProps) {
    const { auth } = usePage<SharedProps>().props;

    return (
        <AppLayout title="Users">
            <div className="flex flex-wrap items-center justify-between gap-4">
                <Text>Assign roles and impersonate accounts that aren't administrators.</Text>
                <Button href="/admin/invitations">Invite user</Button>
            </div>

            <Table className="mt-6" dense>
                <TableHead>
                    <TableRow>
                        <TableHeader>Name</TableHeader>
                        <TableHeader>Email</TableHeader>
                        <TableHeader>Roles</TableHeader>
                        <TableHeader>
                            <span className="sr-only">Actions</span>
                        </TableHeader>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {users.map((user) => (
                        <TableRow key={user.id}>
                            <TableCell className="font-medium">
                                {user.name}
                                {auth.user?.id === user.id && <span className="ml-2 text-zinc-500">(you)</span>}
                            </TableCell>
                            <TableCell className="text-zinc-500">{user.email}</TableCell>
                            <TableCell>
                                <Form
                                    action={`/admin/users/${user.id}`}
                                    method="patch"
                                    options={{ preserveScroll: true }}
                                >
                                    {({ errors, processing }) => (
                                        <>
                                            <div className="flex flex-wrap items-center gap-x-6 gap-y-2">
                                                <RoleCheckboxes defaults={user} />
                                                <Button type="submit" plain disabled={processing}>
                                                    Save
                                                </Button>
                                            </div>
                                            {errors.roles && (
                                                <p
                                                    role="alert"
                                                    className="mt-2 text-sm/6 text-red-600 dark:text-red-500"
                                                >
                                                    {errors.roles}
                                                </p>
                                            )}
                                        </>
                                    )}
                                </Form>
                            </TableCell>
                            <TableCell className="text-right">
                                {!user.is_administrator && !auth.impersonator && (
                                    <Button
                                        outline
                                        onClick={() => router.post(`/admin/users/${user.id}/impersonation`)}
                                    >
                                        Impersonate
                                    </Button>
                                )}
                            </TableCell>
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
        </AppLayout>
    );
}
