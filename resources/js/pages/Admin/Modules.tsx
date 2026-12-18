import { Link, useForm } from '@inertiajs/react';
import { useState } from 'react';

import { Button, Card, Field, Input, PageHeader } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { t } from '@/lib/i18n';
import { type Module } from '@/types';

type Row = Module & { reservations: number };

export default function Modules({ modules }: { modules: Row[] }) {
    const [editing, setEditing] = useState<Row | 'new' | null>(null);

    return (
        <AppLayout title={t('Módulos')}>
            <PageHeader title={t('Módulos')}>
                <Button onClick={() => setEditing('new')}>{t('Nuevo módulo')}</Button>
            </PageHeader>

            <p className="mb-4 max-w-2xl text-sm text-stone-600">
                {t(
                    'Esta es la lista cerrada de módulos que se puede elegir al reservar. Un módulo desactivado deja de ofrecerse, pero sus reservas lo conservan.',
                )}
            </p>

            {editing && (
                <ModuleForm
                    key={editing === 'new' ? 'new' : editing.id}
                    module={editing === 'new' ? null : editing}
                    onClose={() => setEditing(null)}
                />
            )}

            <Card>
                <table className="w-full text-sm">
                    <thead className="bg-stone-50 text-left text-xs text-stone-500">
                        <tr>
                            <th className="px-4 py-2">{t('Código')}</th>
                            <th className="px-4 py-2">{t('Nombre')}</th>
                            <th className="px-4 py-2">{t('Reservas')}</th>
                            <th className="px-4 py-2">{t('Activo')}</th>
                            <th />
                        </tr>
                    </thead>
                    <tbody>
                        {modules.map((module) => (
                            <tr
                                key={module.id}
                                className={`border-t border-stone-100 ${module.active ? '' : 'text-stone-400'}`}
                            >
                                <td className="px-4 py-2 font-medium">{module.code}</td>
                                <td className="px-4 py-2">{module.name}</td>
                                <td className="px-4 py-2">
                                    <Link
                                        href={`/?tab=all&module=${module.id}`}
                                        className="text-brand-700 hover:underline"
                                    >
                                        {module.reservations}
                                    </Link>
                                </td>
                                <td className="px-4 py-2">{module.active ? '✓' : ''}</td>
                                <td className="px-4 py-2 text-right">
                                    <Button variant="ghost" onClick={() => setEditing(module)}>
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

function ModuleForm({ module, onClose }: { module: Module | null; onClose: () => void }) {
    const form = useForm({
        code: module?.code ?? '',
        name: module?.name ?? '',
        active: module?.active ?? true,
    });

    function submit(e: React.FormEvent) {
        e.preventDefault();
        form.transform((data) => ({ ...data, name: data.name || null }));
        const options = { preserveScroll: true, onSuccess: onClose };
        if (module) {
            form.put(`/admin/modules/${module.id}`, options);
        } else {
            form.post('/admin/modules', options);
        }
    }

    return (
        <Card className="mb-6 p-4">
            <form onSubmit={submit} className="grid gap-3 sm:grid-cols-[10rem_1fr_auto] sm:items-end">
                <Field label={t('Código')} error={form.errors.code}>
                    <Input
                        placeholder="IKO 4.5"
                        value={form.data.code}
                        onChange={(e) => form.setData('code', e.target.value)}
                        required
                    />
                </Field>
                <Field label={t('Nombre (opcional)')} error={form.errors.name}>
                    <Input value={form.data.name} onChange={(e) => form.setData('name', e.target.value)} />
                </Field>
                <label className="flex items-center gap-2 pb-2 text-sm">
                    <input
                        type="checkbox"
                        className="accent-brand-600"
                        checked={form.data.active}
                        onChange={(e) => form.setData('active', e.target.checked)}
                    />
                    {t('Activo')}
                </label>
                <div className="flex justify-end gap-2 sm:col-span-3">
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
