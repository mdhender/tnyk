import { Form } from '@inertiajs/react';
import { Button } from '@/components/catalyst/button';
import { ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Input } from '@/components/catalyst/input';
import { Strong } from '@/components/catalyst/text';
import GuestLayout from '@/layouts/GuestLayout';
import { roleLabels, type Roles } from '@/types';

type AcceptProps = {
    token: string;
    email: string;
    roles: Roles;
};

export default function Accept({ token, email, roles }: AcceptProps) {
    return (
        <GuestLayout
            title="Accept your invitation"
            description={
                <>
                    <Strong>{email}</Strong> was invited as {roleLabels(roles).join(' and ').toLowerCase()}.
                </>
            }
        >
            <Form action={`/invitations/${token}`} method="post" className="mt-8 grid gap-6">
                {({ errors, processing }) => (
                    <>
                        <Field>
                            <Label>Name</Label>
                            <Input name="name" required autoFocus autoComplete="name" invalid={Boolean(errors.name)} />
                            {errors.name && <ErrorMessage>{errors.name}</ErrorMessage>}
                        </Field>

                        <Field>
                            <Label>Password</Label>
                            <Input
                                name="password"
                                type="password"
                                required
                                minLength={8}
                                autoComplete="new-password"
                                invalid={Boolean(errors.password)}
                            />
                            {errors.password && <ErrorMessage>{errors.password}</ErrorMessage>}
                        </Field>

                        <Field>
                            <Label>Confirm password</Label>
                            <Input
                                name="password_confirmation"
                                type="password"
                                required
                                minLength={8}
                                autoComplete="new-password"
                            />
                        </Field>

                        <Button type="submit" className="w-full" disabled={processing}>
                            {processing ? 'Creating account…' : 'Create account'}
                        </Button>
                    </>
                )}
            </Form>
        </GuestLayout>
    );
}
