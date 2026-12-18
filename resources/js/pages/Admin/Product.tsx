import { Link, router, useForm, usePage } from '@inertiajs/react';
import { ArrowLeft, ChevronDown, Package, Plus, RotateCcw, Trash2 } from 'lucide-react';
import { useEffect, useState } from 'react';

import ComponentEditor from '@/components/ComponentEditor';
import ConfirmDialog from '@/components/ConfirmDialog';
import StatusBadge from '@/components/StatusBadge';
import { Button, Card, ErrorList, Field, Input, Select } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { componentSummary } from '@/lib/components';
import { t } from '@/lib/i18n';
import { type Item, type ItemStatus, type Product } from '@/types';

interface Props {
    product: Product;
    statuses: ItemStatus[];
    categories: string[];
    /** How many reservations each unit (by id) appears in. */
    bookings: Record<string, number>;
}

const unitNumber = (number: number) => String(number).padStart(2, '0');

export default function ProductEdit({ product, statuses, categories, bookings }: Props) {
    const isAdmin = usePage().props.auth.user?.role === 'admin';
    const items = product.items ?? [];
    const available = items.filter((item) => item.status === 'available').length;
    // Every component name in use for this product, to suggest when filling in another unit.
    const suggestions = [...(product.components ?? []), ...items.flatMap((item) => item.components ?? [])];

    const [open, setOpen] = useState<number[]>(() => {
        const id = Number(window.location.hash.replace('#unit-', ''));

        return id ? [id] : [];
    });
    const toggle = (id: number) => setOpen((ids) => (ids.includes(id) ? ids.filter((x) => x !== id) : [...ids, id]));
    const [adding, setAdding] = useState(false);

    function addUnit() {
        const number = Math.max(0, ...items.map((item) => item.number)) + 1;
        router.post(
            '/admin/items',
            { product_id: product.id, number, components: product.components ?? [], status: 'available' },
            {
                preserveScroll: true,
                onStart: () => setAdding(true),
                onFinish: () => setAdding(false),
                onSuccess: (page) => {
                    const created = ((page.props.product as Product).items ?? []).find(
                        (item) => item.number === number,
                    );
                    if (created) {
                        setOpen((ids) => [...ids, created.id]);
                    }
                },
            },
        );
    }

    return (
        <AppLayout title={product.name}>
            <Link
                href="/admin/products"
                className="mb-3 inline-flex items-center gap-1 text-sm text-stone-500 hover:text-stone-800"
            >
                <ArrowLeft className="size-4" aria-hidden />
                {t('Inventario')}
            </Link>
            <div className="mb-6 flex flex-wrap items-end justify-between gap-3">
                <div>
                    <p className="text-xs font-medium tracking-wide text-stone-500 uppercase">{product.category}</p>
                    <h1 className="text-2xl font-semibold tracking-tight">{product.name}</h1>
                </div>
                <p className="text-sm text-stone-500">
                    {t(':free de :total libres', { free: available, total: items.length })}
                </p>
            </div>

            <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]">
                <ProductDetails
                    product={product}
                    categories={categories}
                    suggestions={suggestions}
                    booked={items.filter((item) => (bookings[item.id] ?? 0) > 0).length}
                />

                <section className="flex flex-col gap-3">
                    <div className="flex items-center gap-3">
                        <h2 className="font-semibold">
                            {t('Unidades')} <span className="font-normal text-stone-400">{items.length}</span>
                        </h2>
                        <Button variant="secondary" className="ml-auto" disabled={adding} onClick={addUnit}>
                            <Plus className="size-4" aria-hidden />
                            {t('Añadir unidad')}
                        </Button>
                    </div>

                    {items.length === 0 && (
                        <p className="rounded-lg border border-dashed border-stone-300 p-6 text-center text-sm text-stone-500">
                            {t('Este material aún no tiene unidades.')}
                        </p>
                    )}

                    {items.map((item) => (
                        <UnitCard
                            key={item.id}
                            product={product}
                            item={item}
                            statuses={statuses}
                            isAdmin={isAdmin}
                            suggestions={suggestions}
                            open={open.includes(item.id)}
                            onToggle={() => toggle(item.id)}
                            bookings={bookings[item.id] ?? 0}
                        />
                    ))}
                </section>
            </div>
        </AppLayout>
    );
}

function ProductDetails({
    product,
    categories,
    suggestions,
    booked,
}: {
    product: Product;
    categories: string[];
    suggestions: string[];
    /** How many of its units appear in reservations. */
    booked: number;
}) {
    const [asking, setAsking] = useState(false);
    const form = useForm({
        name: product.name,
        category: product.category,
        description: product.description ?? '',
        components: product.components ?? [],
        requires_approval: product.requires_approval,
    });

    function submit(e: React.FormEvent) {
        e.preventDefault();
        form.transform((data) => ({ ...data, description: data.description || null }));
        form.put(`/admin/products/${product.id}`, { preserveScroll: true, onSuccess: () => form.setDefaults() });
    }

    const units = product.items?.length ?? 0;

    return (
        <Card className="p-5">
            <form onSubmit={submit} className="flex flex-col gap-4">
                <h2 className="flex items-center gap-2 font-semibold">
                    <Package className="size-4 text-brand-600" aria-hidden />
                    {t('Material')}
                </h2>
                <Field label={t('Nombre')} error={form.errors.name}>
                    <Input value={form.data.name} onChange={(e) => form.setData('name', e.target.value)} required />
                </Field>
                <Field label={t('Categoría')} error={form.errors.category}>
                    <Input
                        list="categories"
                        value={form.data.category}
                        onChange={(e) => form.setData('category', e.target.value)}
                        required
                    />
                    <datalist id="categories">
                        {categories.map((category) => (
                            <option key={category} value={category} />
                        ))}
                    </datalist>
                </Field>
                <Field label={t('Descripción')} error={form.errors.description}>
                    <textarea
                        rows={2}
                        value={form.data.description}
                        onChange={(e) => form.setData('description', e.target.value)}
                        className="w-full rounded-md border border-stone-300 bg-white px-3 py-2 text-sm shadow-xs outline-none focus:border-brand-500 focus:ring-2 focus:ring-brand-100"
                    />
                </Field>
                <div className="flex flex-col gap-1 text-sm">
                    <span className="font-medium text-stone-700">{t('Componentes por defecto')}</span>
                    <span className="text-xs text-stone-500">
                        {t('Una unidad nueva empieza con estos; luego cada unidad puede tener los suyos.')}
                    </span>
                    <ComponentEditor
                        value={form.data.components}
                        onChange={(components) => form.setData('components', components)}
                        suggestions={suggestions}
                    />
                </div>
                <label className="flex items-center gap-2 text-sm">
                    <input
                        type="checkbox"
                        className="size-4 accent-brand-600"
                        checked={form.data.requires_approval}
                        onChange={(e) => form.setData('requires_approval', e.target.checked)}
                    />
                    {t('Requiere aprobación siempre')}
                </label>
                <ErrorList errors={form.errors as Record<string, string>} />
                <div className="flex items-center gap-2 border-t border-stone-100 pt-4">
                    <Button variant="ghost" className="text-red-700" onClick={() => setAsking(true)}>
                        <Trash2 className="size-4" aria-hidden />
                        {t('Borrar')}
                    </Button>
                    <Button type="submit" className="ml-auto" disabled={form.processing || !form.isDirty}>
                        {t('Guardar')}
                    </Button>
                </div>
            </form>

            {asking &&
                (booked > 0 ? (
                    <ConfirmDialog
                        title={t('No se puede borrar :name', { name: product.name })}
                        onClose={() => setAsking(false)}
                    >
                        <p>
                            {t(
                                ':count de sus unidades aparecen en reservas, y borrarlo se llevaría ese historial. Retira las unidades que ya no se usan: dejan de poder reservarse y el historial se conserva.',
                                { count: booked },
                            )}
                        </p>
                    </ConfirmDialog>
                ) : (
                    <ConfirmDialog
                        title={t('¿Borrar :name?', { name: product.name })}
                        word={t('Borrar')}
                        processing={form.processing}
                        onConfirm={() => form.delete(`/admin/products/${product.id}`)}
                        onClose={() => setAsking(false)}
                    >
                        <p>
                            {units > 0
                                ? t(
                                      'Se borran el material y sus :count unidades, con sus componentes. No se puede deshacer.',
                                      {
                                          count: units,
                                      },
                                  )
                                : t('Se borra el material. No se puede deshacer.')}
                        </p>
                    </ConfirmDialog>
                ))}
        </Card>
    );
}

function UnitCard({
    product,
    item,
    statuses,
    isAdmin,
    suggestions,
    open,
    onToggle,
    bookings,
}: {
    product: Product;
    item: Item;
    statuses: ItemStatus[];
    isAdmin: boolean;
    suggestions: string[];
    open: boolean;
    onToggle: () => void;
    bookings: number;
}) {
    const [asking, setAsking] = useState(false);
    const [deleting, setDeleting] = useState(false);
    const itemSnapshot = {
        product_id: product.id,
        number: item.number,
        code: item.code,
        serial_number: item.serial_number ?? '',
        purchased_on: item.purchased_on ?? '',
        components: item.components ?? [],
        status: item.status,
        notes: item.notes ?? '',
        label_damaged: !!item.label_damaged_at,
    };
    const form = useForm(itemSnapshot);
    const itemKey = JSON.stringify(itemSnapshot);
    useEffect(() => {
        form.setDefaults(itemSnapshot);
        form.setData(itemSnapshot);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [itemKey]);
    const summary = componentSummary(item.components);

    function submit(e: React.FormEvent) {
        e.preventDefault();
        form.transform((data) => ({
            ...data,
            code: data.code || null,
            serial_number: data.serial_number || null,
            purchased_on: data.purchased_on || null,
            notes: data.notes || null,
        }));
        form.put(`/admin/items/${item.id}`, { preserveScroll: true, onSuccess: () => form.setDefaults() });
    }

    const name = `${product.name} ${unitNumber(item.number)}`;
    const destroy = () =>
        router.delete(`/admin/items/${item.id}`, {
            preserveScroll: true,
            onStart: () => setDeleting(true),
            onFinish: () => setDeleting(false),
            onSuccess: () => setAsking(false),
        });

    // The unit as the dialog shows it, so it is clear which one is going.
    const preview = (
        <div className="flex items-start gap-3 rounded-lg border border-stone-200 bg-stone-50 p-3">
            <span className="rounded-md bg-white px-2 py-1 font-mono text-sm font-semibold text-stone-800 shadow-xs">
                {unitNumber(item.number)}
            </span>
            <span className="min-w-0 grow">
                <span className="flex flex-wrap items-center gap-2">
                    <span className="font-medium text-stone-900">{product.name}</span>
                    <span className="font-mono text-xs text-stone-500">{item.code}</span>
                    <StatusBadge status={item.status} />
                </span>
                <span className="mt-0.5 block text-xs text-stone-500">{summary || t('Sin componentes.')}</span>
            </span>
        </div>
    );

    return (
        <Card className={`overflow-hidden ${open ? 'ring-1 ring-brand-200' : ''}`}>
            <button
                type="button"
                id={`unit-${item.id}`}
                onClick={onToggle}
                aria-expanded={open}
                className="flex w-full items-center gap-3 px-4 py-3 text-left hover:bg-stone-50"
            >
                <span className="rounded-md bg-brand-50 px-2 py-1 font-mono text-sm font-semibold text-brand-800">
                    {unitNumber(item.number)}
                </span>
                <span className="min-w-0 grow">
                    <span className="flex flex-wrap items-center gap-2">
                        <span className="font-mono text-xs text-stone-500">{item.code}</span>
                        <StatusBadge status={item.status} />
                        {item.label_damaged_at && <DamagedLabel />}
                    </span>
                    <span className="mt-0.5 block truncate text-xs text-stone-500">
                        {summary || t('Sin componentes.')}
                    </span>
                </span>
                <span className="text-xs whitespace-nowrap text-stone-400">
                    {t(':count componentes', { count: item.components?.length ?? 0 })}
                </span>
                <ChevronDown
                    className={`size-4 shrink-0 text-stone-400 transition-transform ${open ? 'rotate-180' : ''}`}
                    aria-hidden
                />
            </button>

            {open && (
                <form onSubmit={submit} className="flex flex-col gap-4 border-t border-stone-100 p-4">
                    <div className="grid gap-3 sm:grid-cols-3">
                        <Field label={t('Número')} error={form.errors.number}>
                            <Input
                                type="number"
                                min={1}
                                value={form.data.number}
                                onChange={(e) => form.setData('number', Number(e.target.value))}
                            />
                        </Field>
                        <Field label={t('Código')} error={form.errors.code}>
                            <Input
                                value={form.data.code}
                                onChange={(e) => form.setData('code', e.target.value.toUpperCase())}
                            />
                        </Field>
                        <Field label={t('Estado')} error={form.errors.status}>
                            <Select
                                value={form.data.status}
                                onChange={(e) => form.setData('status', e.target.value as ItemStatus)}
                            >
                                {statuses.map((status) => (
                                    <option key={status} value={status}>
                                        {t(status)}
                                    </option>
                                ))}
                            </Select>
                        </Field>
                        {isAdmin && (
                            <>
                                <Field label={t('Número de serie')} error={form.errors.serial_number}>
                                    <Input
                                        value={form.data.serial_number}
                                        onChange={(e) => form.setData('serial_number', e.target.value)}
                                    />
                                </Field>
                                <Field label={t('Fecha de compra')} error={form.errors.purchased_on}>
                                    <Input
                                        type="date"
                                        value={form.data.purchased_on}
                                        onChange={(e) => form.setData('purchased_on', e.target.value)}
                                    />
                                </Field>
                                <p className="self-end pb-2 text-xs text-stone-400">
                                    {t('Solo visible para administradores')}
                                </p>
                            </>
                        )}
                    </div>

                    <div className="flex flex-col gap-1 text-sm">
                        <div className="flex items-center gap-2">
                            <span className="font-medium text-stone-700">{t('Componentes')}</span>
                            <button
                                type="button"
                                onClick={() => form.setData('components', product.components ?? [])}
                                className="ml-auto inline-flex items-center gap-1 rounded px-1.5 py-0.5 text-xs text-stone-500 hover:bg-stone-100 hover:text-stone-800"
                            >
                                <RotateCcw className="size-3.5" aria-hidden />
                                {t('Usar los del material')}
                            </button>
                        </div>
                        <ComponentEditor
                            value={form.data.components}
                            onChange={(components) => form.setData('components', components)}
                            suggestions={suggestions}
                        />
                    </div>

                    <Field label={t('Notas')} error={form.errors.notes}>
                        <Input value={form.data.notes} onChange={(e) => form.setData('notes', e.target.value)} />
                    </Field>

                    <label className="flex items-start gap-2 text-sm">
                        <input
                            type="checkbox"
                            className="mt-0.5 size-4 accent-amber-600"
                            checked={form.data.label_damaged}
                            onChange={(e) => form.setData('label_damaged', e.target.checked)}
                        />
                        <span>
                            {t('Etiqueta estropeada')}
                            <span className="block text-xs text-stone-500">
                                {t('Quítalo cuando la unidad tenga una etiqueta nueva.')}
                            </span>
                        </span>
                    </label>

                    <div className="flex items-center gap-2 border-t border-stone-100 pt-4">
                        <Button variant="ghost" className="text-red-700" onClick={() => setAsking(true)}>
                            <Trash2 className="size-4" aria-hidden />
                            {t('Borrar')}
                        </Button>
                        {form.isDirty && (
                            <Button variant="secondary" className="ml-auto" onClick={() => form.reset()}>
                                {t('Deshacer')}
                            </Button>
                        )}
                        <Button
                            type="submit"
                            className={form.isDirty ? '' : 'ml-auto'}
                            disabled={form.processing || !form.isDirty}
                        >
                            {t('Guardar')}
                        </Button>
                    </div>
                </form>
            )}

            {asking &&
                (bookings > 0 && item.status === 'retired' ? (
                    <ConfirmDialog title={t('No se puede borrar :name', { name })} onClose={() => setAsking(false)}>
                        {preview}
                        <p>
                            {t(
                                'Ya está retirada y aparece en :count reservas: se conserva para no perder ese historial.',
                                { count: bookings },
                            )}
                        </p>
                    </ConfirmDialog>
                ) : bookings > 0 ? (
                    <ConfirmDialog
                        title={t('¿Retirar :name?', { name })}
                        word={t('Borrar')}
                        confirmLabel={t('Retirar')}
                        processing={deleting}
                        onConfirm={destroy}
                        onClose={() => setAsking(false)}
                    >
                        {preview}
                        <p className="rounded-md bg-amber-50 px-3 py-2 text-amber-800">
                            {t(
                                'Aparece en :count reservas, así que no se borra: se marca como retirada, deja de poder reservarse y su historial se conserva.',
                                { count: bookings },
                            )}
                        </p>
                    </ConfirmDialog>
                ) : (
                    <ConfirmDialog
                        title={t('¿Borrar :name?', { name })}
                        word={t('Borrar')}
                        processing={deleting}
                        onConfirm={destroy}
                        onClose={() => setAsking(false)}
                    >
                        {preview}
                        <p>{t('La unidad y sus componentes se borran para siempre. No se puede deshacer.')}</p>
                    </ConfirmDialog>
                ))}
        </Card>
    );
}

function DamagedLabel() {
    return (
        <span className="rounded-full bg-amber-50 px-2 py-0.5 text-xs text-amber-800 ring-1 ring-amber-200">
            {t('Etiqueta estropeada')}
        </span>
    );
}
