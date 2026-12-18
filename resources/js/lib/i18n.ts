/**
 * The app speaks Basque only. Source strings are written in Spanish and looked up here; a
 * string without a Basque entry shows as it is, so every new t('…') needs one below.
 * Placeholders look like :name.
 */
export function t(key: string, params: Record<string, string | number> = {}): string {
    const text = eu[key] ?? english(key);

    return Object.entries(params).reduce((out, [name, value]) => out.replaceAll(`:${name}`, String(value)), text);
}

/** Framework validation messages arrive in English; map the common shapes. */
function english(key: string): string {
    if (/^The .+ field is required\.$/.test(key)) {
        return 'Eremu hau beharrezkoa da.';
    }
    if (/^The .+ (field )?must be a valid email address\.$/.test(key)) {
        return 'Posta elektroniko helbidea ez da zuzena.';
    }
    if (/^The .+ has already been taken\.$/.test(key)) {
        return 'Balio hau dagoeneko erabilita dago.';
    }
    if (/^The .+ (field )?must be at least \d+ characters\.$/.test(key)) {
        return 'Laburregia da.';
    }

    return key;
}

const eu: Record<string, string> = {
    'These credentials do not match our records.': 'Kredentzial hauek ez datoz bat gure erregistroekin.',
    ':name devuelto': ':name itzulita',
    ':name devuelto a mano': ':name eskuz itzulita',
    'Comprueba que la unidad :code está aquí. Se marcará con la etiqueta estropeada para imprimir una nueva.':
        'Egiaztatu :code unitatea hemen dagoela. Etiketa hondatuta gisa markatuko da, berri bat inprimatzeko.',
    'Con la pistola láser o a mano: el código y Enter. Si una etiqueta no se lee, usa «El código no se lee».':
        'Laser pistolarekin edo eskuz: kodea eta Enter. Etiketa bat irakurtzen ez bada, erabili «Kodea ez da irakurtzen».',
    'Devolver a mano': 'Eskuz itzuli',
    'Devuelto a mano': 'Eskuz itzulita',
    'Devuelto a mano · etiqueta estropeada': 'Eskuz itzulita · etiketa hondatuta',
    'El código no se lee': 'Kodea ez da irakurtzen',
    'Escanea cada unidad': 'Eskaneatu unitate bakoitza',
    'Escanea o escribe el código y pulsa Enter': 'Eskaneatu edo idatzi kodea eta sakatu Enter',
    Escaneado: 'Eskaneatuta',
    'Etiqueta estropeada': 'Etiketa hondatuta',
    'Etiquetas estropeadas': 'Etiketa hondatuak',
    'Imprimir etiquetas estropeadas (:count)': 'Etiketa hondatuak inprimatu (:count)',
    'Revisión de la devolución': 'Itzulketaren berrikuspena',
    'No hay etiquetas que imprimir.': 'Ez dago inprimatzeko etiketarik.',
    'Quítalo cuando la unidad tenga una etiqueta nueva.': 'Kendu unitateak etiketa berria duenean.',
    Revisar: 'Berrikusi',
    'Seguir revisando': 'Berrikusten jarraitu',
    'Todas las unidades que faltan se dan por devueltas sin comprobarlas una a una.':
        'Falta diren unitate guztiak itzulitzat emango dira, banan-banan egiaztatu gabe.',
    'Todo devuelto': 'Dena itzulita',
    'Ver la reserva': 'Erreserba ikusi',
    '¿Devolver :name a mano?': ':name eskuz itzuli?',
    '¿Devolver todo sin escanear?': 'Dena itzuli eskaneatu gabe?',
    'Una de las unidades elegidas no está disponible en ese horario.':
        'Aukeratutako unitateetako bat ez dago erabilgarri ordutegi horretan.',
    'Esta unidad no pertenece a la reserva o ya se devolvió.':
        'Unitate hau ez da erreserbakoa edo dagoeneko itzuli da.',
    'Este material tiene reservas. Retira sus unidades en lugar de borrarlo.':
        'Material honek erreserbak ditu. Kendu bere unitateak ezabatu beharrean.',
    // Navigation and layout
    Material: 'Materiala',
    'Aulas y espacios': 'Gelak eta espazioak',
    'Mis reservas': 'Nire erreserbak',
    Notificaciones: 'Jakinarazpenak',
    Administración: 'Administrazioa',
    Estadísticas: 'Estatistikak',
    Aprobaciones: 'Onarpenak',
    Mostrador: 'Mailegu-gunea',
    Inventario: 'Inbentarioa',
    Espacios: 'Espazioak',
    Usuarios: 'Erabiltzaileak',
    Perfil: 'Profila',
    'Cerrar sesión': 'Saioa itxi',
    'Iniciar sesión': 'Saioa hasi',
    Correo: 'Posta elektronikoa',
    Contraseña: 'Pasahitza',
    Recordarme: 'Gogoratu',
    Entrar: 'Sartu',
    'Préstamo de material audiovisual y reserva de aulas': 'Ikus-entzunezko materialaren mailegua eta gelen erreserba',

    // Roles and statuses
    admin: 'Administratzailea',
    irakaslea: 'Irakaslea',
    ikaslea: 'Ikaslea',
    langilea: 'Langilea',
    bekaduna: 'Bekaduna',

    // Home and the intern's to-do list
    Módulos: 'Moduluak',
    'Nuevo módulo': 'Modulu berria',
    'Sin módulo': 'Modulurik gabe',
    'Elige un módulo…': 'Aukeratu modulua…',
    'Asignar módulo': 'Modulua esleitu',
    'Quitar módulo': 'Modulua kendu',
    '¿Quitar el módulo de estas reservas?': 'Erreserba hauei modulua kendu?',
    ':count reservas seleccionadas': ':count erreserba hautatuta',
    'Seleccionar todas': 'Denak hautatu',
    'module.assigned': 'Modulua esleituta',
    'Nombre (opcional)': 'Izena (aukerakoa)',
    'Esta es la lista cerrada de módulos que se puede elegir al reservar. Un módulo desactivado deja de ofrecerse, pero sus reservas lo conservan.':
        'Hau da erreserbatzean aukera daitekeen moduluen zerrenda itxia. Desaktibatutako modulua ez da gehiago eskaintzen, baina bere erreserbek gordetzen dute.',
    'Reservar material': 'Materiala erreserbatu',
    'Reservar aula o espacio': 'Gela edo espazioa erreserbatu',
    'De hoy': 'Gaurkoak',
    Próximas: 'Etorkizunekoak',
    Reservas: 'Erreserbak',
    'Fecha de inicio': 'Hasiera data',
    'Fecha de fin': 'Amaiera data',
    Recurso: 'Baliabidea',
    Creada: 'Sortuta',
    'No hay reservas programadas.': 'Ez dago programaturiko erreserbarik.',
    'Tareas de hoy': 'Gaurko zereginak',
    'Preparar y entregar': 'Prestatu eta eman',
    'Vuelve hoy': 'Gaur itzultzekoak',
    'Nada que preparar hoy.': 'Gaur ez dago ezer prestatzeko.',
    'Nada pendiente de volver hoy.': 'Gaur ez da ezer itzultzekorik.',
    ':done de :total preparado': ':done / :total prestatuta',
    ':done de :total devuelto': ':done / :total itzulita',
    Entregar: 'Eman',
    'Entregado a las :time': ':time-etan emanda',
    'Devuelto a las :time': ':time-etan itzulita',
    'Recogida a las :time': 'Jasotzeko ordua: :time',
    'Vuelve a las :time': 'Itzultzeko ordua: :time',
    'Venció :date': 'Epea: :date',
    'Por preparar': 'Prestatzeko',
    'Por volver': 'Itzultzeko',
    pending: 'Onartzeke',
    approved: 'Onartuta',
    rejected: 'Ukatuta',
    cancelled: 'Bertan behera',
    checked_out: 'Jasota',
    returned: 'Itzulita',
    overdue: 'Berandu',
    available: 'Erabilgarri',
    maintenance: 'Konponketan',
    retired: 'Kenduta',
    material: 'Materiala',
    space: 'Espazioa',

    // Material page
    '¿Cuándo lo necesitas?': 'Noiz behar duzu?',
    Recogida: 'Hasiera data',
    Devolución: 'Entregatze data',
    Añadir: 'Gehitu',
    Quitar: 'Kendu',
    'Tu reserva': 'Zure erreserba',
    Módulo: 'Modulua',
    'Notas (opcional)': 'Oharrak (aukerakoa)',
    Reservar: 'Erreserbatu',
    'Reservando…': 'Erreserbatzen…',
    'Necesitará aprobación de un administrador.': 'Administratzaile baten onarpena beharko du.',
    'Asignación automática: te daremos las unidades libres más nuevas.':
        'Esleipen automatikoa: unitate libre berrienak emango dizkizugu.',
    Buscar: 'Bilatu',
    'Todas las categorías': 'Kategoria guztiak',
    Libre: 'Libre',
    Ocupado: 'Okupatuta',
    'Requiere aprobación': 'Onarpena behar du',
    unidades: 'unitate',
    'Componentes: :list': 'Osagaiak: :list',

    // Spaces page
    Capacidad: 'Edukiera',
    Final: 'Amaiera',

    // Reservations
    Reserva: 'Erreserba',
    Código: 'Kodea',
    Autor: 'Egilea',
    Estado: 'Egoera',
    Espacio: 'Espazioa',
    Unidades: 'Unitateak',
    'Cancelar reserva': 'Erreserba bertan behera utzi',
    Todas: 'Denak',
    'Revisado por :name': ':name-k berrikusia',
    'Presenta este código en el mostrador.': 'Erakutsi kode hau mailegu-gunean.',
    Aprobar: 'Onartu',
    Rechazar: 'Ukatu',
    'Motivo (opcional)': 'Arrazoia (aukerakoa)',

    // Toasts
    'reservation.created': 'Erreserba baieztatuta',
    'reservation.pending': 'Erreserba bidalita: onarpenaren zain',
    'reservation.cancelled': 'Erreserba bertan behera utzi da',
    'reservation.approved': 'Erreserba onartuta',
    'reservation.rejected': 'Erreserba ukatuta',
    'reservation.checked_out': 'Materiala emanda',
    'item.returned': 'Itzulketa erregistratuta',
    'item.swapped': 'Unitatea aldatuta',
    'reservation.updated': 'Erreserba aldatuta',
    saved: 'Gordeta',

    // Notifications
    'Marcar todo como leído': 'Dena irakurritzat markatu',
    'No tienes notificaciones.': 'Ez duzu jakinarazpenik.',

    // Profile
    'Acceso para agentes y CLI': 'Agenteentzako eta CLIrako sarbidea',
    'Genera un token personal para usar la API REST o el servidor MCP. Se muestra una sola vez.':
        'Sortu token pertsonal bat REST APIa edo MCP zerbitzaria erabiltzeko. Behin bakarrik erakusten da.',
    'Generar token': 'Tokena sortu',
    'Regenerar token': 'Tokena berriz sortu',
    'Revocar token': 'Tokena baliogabetu',
    'Copia tu token ahora:': 'Kopiatu zure tokena orain:',
    'Tienes un token activo.': 'Token aktibo bat duzu.',
    'No tienes ningún token.': 'Ez duzu tokenik.',
    'Configuración MCP': 'MCP konfigurazioa',

    // Admin dashboard
    'Préstamos activos': 'Mailegu aktiboak',
    Atrasados: 'Berandu',
    'Pendientes de aprobar': 'Onartzeko zain',
    'Empiezan hoy': 'Gaur hasten dira',
    'Unidades en inventario': 'Unitateak inbentarioan',
    'En mantenimiento': 'Konponketan',
    'Reservas por día (últimos 30 días)': 'Erreserbak egunez egun (azken 30 egunak)',
    'Material más reservado': 'Material erreserbatuena',
    'Espacios más reservados': 'Espazio erreserbatuenak',
    'Reservas por perfil': 'Erreserbak profilaren arabera',
    'Reservas por módulo': 'Erreserbak moduluaren arabera',
    'Sin datos todavía.': 'Oraindik ez dago daturik.',

    // Reviews
    ':hours h': ':hours h',

    // Desk
    'Escanea un código': 'Eskaneatu kode bat',
    'Escanea con la pistola el código de una reserva o la etiqueta de una unidad.':
        'Eskaneatu pistolarekin erreserba baten kodea edo unitate baten etiketa.',
    'Entregar material': 'Materiala eman',
    'Devolver todo': 'Dena itzuli',
    'Escanea las unidades que devuelve': 'Eskaneatu itzultzen dituen unitateak',
    'Escanea una unidad para cambiarla por la asignada': 'Eskaneatu unitate bat esleitutakoaren ordez emateko',
    'Recogidas próximas': 'Hurrengo jasotzeak',
    'Material prestado': 'Mailegatutako materiala',
    'Nada por aquí.': 'Ezer ez hemen.',
    'Unidad: :label': 'Unitatea: :label',
    'Sin reserva activa.': 'Erreserba aktiborik gabe.',

    // Inventory
    'Importar CSV': 'CSV inportatu',
    'Columnas aceptadas: :list. Los componentes se separan con |.':
        'Onartutako zutabeak: :list. Osagaiak | ikurrarekin bereizten dira.',
    'Importación: :created creadas, :updated actualizadas.': 'Inportazioa: :created sortuta, :updated eguneratuta.',
    'Nuevo producto': 'Produktu berria',
    Nombre: 'Izena',
    Categoría: 'Kategoria',
    Descripción: 'Deskribapena',
    Componentes: 'Osagaiak',
    'Requiere aprobación siempre': 'Beti onarpena behar du',
    Guardar: 'Gorde',
    Editar: 'Editatu',
    Borrar: 'Ezabatu',
    Cancelar: 'Utzi',
    Número: 'Zenbakia',
    'Número de serie': 'Serie zenbakia',
    'Fecha de compra': 'Erosketa data',
    'Solo visible para administradores': 'Administratzaileentzat bakarrik ikusgai',
    Notas: 'Oharrak',
    'Imprimir etiquetas': 'Etiketak inprimatu',
    Imprimir: 'Inprimatu',

    // Spaces admin & users
    'Nuevo espacio': 'Espazio berria',
    Tipo: 'Mota',
    Ubicación: 'Kokapena',
    Activo: 'Aktibo',
    'Nuevo usuario': 'Erabiltzaile berria',
    Rol: 'Rola',
    Crear: 'Sortu',
    Filtrar: 'Iragazi',

    // Booking for others, groups and editing
    ':count elegidas': ':count aukeratuta',
    ':free de :total libres': ':free libre :total-etatik',
    'Abre un material y elige las unidades que quieras.': 'Ireki material bat eta aukeratu nahi dituzun unitateak.',
    'Añadir al grupo…': 'Taldera gehitu…',
    'Buscar persona…': 'Pertsona bilatu…',
    ':count de sus unidades aparecen en reservas, y borrarlo se llevaría ese historial. Retira las unidades que ya no se usan: dejan de poder reservarse y el historial se conserva.':
        'Bere :count unitate erreserbetan agertzen dira, eta ezabatzeak historia hori galaraziko luke. Erretiratu erabiltzen ez diren unitateak: ezin izango dira erreserbatu eta historia gordeko da.',
    ':name recibirá un aviso y lo reservado queda libre para otras personas. No se puede deshacer.':
        ':name-k abisua jasoko du eta erreserbatutakoa libre geratuko da besteentzat. Ezin da desegin.',
    'Aparece en :count reservas, así que no se borra: se marca como retirada, deja de poder reservarse y su historial se conserva.':
        ':count erreserbatan agertzen da, beraz ez da ezabatuko: erretiratu gisa markatuko da, ezin izango da erreserbatu eta bere historia gordeko da.',
    'Escribe :word para confirmar.': 'Idatzi :word baieztatzeko.',
    'La unidad y sus componentes se borran para siempre. No se puede deshacer.':
        'Unitatea eta bere osagaiak betiko ezabatuko dira. Ezin da desegin.',
    'No se puede borrar :name': 'Ezin da :name ezabatu',
    Retirar: 'Erretiratu',
    'Se borra el material. No se puede deshacer.': 'Materiala ezabatuko da. Ezin da desegin.',
    'Se borra la cuenta de :email y ya no podrá entrar. No se puede deshacer.':
        ':email kontua ezabatuko da eta ezin izango da sartu. Ezin da desegin.',
    'Se borran el material y sus :count unidades, con sus componentes. No se puede deshacer.':
        'Materiala eta bere :count unitateak ezabatuko dira, osagaiekin. Ezin da desegin.',
    'Ya está retirada y aparece en :count reservas: se conserva para no perder ese historial.':
        'Dagoeneko erretiratuta dago eta :count erreserbatan agertzen da: gorde egiten da historia ez galtzeko.',
    '¿Borrar :name?': ':name ezabatu?',
    '¿Borrar a :name?': ':name ezabatu?',
    '¿Cancelar la reserva #:code?': '#:code erreserba bertan behera utzi?',
    '¿Retirar :name?': ':name erretiratu?',
    Cambios: 'Aldaketak',
    'Más opciones': 'Aukera gehiago',
    'No queda ninguna unidad libre de :name en ese horario.': 'Ez dago :name unitate librerik ordu horretan.',
    Nueva: 'Berria',
    'Sin material.': 'Materialik ez.',
    Unidad: 'Unitatea',
    ':count componentes': ':count osagai',
    'Añadir componente…': 'Gehitu osagaia…',
    'Añadir unidad': 'Gehitu unitatea',
    'Buscar por nombre o código…': 'Bilatu izenez edo kodez…',
    'Componentes por defecto': 'Osagai lehenetsiak',
    Deshacer: 'Desegin',
    'Este material aún no tiene unidades.': 'Material honek ez du unitaterik oraindik.',
    'No hay notificaciones aquí.': 'Ez dago jakinarazpenik hemen.',
    Otras: 'Besteak',
    Retrasos: 'Atzerapenak',
    'Sin componentes.': 'Osagairik ez.',
    'Sin leer': 'Irakurri gabeak',
    Todos: 'Denak',
    'Una unidad nueva empieza con estos; luego cada unidad puede tener los suyos.':
        'Unitate berri batek hauekin hasten da; gero unitate bakoitzak bereak izan ditzake.',
    'Uno menos': 'Bat gutxiago',
    'Uno más': 'Bat gehiago',
    'Usar los del material': 'Materialarenak erabili',
    '¿Quitar esta unidad? Si ya tiene reservas, se marca como retirada.':
        'Unitate hau kendu? Erreserbak baditu, erretiratu gisa markatuko da.',
    'Alguna unidad elegida está ocupada en ese horario.': 'Aukeratutako unitateren bat okupatuta dago ordu horretan.',
    'Añadir material…': 'Gehitu materiala…',
    'Comprobando disponibilidad…': 'Erabilgarritasuna egiaztatzen…',
    Cuándo: 'Noiz',
    'El espacio elegido está ocupado en ese horario.': 'Aukeratutako espazioa okupatuta dago ordu horretan.',
    Fechas: 'Datak',
    'Guardar cambios': 'Aldaketak gorde',
    'La disponibilidad se calcula para las fechas que elijas.':
        'Erabilgarritasuna aukeratzen dituzun datetarako kalkulatzen da.',
    'No disponible': 'Ez dago erabilgarri',
    'No se ha encontrado nada.': 'Ez da ezer aurkitu.',
    'Ocupada por :name': 'Okupatuta: :name',
    'Sin cambios': 'Aldaketarik ez',
    'El final debe ser posterior al inicio.': 'Amaierak hasieraren ondoren izan behar du.',
    'El material ya se ha entregado: sus unidades no se pueden cambiar.':
        'Materiala jada emanda dago: ezin dira unitateak aldatu.',
    Grupo: 'Taldea',
    'Grupo (opcional)': 'Taldea (aukerakoa)',
    'Necesitará aprobación: más de 72 h.': 'Onarpena beharko du: 72 h baino gehiago.',
    Ocupada: 'Okupatuta',
    'Para quién': 'Norentzat',
    'Vacío: para ti.': 'Hutsik: zuretzat.',

    // Two-step booking
    Elegir: 'Aukeratu',
    'Revisar y confirmar': 'Berrikusi eta baieztatu',
    'Confirmar reserva': 'Erreserba baieztatu',
    Atrás: 'Atzera',
    Continuar: 'Jarraitu',
    Cesta: 'Saskia',
    Listo: 'Eginda',
    Cerrar: 'Itxi',
    'No se ha encontrado a nadie.': 'Ez da inor aurkitu.',
    'Quita las unidades ocupadas o cambia las fechas.': 'Kendu okupatutako unitateak edo aldatu datak.',
    'Cada fila es una unidad: se ve quién la tiene y cuándo. Marca las que quieras.':
        'Errenkada bakoitza unitate bat da: nork duen eta noiz ikusten da. Markatu nahi dituzunak.',
    'Todos los tipos': 'Mota guztiak',
    Elegido: 'Aukeratuta',
    'Abre un espacio y elígelo si está libre.': 'Ireki espazio bat eta aukeratu libre badago.',
    'El espacio está ocupado en ese horario: cambia las horas o elige otro.':
        'Espazioa okupatuta dago ordutegi horretan: aldatu orduak edo aukeratu beste bat.',
    'Se ve quién tiene el espacio y cuándo. Márcalo si lo quieres.':
        'Nork duen espazioa eta noiz ikusten da. Markatu nahi baduzu.',
};
