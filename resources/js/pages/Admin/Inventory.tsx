import { Link, router, useForm, usePage } from '@inertiajs/react';
import { ChevronDown, Ellipsis, FileUp, LoaderCircle, Pencil, Printer, Search, TriangleAlert } from 'lucide-react';
import { useEffect, useMemo, useRef, useState } from 'react';

import { fold } from '@/components/Combobox';
import StatusBadge from '@/components/StatusBadge';
import { Button, buttonClasses, Card, Empty, Field, Input, PageHeader } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { componentSummary } from '@/lib/components';
import { t } from '@/lib/i18n';
import { type Product } from '@/types';

interface Props {
    products: Product[];
    importColumns: string[];
}

export default function Inventory({ products, importColumns }: Props) {
    const { flash, props } = usePage();
    const importError = (props.errors as Record<string, string> | undefined)?.file;
    const isAdmin = props.auth.user?.role === 'admin';
    const [creating, setCreating] = useState(false);
    const [open, setOpen] = useState<number[]>([]);
    const [category, setCategory] = useState<string | null>(null);
    const [search, setSearch] = useState('');

    const toggle = (id: number) => setOpen((ids) => (ids.includes(id) ? ids.filter((x) => x !== id) : [...ids, id]));
    const { categories, categoryCounts, damaged } = useMemo(() => {
        const counts = new Map<string, number>();
        let damagedCount = 0;
        for (const product of products) {
            counts.set(product.category, (counts.get(product.category) ?? 0) + 1);
            for (const item of product.items ?? []) {
                if (item.label_damaged_at) {
                    damagedCount++;
                }
            }
        }

        return {
            categories: [...counts.keys()].sort((a, b) => a.localeCompare(b)),
            categoryCounts: counts,
            damaged: damagedCount,
        };
    }, [products]);
    const query = fold(search.trim());
    const shown = products.filter(
        (product) =>
            (!category || product.category === category) &&
            (!query ||
                fold(product.name).includes(query) ||
                (product.items ?? []).some((item) => fold(item.code).includes(query))),
    );

    return (
        <AppLayout title={t('Inventario')}>
            <PageHeader title={t('Inventario')}>
                <div className="flex gap-2">
                    <Button onClick={() => setCreating(true)}>{t('Nuevo producto')}</Button>
                    <MoreMenu importColumns={importColumns} damaged={damaged} />
                </div>
            </PageHeader>

            {(flash.import || importError) && (
                <div
                    role="status"
                    className={`mb-6 rounded-md p-3 text-sm ${importError ? 'bg-red-50 text-red-700' : 'bg-brand-50 text-brand-900'}`}
                >
                    {importError && <p>{t(importError)}</p>}
                    {flash.import && (
                        <>
                            {t('Importación: :created creadas, :updated actualizadas.', {
                                created: flash.import.created,
                                updated: flash.import.updated,
                            })}
                            {flash.import.errors.map((error, index) => (
                                <p key={`${index}-${error}`} className="text-red-700">
                                    {error}
                                </p>
                            ))}
                        </>
                    )}
                </div>
            )}

            {creating && <NewProduct categories={categories} onClose={() => setCreating(false)} />}

            <div className="mb-4 flex flex-wrap items-center gap-2">
                <div className="flex flex-wrap gap-1.5" role="group" aria-label={t('Categoría')}>
                    <Tag active={category === null} onClick={() => setCategory(null)} count={products.length}>
                        {t('Todos')}
                    </Tag>
                    {categories.map((name) => (
                        <Tag
                            key={name}
                            active={category === name}
                            onClick={() => setCategory(category === name ? null : name)}
                            count={categoryCounts.get(name) ?? 0}
                        >
                            {name}
                        </Tag>
                    ))}
                </div>
                <div className="relative ml-auto">
                    <Search
                        className="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-stone-400"
                        aria-hidden
                    />
                    <Input
                        className="w-60 pl-8"
                        value={search}
                        onChange={(e) => setSearch(e.target.value)}
                        placeholder={t('Buscar por nombre o código…')}
                        aria-label={t('Buscar')}
                    />
                </div>
            </div>

            {shown.length === 0 && <Empty>{t('No se ha encontrado nada.')}</Empty>}

            <div className="flex flex-col gap-3">
                {shown.map((product) => {
                    const items = product.items ?? [];
                    const available = items.filter((item) => item.status === 'available').length;
                    const expanded = open.includes(product.id);

                    return (
                        <Card key={product.id}>
                            <div className="flex flex-wrap items-center gap-3 p-4">
                                <button
                                    type="button"
                                    className="flex grow items-center gap-3 text-left"
                                    onClick={() => toggle(product.id)}
                                    aria-expanded={expanded}
                                >
                                    <ChevronDown
                                        className={`size-4 shrink-0 text-stone-400 transition-transform ${expanded ? 'rotate-180' : ''}`}
                                        aria-hidden
                                    />
                                    <span>
                                        <span className="block text-xs font-medium tracking-wide text-stone-500 uppercase">
                                            {product.category}
                                        </span>
                                        <span className="font-semibold">
                                            {product.name}{' '}
                                            <span className="text-sm font-normal text-stone-500">
                                                · {available}/{items.length} {t('unidades')}
                                            </span>
                                        </span>
                                    </span>
                                </button>
                                {product.requires_approval && (
                                    <span className="text-xs text-amber-700">{t('Requiere aprobación')}</span>
                                )}
                                <Link
                                    href={`/admin/products/${product.id}/edit`}
                                    className={buttonClasses('secondary')}
                                >
                                    <Pencil className="size-4" aria-hidden />
                                    {t('Editar')}
                                </Link>
                            </div>

                            {expanded && (
                                <div className="overflow-x-auto border-t border-stone-100">
                                    <table className="w-full text-sm">
                                        <thead className="bg-stone-50 text-left text-xs text-stone-500">
                                            <tr>
                                                <th className="px-4 py-2">{t('Número')}</th>
                                                <th className="px-4 py-2">{t('Código')}</th>
                                                <th className="px-4 py-2">{t('Estado')}</th>
                                                <th className="px-4 py-2">{t('Componentes')}</th>
                                                {isAdmin && <th className="px-4 py-2">{t('Número de serie')}</th>}
                                                {isAdmin && <th className="px-4 py-2">{t('Fecha de compra')}</th>}
                                            </tr>
                                        </thead>
                                        <tbody>
                                            {items.map((item) => (
                                                <tr key={item.id} className="border-t border-stone-100">
                                                    <td className="px-4 py-2">
                                                        {item.label_damaged_at && (
                                                            <TriangleAlert
                                                                className="mr-1.5 inline size-4 text-amber-600"
                                                                aria-label={t('Etiqueta estropeada')}
                                                            />
                                                        )}
                                                        <Link
                                                            href={`/admin/products/${product.id}/edit#unit-${item.id}`}
                                                            className="font-mono font-semibold text-brand-700 underline decoration-brand-300 underline-offset-2 hover:decoration-brand-700"
                                                        >
                                                            {String(item.number).padStart(2, '0')}
                                                        </Link>
                                                    </td>
                                                    <td className="px-4 py-2 font-mono text-xs">{item.code}</td>
                                                    <td className="px-4 py-2">
                                                        <StatusBadge status={item.status} />
                                                    </td>
                                                    <td className="px-4 py-2 text-xs text-stone-600">
                                                        {componentSummary(item.components)}
                                                    </td>
                                                    {isAdmin && (
                                                        <td className="px-4 py-2 font-mono text-xs">
                                                            {item.serial_number}
                                                        </td>
                                                    )}
                                                    {isAdmin && (
                                                        <td className="px-4 py-2 text-xs">{item.purchased_on}</td>
                                                    )}
                                                </tr>
                                            ))}
                                        </tbody>
                                    </table>
                                </div>
                            )}
                        </Card>
                    );
                })}
            </div>
        </AppLayout>
    );
}

function Tag({
    active,
    count,
    onClick,
    children,
}: {
    active: boolean;
    count: number;
    onClick: () => void;
    children: React.ReactNode;
}) {
    return (
        <button
            type="button"
            onClick={onClick}
            aria-pressed={active}
            className={`inline-flex items-center gap-1.5 rounded-full border px-3 py-1 text-sm transition ${active ? 'border-brand-700 bg-brand-700 text-white' : 'border-stone-200 bg-white text-stone-700 hover:border-stone-300 hover:bg-stone-50'}`}
        >
            {children}
            <span className={`text-xs ${active ? 'text-brand-100' : 'text-stone-400'}`}>{count}</span>
        </button>
    );
}

/** A new product needs only a name and a category; the rest is filled in on its own page. */
function NewProduct({ categories, onClose }: { categories: string[]; onClose: () => void }) {
    const form = useForm({ name: '', category: '', components: [] as string[], requires_approval: false });

    function submit(e: React.FormEvent) {
        e.preventDefault();
        form.post('/admin/products');
    }

    return (
        <Card className="mb-6 p-4">
            <form onSubmit={submit} className="grid gap-3 sm:grid-cols-[1fr_1fr_auto] sm:items-end">
                <Field label={t('Nombre')} error={form.errors.name}>
                    <Input
                        autoFocus
                        value={form.data.name}
                        onChange={(e) => form.setData('name', e.target.value)}
                        required
                    />
                </Field>
                <Field label={t('Categoría')} error={form.errors.category}>
                    <Input
                        list="new-product-categories"
                        value={form.data.category}
                        onChange={(e) => form.setData('category', e.target.value)}
                        required
                    />
                    <datalist id="new-product-categories">
                        {categories.map((category) => (
                            <option key={category} value={category} />
                        ))}
                    </datalist>
                </Field>
                <div className="flex gap-2">
                    <Button variant="secondary" onClick={onClose}>
                        {t('Cancelar')}
                    </Button>
                    <Button type="submit" disabled={form.processing}>
                        {t('Crear')}
                    </Button>
                </div>
            </form>
        </Card>
    );
}

/** The page's less frequent actions: printing labels and importing a CSV. */
function MoreMenu({ importColumns, damaged }: { importColumns: string[]; damaged: number }) {
    const [open, setOpen] = useState(false);
    const [uploading, setUploading] = useState(false);
    const menu = useRef<HTMLDivElement>(null);
    const file = useRef<HTMLInputElement>(null);

    useEffect(() => {
        if (!open) {
            return;
        }
        const onDown = (e: MouseEvent) => !menu.current?.contains(e.target as Node) && setOpen(false);
        const onKey = (e: KeyboardEvent) => e.key === 'Escape' && setOpen(false);
        document.addEventListener('mousedown', onDown);
        document.addEventListener('keydown', onKey);

        return () => {
            document.removeEventListener('mousedown', onDown);
            document.removeEventListener('keydown', onKey);
        };
    }, [open]);

    function upload(chosen: File | undefined) {
        if (!chosen) {
            return;
        }
        router.post(
            '/admin/imports',
            { file: chosen },
            {
                forceFormData: true,
                preserveScroll: true,
                onStart: () => setUploading(true),
                onFinish: () => {
                    setUploading(false);
                    if (file.current) {
                        file.current.value = '';
                    }
                },
            },
        );
    }

    const item = 'flex w-full items-start gap-2.5 px-3 py-2 text-left text-sm hover:bg-stone-50';

    return (
        <div ref={menu} className="relative">
            <Button
                variant="secondary"
                className="px-2.5"
                onClick={() => setOpen(!open)}
                aria-haspopup="menu"
                aria-expanded={open}
                aria-label={t('Más opciones')}
                title={t('Más opciones')}
            >
                {uploading ? (
                    <LoaderCircle className="size-4 animate-spin" aria-hidden />
                ) : (
                    <Ellipsis className="size-4" aria-hidden />
                )}
            </Button>
            <input
                ref={file}
                type="file"
                accept=".csv,text/csv"
                className="hidden"
                onChange={(e) => upload(e.target.files?.[0])}
            />
            {open && (
                <div
                    role="menu"
                    className="absolute right-0 z-30 mt-1 w-72 overflow-hidden rounded-lg border border-stone-200 bg-white py-1 shadow-lg"
                >
                    <Link href="/admin/labels" role="menuitem" className={item}>
                        <Printer className="mt-0.5 size-4 shrink-0 text-stone-500" aria-hidden />
                        {t('Imprimir etiquetas')}
                    </Link>
                    {damaged > 0 && (
                        <Link href="/admin/labels?damaged=1" role="menuitem" className={item}>
                            <TriangleAlert className="mt-0.5 size-4 shrink-0 text-amber-600" aria-hidden />
                            {t('Imprimir etiquetas estropeadas (:count)', { count: damaged })}
                        </Link>
                    )}
                    <button
                        type="button"
                        role="menuitem"
                        className={item}
                        onClick={() => {
                            setOpen(false);
                            file.current?.click();
                        }}
                    >
                        <FileUp className="mt-0.5 size-4 shrink-0 text-stone-500" aria-hidden />
                        <span>
                            {t('Importar CSV')}
                            <span className="mt-0.5 block text-xs text-stone-500">
                                {t('Columnas aceptadas: :list. Los componentes se separan con |.', {
                                    list: importColumns.join(', '),
                                })}
                            </span>
                        </span>
                    </button>
                </div>
            )}
        </div>
    );
}
