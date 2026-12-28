export type Roles = {
    is_administrator: boolean;
    is_gamemaster: boolean;
    is_player: boolean;
};

export type User = Roles & {
    id: number;
    name: string;
    email: string;
    email_verified_at: string | null;
    created_at: string;
    updated_at: string;
};

export type Invitation = Roles & {
    id: number;
    email: string;
    invited_by: number;
    expires_at: string;
    accepted_at: string | null;
    created_at: string;
    updated_at: string;
    inviter?: User | null;
};

export type SharedProps = {
    name: string;
    status?: string | null;
    auth: {
        user: User | null;
        impersonator: User | null;
        can: {
            manageApp: boolean;
            manageGames: boolean;
            playGames: boolean;
        };
    };
};

export const roleOptions = [
    { field: 'is_administrator', label: 'Administrator', color: 'red' },
    { field: 'is_gamemaster', label: 'Gamemaster', color: 'amber' },
    { field: 'is_player', label: 'Player', color: 'emerald' },
] as const;

export function roleLabels(roles: Roles): string[] {
    return roleOptions.filter((option) => roles[option.field]).map((option) => option.label);
}
