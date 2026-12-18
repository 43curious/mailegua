import { Link } from '@inertiajs/react';

import Barcode from '@/components/Barcode';
import { Button, PageHeader } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { t } from '@/lib/i18n';
import { type Item } from '@/types';

export default function Labels({ items, filters }: { items: Item[]; filters: { damaged: boolean } }) {
    const tab = (active: boolean) =>
        `rounded-full border px-3 py-1 text-sm ${active ? 'border-brand-700 bg-brand-700 text-white' : 'border-stone-200 bg-white text-stone-700 hover:bg-stone-50'}`;

    return (
        <AppLayout title={t('Imprimir etiquetas')}>
            <div className="no-print">
                <PageHeader title={t('Imprimir etiquetas')}>
                    <Button onClick={() => window.print()}>{t('Imprimir')}</Button>
                </PageHeader>
                <div className="mb-4 flex gap-1.5">
                    <Link href="/admin/labels" className={tab(!filters.damaged)}>
                        {t('Todas')}
                    </Link>
                    <Link href="/admin/labels?damaged=1" className={tab(filters.damaged)}>
                        {t('Etiquetas estropeadas')}
                    </Link>
                </div>
                {items.length === 0 && (
                    <p className="rounded-lg border border-dashed border-stone-300 p-8 text-center text-sm text-stone-500">
                        {t('No hay etiquetas que imprimir.')}
                    </p>
                )}
            </div>

            <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4 print:grid-cols-3 print:gap-2">
                {items.map((item) => (
                    <div
                        key={item.id}
                        className="flex break-inside-avoid flex-col items-center gap-1 rounded-md border border-stone-300 bg-white p-3 text-center"
                    >
                        <p className="text-xs font-semibold">
                            {item.product?.name} {String(item.number).padStart(2, '0')}
                        </p>
                        <Barcode value={item.code} height={40} module={1.5} />
                        <p className="font-mono text-xs tracking-widest">{item.code}</p>
                    </div>
                ))}
            </div>
        </AppLayout>
    );
}
