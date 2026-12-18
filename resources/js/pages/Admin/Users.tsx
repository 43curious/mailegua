import { router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';

import ConfirmDialog from '@/components/ConfirmDialog';
import { Button, Card, ErrorList, Field, Input, PageHeader, type PageMeta, Pagination, Select } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { t } from '@/lib/i18n';
import { type Role, type User } from '@/types';

export default function Users({ users, roles, pagination }: { users: User[]; roles: Role[]; pagination?: PageMeta }) {
    const { errors, auth } = usePage().props as { errors?: Record<string, string>; auth: { user: User | null } };
    const [creating, setCreating] = useState(false);
    const [removing, setRemoving] = useState<User | null>(null);
    const [sending, setSending] = useState(false);

    return (
        <AppLayout title={t('Usuarios')}>
            <PageHeader title={t('Usuarios')}>
                <Button onClick={() => setCreating(true)}>{t('Nuevo usuario')}</Button>
            </PageHeader>

            {creating && <UserForm roles={roles} onClose={() => setCreating(false)} />}

            {errors && (errors.role || errors.user) && (
                <div className="mb-4">
                    <ErrorList
                        errors={{
                            ...(errors.role ? { role: errors.role } : {}),
                            ...(errors.user ? { user: errors.user } : {}),
                        }}
                    />
                </div>
            )}

            <Card>
                <table className="w-full text-sm">
                    <thead className="bg-stone-50 text-left text-xs text-stone-500">
                        <tr>
                            <th className="px-4 py-2">{t('Nombre')}</th>
                            <th className="px-4 py-2">{t('Correo')}</th>
                            <th className="px-4 py-2">{t('Rol')}</th>
                            <th />
                        </tr>
                    </thead>
                    <tbody>
                        {users.map((user) => (
                            <tr key={user.id} className="border-t border-stone-100">
                                <td className="px-4 py-2 font-medium">{user.name}</td>
                                <td className="px-4 py-2 text-stone-600">{user.email}</td>
                                <td className="px-4 py-1.5">
                                    <select
                                        className="rounded-md border border-transparent bg-transparent py-1 pr-9 pl-2 text-sm hover:border-stone-300"
                                        value={user.role}
                                        aria-label={t('Rol')}
                                        onChange={(e) =>
                                            router.put(
                                                `/admin/users/${user.id}`,
                                                { role: e.target.value },
                                                { preserveScroll: true },
                                            )
                                        }
                                    >
                                        {roles.map((role) => (
                                            <option key={role} value={role}>
                                                {t(role)}
                                            </option>
                                        ))}
                                    </select>
                                </td>
                                <td className="px-4 py-2 text-right">
                                    {user.id !== auth.user?.id && (
                                        <Button variant="ghost" onClick={() => setRemoving(user)}>
                                            {t('Borrar')}
                                        </Button>
                                    )}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </Card>

            <Pagination
                meta={pagination}
                onPage={(page) =>
                    router.get('/admin/users', page > 1 ? { page } : {}, { preserveState: true, preserveScroll: true })
                }
            />

            {removing && (
                <ConfirmDialog
                    title={t('¿Borrar a :name?', { name: removing.name })}
                    word={t('Borrar')}
                    processing={sending}
                    onConfirm={() =>
                        router.delete(`/admin/users/${removing.id}`, {
                            preserveScroll: true,
                            onStart: () => setSending(true),
                            onFinish: () => setSending(false),
                            onSuccess: () => setRemoving(null),
                        })
                    }
                    onClose={() => setRemoving(null)}
                >
                    <p>
                        {t('Se borra la cuenta de :email y ya no podrá entrar. No se puede deshacer.', {
                            email: removing.email,
                        })}
                    </p>
                </ConfirmDialog>
            )}
        </AppLayout>
    );
}

function UserForm({ roles, onClose }: { roles: Role[]; onClose: () => void }) {
    const form = useForm({ name: '', email: '', role: 'ikaslea' as Role, password: '' });

    function submit(e: React.FormEvent) {
        e.preventDefault();
        form.post('/admin/users', { preserveScroll: true, onSuccess: onClose });
    }

    return (
        <Card className="mb-6 p-4">
            <form onSubmit={submit} className="grid gap-3 sm:grid-cols-4 sm:items-end">
                <Field label={t('Nombre')} error={form.errors.name}>
                    <Input value={form.data.name} onChange={(e) => form.setData('name', e.target.value)} required />
                </Field>
                <Field label={t('Correo')} error={form.errors.email}>
                    <Input
                        type="email"
                        value={form.data.email}
                        onChange={(e) => form.setData('email', e.target.value)}
                        required
                    />
                </Field>
                <Field label={t('Rol')} error={form.errors.role}>
                    <Select value={form.data.role} onChange={(e) => form.setData('role', e.target.value as Role)}>
                        {roles.map((role) => (
                            <option key={role} value={role}>
                                {t(role)}
                            </option>
                        ))}
                    </Select>
                </Field>
                <Field label={t('Contraseña')} error={form.errors.password}>
                    <Input
                        type="password"
                        minLength={8}
                        value={form.data.password}
                        onChange={(e) => form.setData('password', e.target.value)}
                        required
                    />
                </Field>
                <div className="flex justify-end gap-2 sm:col-span-4">
                    <Button variant="secondary" onClick={onClose}>
                        {t('Cancelar')}
                    </Button>
                    <Button type="submit" disabled={form.processing}>
                        {t('Guardar')}
                    </Button>
                </div>
            </form>
        </Card>
    );
}
