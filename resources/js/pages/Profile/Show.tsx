import { router, usePage } from '@inertiajs/react';

import { Button, Card, PageHeader } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { t } from '@/lib/i18n';

export default function ProfileShow({ hasToken }: { hasToken: boolean }) {
    const { flash, props } = usePage();
    const { auth } = props;
    const origin = typeof window === 'undefined' ? '' : window.location.origin;
    const token = flash.token ?? '<TOKEN>';

    const mcpConfig = JSON.stringify(
        {
            mcpServers: {
                maileguak: {
                    type: 'http',
                    url: `${origin}/api/mcp`,
                    headers: { Authorization: `Bearer ${token}` },
                },
            },
        },
        null,
        2,
    );

    return (
        <AppLayout title={t('Perfil')}>
            <PageHeader title={t('Perfil')} />

            <Card className="mb-6 p-5 text-sm">
                <p className="font-medium">{auth.user?.name}</p>
                <p className="text-stone-500">
                    {auth.user?.email} · {t(auth.user?.role ?? '')}
                </p>
            </Card>

            <Card className="flex flex-col gap-4 p-5">
                <div>
                    <h2 className="font-semibold">{t('Acceso para agentes y CLI')}</h2>
                    <p className="text-sm text-stone-600">
                        {t(
                            'Genera un token personal para usar la API REST o el servidor MCP. Se muestra una sola vez.',
                        )}
                    </p>
                </div>

                {flash.token ? (
                    <div className="rounded-md border border-brand-100 bg-brand-50 p-3">
                        <p className="mb-1 text-sm font-medium">{t('Copia tu token ahora:')}</p>
                        <code className="block font-mono text-sm break-all select-all">{flash.token}</code>
                    </div>
                ) : (
                    <p className="text-sm text-stone-500">
                        {hasToken ? t('Tienes un token activo.') : t('No tienes ningún token.')}
                    </p>
                )}

                <div className="flex gap-2">
                    <Button onClick={() => router.post('/profile/token')}>
                        {hasToken ? t('Regenerar token') : t('Generar token')}
                    </Button>
                    {hasToken && (
                        <Button variant="danger" onClick={() => router.delete('/profile/token')}>
                            {t('Revocar token')}
                        </Button>
                    )}
                </div>

                <div>
                    <h3 className="mb-1 text-sm font-semibold">{t('Configuración MCP')}</h3>
                    <pre className="overflow-x-auto rounded-md bg-stone-900 p-3 text-xs text-stone-100">
                        {mcpConfig}
                    </pre>
                    <pre className="mt-2 overflow-x-auto rounded-md bg-stone-900 p-3 text-xs text-stone-100">
                        {`curl -H "Authorization: Bearer ${token}" ${origin}/api/reservations`}
                    </pre>
                </div>
            </Card>
        </AppLayout>
    );
}
