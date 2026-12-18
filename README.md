# Maileguak

Préstamo de material audiovisual y reserva de aulas y espacios para la universidad, hecho con [Laravel for Go](https://laravel.com/go) (Go + Inertia + React + Tailwind).

- **Material** y **Aulas y espacios** son dos pestañas separadas. Reservar tiene dos pasos: primero se llena la cesta (al pulsar un material se abre un panel con su línea de tiempo: cada unidad muestra quién la tiene y cuándo, y se marcan las que se quieren); después se revisa la reserva y se indican el módulo, las notas y, si reserva el personal, para quién es.
- Material y aulas funcionan igual: inicio y fin con día y bloques de 15 minutos (08:30–18:30), lista del catálogo, panel de disponibilidad sobre fondo desenfocado y cesta.
- Las reservas de más de 72 h, los espacios que requieren autorización y los productos marcados pasan por la aprobación de un admin, que las aprueba desde la pestaña «Pendientes de aprobar» de la lista de reservas.
- El personal del préstamo (admin, langilea, bekaduna) reserva para otra persona o para un grupo (una reserva compartida con una persona responsable; todo el grupo la ve), con búsqueda de personas mientras se escribe. El admin además puede editar o reasignar cualquier reserva vigente en la propia página de la reserva (botón «Editar»): persona, fechas, módulo, notas, unidades o aula. La lista de material es compacta: cada unidad se puede cambiar por otra del mismo producto, quitar (✕) o sumar otra igual (+), y «Añadir material…» busca en todo el catálogo y elige la primera unidad libre. Se recalcula quién tiene cada unidad o aula para las fechas nuevas, y una columna resume los cambios antes de guardar.
- Avisos en la app y por correo.
- La aplicación está solo en euskera: interfaz, avisos, correos, mensajes de error del servidor y descripciones de la API/MCP. En el frontend los textos se escriben en castellano como clave y `resources/js/lib/i18n.ts` los traduce; cada `t('…')` nuevo necesita su entrada.
- Mostrador con pistola de códigos de barras (Code 128) y etiquetas imprimibles.
- Módulos (p. ej. IKO 4.5) de una lista cerrada que mantiene el admin, que además puede asignar el módulo a muchas reservas a la vez.
- Importación de inventario por CSV desde el menú «⋯» del inventario, junto a «Imprimir etiquetas» (`database/seeders/inventory.csv` es un ejemplo).
- Inventario: etiquetas por categoría y búsqueda por nombre o código. Cada material tiene su página de edición (`/admin/products/{id}/edit`): sus datos, los componentes por defecto, y cada unidad (01, 02…) con sus propios componentes y cantidades (un nombre repetido en la lista cuenta como una unidad más de ese componente).
- Revisión de devoluciones (`/admin/desk/{código}/returns`): cada unidad se escanea con la pistola láser (o se escribe el código y Enter). Si la etiqueta no se lee, la unidad se devuelve a mano y queda marcada con «etiqueta estropeada» hasta que se le ponga una nueva; el inventario las señala y «Imprimir etiquetas estropeadas» imprime solo esas. El bekaduna no puede devolver un préstamo entero de golpe; admin y langilea sí.
- Notificaciones con filtros: todas, sin leer, retrasos, aprobaciones y otras.
- Un único catálogo de operaciones expuesto como API REST, servidor MCP y CLI. Ver `docs/dataflow.html`.

Perfiles y página de inicio:

- `ikaslea`, `irakaslea`: «Mis reservas» (hoy, próximas, todas, incluidas las de sus grupos) y botones para reservar.
- `admin`, `langilea`: «Reservas», todas las reservas; el admin tiene además la pestaña de aprobaciones, búsqueda, filtro por módulo y asignación de módulos en lote. El panel de administración tiene Estadísticas, Inventario, Espacios, Módulos y Usuarios.
- `bekaduna` (becario): la lista de tareas del día, con el material que hay que preparar y entregar y el que tiene que volver, y la lista de reservas.

## Puesta en marcha

```sh
cp .env.example .env
go run . key:generate
go run . migrate:fresh --seed
npm install
npm run dev            # servidor + cola + Vite en http://127.0.0.1:8000
```

Usuarios de prueba (contraseña `password`): `admin@example.com`, `irakaslea@example.com`, `ikaslea@example.com`, `langilea@example.com`, `bekaduna@example.com`.

## Línea de comandos

```sh
go run . ops:list
go run . ops:call --as=ikaslea@example.com reservations.list '{}'
go run . inventory:import inventario.csv
go run . users:create --name="Ane" --email=ane@example.com --role=irakaslea --password=...
go run . reservations:remind      # también se programa cada 15 min con schedule:work
```

## API y MCP

Cada usuario genera su token en **Perfil**. `GET /api/operations` lista el catálogo; las operaciones viven bajo `/api/...` con `Authorization: Bearer <token>`. El servidor MCP está en `POST /api/mcp` (Streamable HTTP, JSON-RPC).

## Desarrollo

```sh
go test ./...
go vet ./...
npm run check
npm run build
```
