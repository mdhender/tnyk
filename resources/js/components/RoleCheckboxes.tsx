import { Checkbox, CheckboxField } from '@/components/catalyst/checkbox';
import { Label } from '@/components/catalyst/fieldset';
import { roleOptions, type Roles } from '@/types';

type RoleCheckboxesProps = {
    defaults?: Partial<Roles>;
    className?: string;
};

export function RoleCheckboxes({ defaults = {}, className }: RoleCheckboxesProps) {
    return (
        <div className={className ?? 'flex flex-wrap gap-x-6 gap-y-2'}>
            {roleOptions.map((option) => (
                <CheckboxField key={option.field}>
                    <Checkbox name={option.field} value="true" defaultChecked={defaults[option.field] ?? false} />
                    <Label>{option.label}</Label>
                </CheckboxField>
            ))}
        </div>
    );
}
