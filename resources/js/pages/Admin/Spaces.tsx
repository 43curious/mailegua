import { useForm } from '@inertiajs/react';
import { useState } from 'react';

import { Button, Card, Field, Input, PageHeader } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { t } from '@/lib/i18n';
import { type Space } from '@/types';

export default function Spaces({ spaces }: { spaces: Space[] }) {
    const [editing, setEditing] = useState<Space | 'new' | null>(null);

    return (
        <AppLayout title={t('Espacios')}>
            <PageHeader title={t('Espacios')}>
                <Button onClick={() => setEditing('new')}>{t('Nuevo espacio')}</Button>
            </PageHeader>

            {editing && (
                <SpaceForm
                    key={editing === 'new' ? 'new' : editing.id}
                    space={editing === 'new' ? null : editing}
                    onClose={() => setEditing(null)}
                />
            )}

            <Card>
                <table className="w-full text-sm">
                    <thead className="bg-stone-50 text-left text-xs text-stone-500">
                        <tr>
                            <th className="px-4 py-2">{t('Nombre')}</th>
                            <th className="px-4 py-2">{t('Tipo')}</th>
                            <th className="px-4 py-2">{t('Ubicación')}</th>
                            <th className="px-4 py-2">{t('Capacidad')}</th>
                            <th className="px-4 py-2">{t('Requiere aprobación')}</th>
                            <th className="px-4 py-2">{t('Activo')}</th>
                            <th />
                        </tr>
                    </thead>
                    <tbody>
                        {spaces.map((space) => (
                            <tr key={space.id} className="border-t border-stone-100">
                                <td className="px-4 py-2 font-medium">{space.name}</td>
                                <td className="px-4 py-2">{space.kind}</td>
                                <td className="px-4 py-2">{space.location}</td>
                                <td className="px-4 py-2">{space.capacity}</td>
                                <td className="px-4 py-2">{space.requires_approval ? '✓' : ''}</td>
                                <td className="px-4 py-2">{space.active ? '✓' : ''}</td>
                                <td className="px-4 py-2 text-right">
                                    <Button variant="ghost" onClick={() => setEditing(space)}>
                                        {t('Editar')}
                                    </Button>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </Card>
        </AppLayout>
    );
}

function SpaceForm({ space, onClose }: { space: Space | null; onClose: () => void }) {
    const form = useForm({
        name: space?.name ?? '',
        kind: space?.kind ?? '',
        location: space?.location ?? '',
        capacity: space?.capacity ?? 0,
        description: space?.description ?? '',
        requires_approval: space?.requires_approval ?? false,
        active: space?.active ?? true,
    });

    function submit(e: React.FormEvent) {
        e.preventDefault();
        form.transform((data) => ({ ...data, location: data.location || null, description: data.description || null }));
        const options = { preserveScroll: true, onSuccess: onClose };
        if (space) {
            form.put(`/admin/spaces/${space.id}`, options);
        } else {
            form.post('/admin/spaces', options);
        }
    }

    return (
        <Card className="mb-6 p-4">
            <form onSubmit={submit} className="grid gap-3 sm:grid-cols-2">
                <Field label={t('Nombre')} error={form.errors.name}>
                    <Input value={form.data.name} onChange={(e) => form.setData('name', e.target.value)} required />
                </Field>
                <Field label={t('Tipo')} error={form.errors.kind}>
                    <Input value={form.data.kind} onChange={(e) => form.setData('kind', e.target.value)} required />
                </Field>
                <Field label={t('Ubicación')} error={form.errors.location}>
                    <Input value={form.data.location} onChange={(e) => form.setData('location', e.target.value)} />
                </Field>
                <Field label={t('Capacidad')} error={form.errors.capacity}>
                    <Input
                        type="number"
                        min={0}
                        value={form.data.capacity}
                        onChange={(e) => form.setData('capacity', Number(e.target.value))}
                    />
                </Field>
                <div className="sm:col-span-2">
                    <Field label={t('Descripción')} error={form.errors.description}>
                        <Input
                            value={form.data.description}
                            onChange={(e) => form.setData('description', e.target.value)}
                        />
                    </Field>
                </div>
                <label className="flex items-center gap-2 text-sm">
                    <input
                        type="checkbox"
                        className="accent-brand-600"
                        checked={form.data.requires_approval}
                        onChange={(e) => form.setData('requires_approval', e.target.checked)}
                    />
                    {t('Requiere aprobación')}
                </label>
                <label className="flex items-center gap-2 text-sm">
                    <input
                        type="checkbox"
                        className="accent-brand-600"
                        checked={form.data.active}
                        onChange={(e) => form.setData('active', e.target.checked)}
                    />
                    {t('Activo')}
                </label>
                <div className="flex justify-end gap-2 sm:col-span-2">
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
