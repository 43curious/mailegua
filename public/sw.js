// Maileguak has no service worker. This file replaces any worker that another app on the
// same address (such as a local project that used port 8000 before) left registered:
// the browser installs it on its next update check, and it removes itself and reloads the tab.
self.addEventListener('install', () => self.skipWaiting());

self.addEventListener('activate', (event) => {
    event.waitUntil(
        self.registration
            .unregister()
            .then(() => self.clients.matchAll({ type: 'window' }))
            .then((clients) => Promise.all(clients.map((client) => client.navigate(client.url)))),
    );
});
