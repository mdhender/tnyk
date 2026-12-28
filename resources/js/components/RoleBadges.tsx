import { Badge } from '@/components/catalyst/badge';
import { roleOptions, type Roles } from '@/types';

export function RoleBadges({ roles }: { roles: Roles }) {
    return (
        <span className="flex flex-wrap gap-1.5">
            {roleOptions
                .filter((option) => roles[option.field])
                .map((option) => (
                    <Badge key={option.field} color={option.color}>
                        {option.label}
                    </Badge>
                ))}
        </span>
    );
}
