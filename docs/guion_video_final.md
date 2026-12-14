# Guion del video demostrativo final (≈ 10 min)

Muestra **todas las funcionalidades** del proyecto: pruebas, menú de consola, los 13
servicios web y cómo ambos modos comparten los datos. Lo que va entre `[ ]` se ve en
pantalla; lo que va en `código` se escribe en la terminal; los números en **negrita** son
opciones del menú.

**Antes de grabar**
- Borra los datos anteriores: `rm streaming.json` (Windows: `del streaming.json`).
- Instala en VS Code la extensión **REST Client** (de Huachao Mao) y abre
  `docs/servicios.http`.
- Ten dos terminales abiertas en la carpeta del proyecto.

---

### 1. Introducción (0:00 – 0:30)
`[README.md en GitHub: datos del grupo y objetivo]`

> "Este es el Sistema de Gestión de Streaming, nuestro proyecto integrador. Gestiona
> usuarios, un catálogo de películas, series y documentales, y la actividad de cada
> persona. Se puede usar desde un menú de consola o desde trece servicios web en JSON.
> Primero muestro las pruebas, después el menú y al final los servicios web."

### 2. Pruebas automáticas (0:30 – 1:10)
`go test ./...`

> "Hay pruebas en los seis paquetes y todas pasan. Las de la API hacen peticiones HTTP
> reales a los trece servicios, y una lanza cincuenta peticiones al mismo tiempo para
> comprobar que el candado protege los datos."

### 3. Menú de consola (1:10 – 4:00)
`go run .`

> "La primera vez carga datos de ejemplo."

**4** → *"El catálogo tiene películas, series y un documental; cada uno muestra su
propia ficha: eso es polimorfismo."*

**5** → `río arriba` → *"La búsqueda no distingue mayúsculas."*

**6** → `Documental` → *"Filtrar por género."*

**9** → `Páramo Vivo` → `Documental` → `1500` → `45` → `Montaña`
> "Con un año imposible, el error dice exactamente qué campo revisar."

**9** → `Páramo Vivo` → `Documental` → `2025` → `45` → `Montaña` → *"Ahora sí se agrega."*

**1** → `Carla Ruiz` → `carla@correo.com` → **3** → *"Registro y listado de usuarios."*

**2** → `ana@correo.com`

**10** → `voces del yasuní` → *"Cada tipo se reproduce con su propio mensaje."*

**14** → `Río Arriba` → *"No puedo calificar lo que no he visto."*

**14** → `Voces del Yasuní` → `7` → *"Siete estrellas no es válido."*

**14** → `Voces del Yasuní` → `5`

**11** → `Río Arriba` → **11** → `Río Arriba` → *"No se puede repetir un favorito."*

**12** → **13** → *"Historial, favoritos y mis calificaciones."*

**15** → `Ana Q.` → *"Cambiar mi nombre."*

**16** → *"El ranking de mejor calificados."*

**0** → *"Al salir se guarda todo en `streaming.json`."*

### 4. Servicios web (4:00 – 8:30)
`go run . -api` *(en la primera terminal; dejarla visible en una esquina)*

> "Ahora el mismo sistema, pero como servicios web. Fíjense que carga los datos que
> acabo de guardar desde el menú."

`[Navegador: http://localhost:8080]`

> "La raíz devuelve en JSON la lista de los trece servicios."

`[VS Code: docs/servicios.http, clic en "Send Request" en cada bloque]`

| Bloque | Qué decir |
|---|---|
| 1 | "Listar usuarios: aparece Carla, que registré en el menú." |
| 2 → 2b | "Registrar devuelve 201 Created. Si repito el correo, aunque cambie mayúsculas, devuelve 409 Conflict." |
| 3 | "PATCH modifica solo el nombre." |
| 4 → 4b | "El catálogo serializado a JSON: cada contenido trae su tipo y solo los campos que le corresponden. Con `?genero=` filtra." |
| 5 | "Buscar por título: la tilde y el espacio van codificados en la URL." |
| 6 | "Agregar con año inválido: 400 Bad Request, y el JSON dice qué campo falló." |
| 6b → 6c | "Un mismo servicio crea documentales y series: el campo `tipo` decide el constructor." |
| 11a | "Calificar sin haber visto: 422, la regla de negocio lo impide." |
| 7 → 11 | "Reproducir y calificar." |
| 7b → 11b | "Carla también lo ve y lo califica." |
| 9 → 9b | "Favorito agregado. Si escribo mal un campo, `titlo`, la API lo rechaza en lugar de ignorarlo." |
| 8, 10, 12 | "Historial, favoritos y calificaciones de Ana." |
| 13 | "El ranking promedia los votos de todos los usuarios." |
| último | "Un método que no existe para esa ruta devuelve 405." |

`[Terminal del servidor]`

> "El servidor registra cada petición con su código de respuesta y el tiempo que tardó."

`Ctrl+C`

> "Con Ctrl+C el servidor termina las peticiones en curso y se apaga en orden."

### 5. Los dos modos comparten los datos (8:30 – 9:15)
`go run .` → **16**

> "Vuelvo al menú: el ranking incluye las calificaciones que hice por la API. Los dos
> modos usan los mismos paquetes y el mismo archivo."

**0**

### 6. Cierre (9:15 – 10:00)
`[README.md: tabla "Integración de las 4 unidades"]`

> "En resumen: la Unidad 1 está en la organización en paquetes; la 2 en los structs con
> métodos y constructores; la 3 en la encapsulación, el manejo de errores y las
> interfaces; y la 4 en los servicios web con JSON. Gracias."
