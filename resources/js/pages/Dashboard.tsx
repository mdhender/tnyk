import { usePage } from '@inertiajs/react';
import { Button } from '@/components/catalyst/button';
import { Subheading } from '@/components/catalyst/heading';
import { Text } from '@/components/catalyst/text';
import { RoleBadges } from '@/components/RoleBadges';
import AppLayout from '@/layouts/AppLayout';
import type { SharedProps } from '@/types';

function Panel({ title, children }: { title: string; children: React.ReactNode }) {
    return (
        <section className="rounded-xl border border-zinc-950/10 p-6 dark:border-white/10">
            <Subheading>{title}</Subheading>
            {children}
        </section>
    );
}

export default function Dashboard() {
    const { auth } = usePage<SharedProps>().props;
    const user = auth.user;

    if (!user) {
        return null;
    }

    return (
        <AppLayout title="Dashboard">
            <div className="flex flex-wrap items-center gap-3">
                <Text>Signed in as {user.name}</Text>
                <RoleBadges roles={user} />
            </div>

            <div className="mt-8 grid gap-6 sm:grid-cols-2 xl:grid-cols-3">
                {auth.can.manageApp && (
                    <Panel title="Administration">
                        <Text className="mt-2">Invite people, assign their roles, and impersonate accounts.</Text>
                        <div className="mt-4 flex flex-wrap gap-3">
                            <Button outline href="/admin/users">
                                Users
                            </Button>
                            <Button outline href="/admin/invitations">
                                Invitations
                            </Button>
                        </div>
                    </Panel>
                )}

                {auth.can.manageGames && (
                    <Panel title="Gamemaster">
                        <Text className="mt-2">Check the latest release and the status of the current run.</Text>
                        <Button className="mt-4" outline href="/gamemaster">
                            Gamemaster dashboard
                        </Button>
                    </Panel>
                )}

                {auth.can.playGames && (
                    <Panel title="Player">
                        <Text className="mt-2">Check the open turn for orders and the latest released turn.</Text>
                        <Button className="mt-4" outline href="/player">
                            Player dashboard
                        </Button>
                    </Panel>
                )}
            </div>
        </AppLayout>
    );
}
