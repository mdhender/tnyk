import { Form } from '@inertiajs/react';
import { Button } from '@/components/catalyst/button';
import { Checkbox, CheckboxField } from '@/components/catalyst/checkbox';
import { ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Input } from '@/components/catalyst/input';
import GuestLayout from '@/layouts/GuestLayout';

export default function Login() {
    return (
        <GuestLayout title="Sign in" description="Accounts are by invitation only.">
            <Form action="/login" method="post" className="mt-8 grid gap-6">
                {({ errors, processing }) => (
                    <>
                        <Field>
                            <Label>Email</Label>
                            <Input
                                name="email"
                                type="email"
                                required
                                autoFocus
                                autoComplete="email"
                                invalid={Boolean(errors.email)}
                            />
                            {errors.email && <ErrorMessage>{errors.email}</ErrorMessage>}
                        </Field>

                        <Field>
                            <Label>Password</Label>
                            <Input
                                name="password"
                                type="password"
                                required
                                autoComplete="current-password"
                                invalid={Boolean(errors.password)}
                            />
                            {errors.password && <ErrorMessage>{errors.password}</ErrorMessage>}
                        </Field>

                        <CheckboxField>
                            <Checkbox name="remember" value="true" />
                            <Label>Remember me</Label>
                        </CheckboxField>

                        <Button type="submit" className="w-full" disabled={processing}>
                            {processing ? 'Signing in…' : 'Sign in'}
                        </Button>
                    </>
                )}
            </Form>
        </GuestLayout>
    );
}
