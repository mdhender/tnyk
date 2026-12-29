import {
    ArrowRightStartOnRectangleIcon,
    BookOpenIcon,
    ChevronUpIcon,
    ClipboardDocumentListIcon,
    CommandLineIcon,
    DocumentTextIcon,
    EnvelopeIcon,
    HomeIcon,
    MapIcon,
    PencilSquareIcon,
    Squares2X2Icon,
    UserIcon,
    UsersIcon,
} from '@heroicons/react/16/solid';
import { Head, router, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { Avatar } from '@/components/catalyst/avatar';
import { Button } from '@/components/catalyst/button';
import {
    Dropdown,
    DropdownButton,
    DropdownDivider,
    DropdownHeader,
    DropdownItem,
    DropdownLabel,
    DropdownMenu,
} from '@/components/catalyst/dropdown';
import { Heading } from '@/components/catalyst/heading';
import { Navbar, NavbarItem, NavbarSection, NavbarSpacer } from '@/components/catalyst/navbar';
import {
    Sidebar,
    SidebarBody,
    SidebarFooter,
    SidebarHeader,
    SidebarHeading,
    SidebarItem,
    SidebarLabel,
    SidebarSection,
    SidebarSpacer,
} from '@/components/catalyst/sidebar';
import { SidebarLayout } from '@/components/catalyst/sidebar-layout';
import { roleLabels, type SharedProps, type User } from '@/types';

type AppLayoutProps = {
    title: string;
    children: ReactNode;
};

function initials(name: string): string {
    const parts = name.trim().split(/\s+/).filter(Boolean);
    if (parts.length === 0) {
        return '?';
    }
    if (parts.length === 1) {
        return parts[0].slice(0, 2).toUpperCase();
    }

    return `${parts[0][0]}${parts[parts.length - 1][0]}`.toUpperCase();
}

function AccountMenu({ user, anchor }: { user: User; anchor: 'top start' | 'bottom end' }) {
    return (
        <DropdownMenu className="min-w-64" anchor={anchor}>
            <DropdownHeader>
                <div className="pr-6">
                    <div className="text-xs text-zinc-500 dark:text-zinc-400">Signed in as</div>
                    <div className="truncate text-sm/6 font-medium text-zinc-900 dark:text-white">{user.email}</div>
                </div>
            </DropdownHeader>
            <DropdownDivider />
            <DropdownItem onClick={() => router.post('/logout')}>
                <ArrowRightStartOnRectangleIcon />
                <DropdownLabel>Log out</DropdownLabel>
            </DropdownItem>
        </DropdownMenu>
    );
}

export default function AppLayout({ title, children }: AppLayoutProps) {
    const page = usePage<SharedProps>();
    const { name, auth } = page.props;
    const toast = page.flash?.toast;
    const pathname = page.url.split('?')[0];
    const user = auth.user;

    return (
        <SidebarLayout
            navbar={
                <Navbar>
                    <NavbarSpacer />
                    {user && (
                        <NavbarSection>
                            <Dropdown>
                                <DropdownButton as={NavbarItem} aria-label="Account menu">
                                    <Avatar
                                        initials={initials(user.name)}
                                        square
                                        className="bg-zinc-900 text-white dark:bg-white dark:text-zinc-900"
                                    />
                                </DropdownButton>
                                <AccountMenu user={user} anchor="bottom end" />
                            </Dropdown>
                        </NavbarSection>
                    )}
                </Navbar>
            }
            sidebar={
                <Sidebar>
                    <SidebarHeader>
                        <SidebarItem href="/">
                            <img src="/favicon.svg" alt="" data-slot="avatar" className="size-6 shrink-0" />
                            <SidebarLabel>{name}</SidebarLabel>
                        </SidebarItem>
                    </SidebarHeader>

                    <SidebarBody>
                        <SidebarSection>
                            <SidebarItem href="/" current={pathname === '/'}>
                                <HomeIcon />
                                <SidebarLabel>Home</SidebarLabel>
                            </SidebarItem>
                            <SidebarItem href="/dashboard" current={pathname === '/dashboard'}>
                                <Squares2X2Icon />
                                <SidebarLabel>Dashboard</SidebarLabel>
                            </SidebarItem>
                            <SidebarItem href="/rulebook.html">
                                <DocumentTextIcon />
                                <SidebarLabel>Rulebook</SidebarLabel>
                            </SidebarItem>
                        </SidebarSection>

                        {auth.can.playGames && (
                            <SidebarSection>
                                <SidebarHeading>Player</SidebarHeading>
                                <SidebarItem href="/player" current={pathname === '/player'}>
                                    <UserIcon />
                                    <SidebarLabel>Player dashboard</SidebarLabel>
                                </SidebarItem>
                                <SidebarItem href="/player/submissions" current={pathname === '/player/submissions'}>
                                    <ClipboardDocumentListIcon />
                                    <SidebarLabel>Orders and designs</SidebarLabel>
                                </SidebarItem>
                                <SidebarItem href="/player/reports" current={pathname === '/player/reports'}>
                                    <BookOpenIcon />
                                    <SidebarLabel>Reports and maps</SidebarLabel>
                                </SidebarItem>
                            </SidebarSection>
                        )}

                        {auth.can.manageGames && (
                            <SidebarSection>
                                <SidebarHeading>Gamemaster</SidebarHeading>
                                <SidebarItem href="/gamemaster" current={pathname === '/gamemaster'}>
                                    <CommandLineIcon />
                                    <SidebarLabel>Turn management</SidebarLabel>
                                </SidebarItem>
                                <SidebarItem href="/gamemaster/map" current={pathname === '/gamemaster/map'}>
                                    <MapIcon />
                                    <SidebarLabel>World map</SidebarLabel>
                                </SidebarItem>
                                <SidebarItem
                                    href="/gamemaster/corrections"
                                    current={pathname === '/gamemaster/corrections'}
                                >
                                    <PencilSquareIcon />
                                    <SidebarLabel>Corrections</SidebarLabel>
                                </SidebarItem>
                            </SidebarSection>
                        )}

                        {auth.can.manageApp && (
                            <SidebarSection>
                                <SidebarHeading>Administration</SidebarHeading>
                                <SidebarItem href="/admin/users" current={pathname.startsWith('/admin/users')}>
                                    <UsersIcon />
                                    <SidebarLabel>Users</SidebarLabel>
                                </SidebarItem>
                                <SidebarItem
                                    href="/admin/invitations"
                                    current={pathname.startsWith('/admin/invitations')}
                                >
                                    <EnvelopeIcon />
                                    <SidebarLabel>Invitations</SidebarLabel>
                                </SidebarItem>
                            </SidebarSection>
                        )}

                        <SidebarSpacer />
                    </SidebarBody>

                    {user && (
                        <SidebarFooter className="max-lg:hidden">
                            <Dropdown>
                                <DropdownButton as={SidebarItem}>
                                    <span className="flex min-w-0 items-center gap-3">
                                        <Avatar
                                            initials={initials(user.name)}
                                            square
                                            className="size-10 bg-zinc-900 text-white dark:bg-white dark:text-zinc-900"
                                        />
                                        <span className="min-w-0">
                                            <span className="block truncate text-sm/5 font-medium text-zinc-950 dark:text-white">
                                                {user.name}
                                            </span>
                                            <span className="block truncate text-xs/5 font-normal text-zinc-500 dark:text-zinc-400">
                                                {roleLabels(user).join(' · ')}
                                            </span>
                                        </span>
                                    </span>
                                    <ChevronUpIcon />
                                </DropdownButton>
                                <AccountMenu user={user} anchor="top start" />
                            </Dropdown>
                        </SidebarFooter>
                    )}
                </Sidebar>
            }
        >
            <Head title={`${title} · ${name}`} />

            {auth.impersonator && user && (
                <div
                    role="status"
                    className="mb-6 flex flex-wrap items-center justify-between gap-4 rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 text-sm text-amber-950 dark:border-amber-500/30 dark:bg-amber-500/10 dark:text-amber-200"
                >
                    <p>
                        {auth.impersonator.name} is impersonating <strong>{user.name}</strong> ({user.email}).
                    </p>
                    <Button color="amber" onClick={() => router.delete('/impersonation')}>
                        Stop impersonating
                    </Button>
                </div>
            )}

            {typeof toast === 'string' && toast.length > 0 && (
                <div
                    role="status"
                    className="mb-6 rounded-lg border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900 dark:border-emerald-500/30 dark:bg-emerald-500/10 dark:text-emerald-200"
                >
                    {toast}
                </div>
            )}

            <Heading className="mb-6">{title}</Heading>

            {children}
        </SidebarLayout>
    );
}
