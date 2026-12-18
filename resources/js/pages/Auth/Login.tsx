import { Form, Head } from '@inertiajs/react';

import { Button, Field, Input } from '@/components/ui';
import { t } from '@/lib/i18n';

export default function Login() {
    return (
        <div className="grid min-h-screen place-items-center px-4">
            <Head title={t('Iniciar sesión')} />

            <div className="w-full max-w-sm">
                <div className="mb-8 text-center">
                    <span className="mx-auto mb-3 grid size-12 place-items-center rounded-xl bg-brand-600 text-xl font-semibold text-white">
                        M
                    </span>
                    <h1 className="text-2xl font-semibold tracking-tight">Maileguak</h1>
                    <p className="mt-1 text-sm text-stone-500">
                        {t('Préstamo de material audiovisual y reserva de aulas')}
                    </p>
                </div>

                <Form
                    action="/login"
                    method="post"
                    className="flex flex-col gap-4 rounded-lg border border-stone-200 bg-white p-6 shadow-xs"
                >
                    {({ errors, processing }) => (
                        <>
                            <Field label={t('Correo')} error={errors.email}>
                                <Input type="email" name="email" autoComplete="username" required autoFocus />
                            </Field>
                            <Field label={t('Contraseña')} error={errors.password}>
                                <Input type="password" name="password" autoComplete="current-password" required />
                            </Field>
                            <label className="flex items-center gap-2 text-sm text-stone-600">
                                <input type="checkbox" name="remember" value="1" className="accent-brand-600" />
                                {t('Recordarme')}
                            </label>
                            <Button type="submit" disabled={processing}>
                                {t('Entrar')}
                            </Button>
                        </>
                    )}
                </Form>
            </div>
        </div>
    );
}
