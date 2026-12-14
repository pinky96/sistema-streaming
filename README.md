# Sistema de Gestión de Streaming

**Proyecto integrador · Programación Orientada a Objetos · UIDE**
Desarrollado en Go, de la semana 1 a la semana 8, integrando las 4 unidades de la asignatura.

| | |
|---|---|
| **Autora** | Domenica Rosado Fernández Salvador |
| **Modalidad** | Individual |
| **Repositorio** | https://github.com/pinky96/sistema-streaming |
| **Fecha** | Diciembre de 2026 (entrega final, semana 8) |
| **Lenguaje** | Go 1.22 o superior, solo biblioteca estándar |

> **Sobre el trabajo individual:** la actividad permitía grupos de hasta 4 personas. Por
> falta de tiempo no pude coordinar el trabajo con un compañero o compañera, así que
> desarrollé el proyecto completo de forma individual, de la semana 1 a la 8.

## Objetivo del programa

Gestionar una plataforma de streaming: registrar a las personas usuarias, administrar
un catálogo de películas, series y documentales, y llevar la actividad de cada persona
(reproducciones, historial, favoritos y calificaciones), con un ranking de lo mejor
calificado. Todo se puede usar desde un **menú de consola** o desde **13 servicios web
que responden en JSON**, y los datos se guardan entre ejecuciones.

El sistema no transmite video de verdad: simula la reproducción con un mensaje. El
objetivo es la **gestión** de la plataforma y la aplicación de la programación orientada
a objetos.

## Cómo ejecutarlo

```bash
go run .            # menú de consola
go run . -api       # servicios web en http://localhost:8080 (Ctrl+C para detener)
go run . -api -dir localhost:9090   # en otro puerto

go test ./...       # pruebas automáticas de todos los paquetes
go test -race ./... # las mismas, vigilando accesos simultáneos (necesita gcc)
go vet ./...        # revisión estática
```

La primera vez se cargan datos de ejemplo. Los cambios se guardan en `streaming.json`
(al salir del menú, o después de cada cambio en modo `-api`). Para empezar de cero,
borra ese archivo.

## Principales funcionalidades

| Área | Funcionalidad | Menú | Servicio web |
|---|---|---|---|
| Usuarios | Registrarse | 1 | `POST /api/usuarios` |
| | Iniciar sesión | 2 | *(el correo va en la ruta)* |
| | Listar usuarios | 3 | `GET /api/usuarios` |
| | Cambiar nombre | 15 | `PATCH /api/usuarios/{correo}` |
| Catálogo | Ver catálogo | 4 | `GET /api/contenidos` |
| | Buscar por título | 5 | `GET /api/contenidos/{titulo}` |
| | Filtrar por género | 6 | `GET /api/contenidos?genero=` |
| | Agregar película, serie o documental | 7, 8, 9 | `POST /api/contenidos` |
| Mi cuenta | Reproducir | 10 | `POST /api/usuarios/{correo}/reproducciones` |
| | Agregar a favoritos | 11 | `POST /api/usuarios/{correo}/favoritos` |
| | Ver historial | 12 | `GET /api/usuarios/{correo}/historial` |
| | Ver favoritos | 13 | `GET /api/usuarios/{correo}/favoritos` |
| | Calificar (1 a 5, solo lo ya visto) | 14 | `POST /api/usuarios/{correo}/calificaciones` |
| | Ver mis calificaciones | 13 | `GET /api/usuarios/{correo}/calificaciones` |
| Plataforma | Mejor calificados | 16 | `GET /api/ranking` |
| | Guardar datos | 17 / al salir | automático después de cada cambio |

## Alcance del proyecto

**Incluye:** gestión de usuarios, catálogo con tres tipos de contenido, actividad por
usuario, calificaciones y ranking, persistencia en archivo JSON, menú de consola, 13
servicios web REST con JSON, manejo de errores con mensajes y códigos HTTP claros, y
pruebas automáticas.

**No incluye** (posibles mejoras futuras): transmisión real de video, contraseñas y
autenticación con tokens, base de datos, interfaz gráfica web o móvil y despliegue en un
servidor público. La API escucha solo en `localhost` por defecto, justamente porque no
tiene autenticación.

## Cronograma (semanas 1 a 8)

| | S1 | S2 | S3 | S4 | S5 | S6 | S7 | S8 |
|---|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|
| **Unidad** | 1 | 1 | 2 | 2 | 3 | 3 | 4 | 4 |
| **Tema** | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 |
| **Actividad** | AA1 | AA1 | AA2 | AA2 | AA2 | AA2 | Proyecto final | Proyecto final · **entrega** |

| Semana | Unidad · Tema | Actividad | Alcance entregado en el proyecto |
|---|---|---|---|
| **S1** | U1 · Tema 1 | Actividad autónoma 1 | Selección del sistema (streaming), objetivo y módulos: usuarios, catálogo y reproducción. Ambiente de desarrollo (Go + VS Code + GitHub). |
| **S2** | U1 · Tema 2 | Actividad autónoma 1 · **entrega** | Estructura de gestión en tres paquetes, funciones en programación funcional, datos en `map` y `slice`, paquetes documentados (solo biblioteca estándar). |
| **S3** | U2 · Tema 3 | Actividad autónoma 2 | Identificación de las clases y paso de funciones a **structs con métodos y constructores**: `Usuario`, `Registro`, `Catalogo`, `Reproductor`. |
| **S4** | U2 · Tema 4 | Actividad autónoma 2 · avance | `Pelicula` y `Serie` con composición (`datosBase`), receptores de valor y de puntero, slice o map según el uso. Avance significativo del software. |
| **S5** | U3 · Tema 5 | Actividad autónoma 2 | **Encapsulación**: campos privados, getters y setters que validan, copias defensivas. Interfaz `Contenido` y polimorfismo. |
| **S6** | U3 · Tema 6 | Actividad autónoma 2 · **entrega** | **Manejo de errores** e **interfaces**: errores propios, `ErrorValidacion`, `errors.Is/As`, interfaces compuestas, `Documental`, persistencia con la interfaz `Almacen`, calificaciones, ranking y pruebas. |
| **S7** | U4 · Tema 7 | Proyecto final | **Servicios web**: paquete `api` con `net/http`, 13 servicios REST, serialización **JSON**, concurrencia con `sync.Mutex`, apagado ordenado. |
| **S8** | U4 · Tema 8 | Proyecto final · **entrega final** | Pruebas de los servicios, README final, presentación con la visualización del futuro y video demostrativo. |

## Integración de las 4 unidades

| Unidad | Qué se aplicó | Dónde está |
|---|---|---|
| **1** · Programación funcional y paquetes | Organización en paquetes con responsabilidad única, funciones puras de apoyo (`clave`, `limpiar`, `dibujarEstrellas`), `map` y `slice`, funciones como valores (`[]func() (Contenido, error)`). | `usuarios/`, `catalogo/`, `reproduccion/` |
| **2** · Clases y objetos | Structs con métodos y constructores `NuevoX`, composición por embebido (`datosBase`), receptores de valor y de puntero. | Todos los paquetes |
| **3** · Encapsulación, errores e interfaces | Campos privados y setters que validan, errores propios y envueltos (`%w`), `ErrorValidacion`, `errors.Is/As/Join`, `recover`, interfaces `Contenido` y `Almacen`, polimorfismo. | `catalogo/`, `persistencia/`, `menu.go` |
| **4** · Servicios web | 13 servicios REST con `net/http`, serialización y deserialización JSON, códigos HTTP según el error, middleware, concurrencia segura, apagado ordenado. | `api/`, `main.go` |

## Servicios web (Unidad 4)

Arranca con `go run . -api` y abre http://localhost:8080 para ver el índice de servicios.
En `docs/servicios.http` están todas las peticiones listas para la extensión **REST
Client** de VS Code.

| # | Método | Ruta | Cuerpo JSON | Respuesta correcta |
|---|---|---|---|---|
| 1 | GET | `/api/usuarios` | — | 200 + lista |
| 2 | POST | `/api/usuarios` | `{"nombre","correo"}` | 201 + usuario |
| 3 | PATCH | `/api/usuarios/{correo}` | `{"nombre"}` | 200 + usuario |
| 4 | GET | `/api/contenidos[?genero=]` | — | 200 + lista |
| 5 | GET | `/api/contenidos/{titulo}` | — | 200 + contenido |
| 6 | POST | `/api/contenidos` | `{"tipo","titulo","genero","anio",...}` | 201 + contenido |
| 7 | POST | `/api/usuarios/{correo}/reproducciones` | `{"titulo"}` | 201 + mensaje |
| 8 | GET | `/api/usuarios/{correo}/historial` | — | 200 + lista |
| 9 | POST | `/api/usuarios/{correo}/favoritos` | `{"titulo"}` | 201 + contenido |
| 10 | GET | `/api/usuarios/{correo}/favoritos` | — | 200 + lista |
| 11 | POST | `/api/usuarios/{correo}/calificaciones` | `{"titulo","estrellas"}` | 201 + calificación |
| 12 | GET | `/api/usuarios/{correo}/calificaciones` | — | 200 + lista |
| 13 | GET | `/api/ranking` | — | 200 + ranking |

En `POST /api/contenidos`, el campo `tipo` decide qué se crea: `pelicula` usa
`duracion_min`; `serie`, `temporadas` y `episodios`; `documental`, `duracion_min` y `tema`.

**Ejemplo con curl:**

```bash
curl -X POST http://localhost:8080/api/usuarios/ana@correo.com/reproducciones \
     -d '{"titulo": "Voces del Yasuní"}'
```
```json
{
  "mensaje": "▶ Reproduciendo el documental \"Voces del Yasuní\" sobre Amazonía (72 min)",
  "tipo": "Documental",
  "titulo": "Voces del Yasuní"
}
```

**Errores:** siempre responden `{"error": "..."}` y, si falló una validación, también
`"campo"`. El código HTTP depende del tipo de error:

| Código | Cuándo | Ejemplo |
|---|---|---|
| 400 | Datos inválidos o JSON mal formado | año 1500, `"titlo"` mal escrito, cuerpo vacío |
| 404 | No existe | título o correo desconocido |
| 405 | Método no permitido | `DELETE /api/ranking` |
| 409 | Ya existe | correo registrado, favorito repetido |
| 422 | Regla de negocio | calificar algo que no se ha visto |
| 503 | Guardado desactivado | el archivo de datos estaba dañado al iniciar |

### Serialización JSON

Serializar es convertir un struct de Go en texto JSON (`json.NewEncoder`), y
deserializar es lo inverso (`json.NewDecoder`). Las etiquetas como `` `json:"titulo"` ``
indican el nombre de cada campo. Como los structs del sistema tienen campos privados
(encapsulación) y `encoding/json` solo ve campos públicos, se usan structs **DTO**
separados (`ContenidoDTO`, `UsuarioJSON`…). Los mismos DTOs sirven para el archivo
`streaming.json` y para la API.

La lectura es estricta a propósito: rechaza campos desconocidos (`DisallowUnknownFields`),
cuerpos de más de 1 MB y texto sobrante después del JSON.

### Concurrencia

`net/http` atiende cada petición en su propia goroutine, así que puede haber varias al
mismo tiempo. Los `map` de Go no admiten escrituras simultáneas, por eso todo acceso a
los datos pasa por un `sync.Mutex`. La prueba `TestPeticionesSimultaneas` lanza 50
reproducciones a la vez y comprueba que el historial tenga exactamente 50.

## Estructura del código

```
sistema-streaming/
├── main.go                 → Plataforma: carga, guardado, modo menú o modo -api
├── menu.go                 → menú de consola; único lugar donde se muestran los errores
├── api/                    → Unidad 4
│   ├── servidor.go         → Servidor, tabla de servicios, rutas, arranque y apagado
│   ├── servicios.go        → un manejador por servicio web
│   ├── json.go             → structs JSON, errores → códigos HTTP, lectura estricta, middleware
│   └── api_test.go
├── usuarios/               → Usuario y Registro
├── catalogo/               → interfaces Describible/Reproducible/Contenido, Pelicula, Serie,
│                             Documental, Catalogo, ErrorValidacion
├── reproduccion/           → Reproductor (historial, favoritos, calificaciones) y Ranking
├── persistencia/           → interfaz Almacen, ArchivoJSON, Memoria, DTOs, Exportar/Importar
└── docs/
    └── servicios.http      → peticiones de ejemplo para REST Client
```

Cada paquete tiene su archivo `_test.go`.

## Clases del sistema

Go no tiene clases: usa **structs con métodos**.

| Struct (paquete) | Responsabilidad | Interfaces que cumple |
|---|---|---|
| `Usuario` (usuarios) | Datos de una persona usuaria | `fmt.Stringer` |
| `Registro` (usuarios) | Guardar las cuentas: registrar, iniciar sesión, listar | — |
| `Pelicula`, `Serie`, `Documental` (catalogo) | Los tres tipos de contenido | `Contenido` |
| `Catalogo` (catalogo) | Agrupar contenidos: agregar, buscar, filtrar | — |
| `ErrorValidacion` (catalogo) | Error que indica el campo que falló | `error` |
| `Reproductor` (reproduccion) | Actividad de un usuario: reproducir, favoritos, historial, calificar | — |
| `ArchivoJSON`, `Memoria` (persistencia) | Guardar en disco o en memoria | `Almacen` |
| `Servidor` (api) | Atender los servicios web | — (sus rutas son un `http.Handler`) |
| `grabadorDeEstado` (api) | Anotar el código HTTP de cada respuesta | `http.ResponseWriter` |
| `Plataforma` (main) | Unir los módulos, la sesión y el modo de arranque | — |

```mermaid
classDiagram
    direction LR
    class Contenido {
        <<interface>>
        Describible
        Reproducible
    }
    class Almacen {
        <<interface>>
        Guardar(Instantanea) error
        Cargar() (Instantanea, error)
    }
    Contenido <|.. Pelicula
    Contenido <|.. Serie
    Contenido <|.. Documental
    Almacen <|.. ArchivoJSON
    Almacen <|.. Memoria
    Catalogo o-- Contenido
    Registro o-- Usuario
    Reproductor --> Usuario
    Reproductor o-- Contenido : historial, favoritos, calificaciones
    Plataforma --> Registro
    Plataforma --> Catalogo
    Plataforma --> Almacen
    Servidor --> Registro
    Servidor --> Catalogo
    Servidor --> Reproductor
    Servidor --> Almacen
```

## Decisiones de diseño

**Slice o map.** Elegí **map** cuando busco por una clave o no quiero repetidos, y
**slice** cuando importa el orden:

| Struct → campo | Tipo | Por qué |
|---|---|---|
| `Registro.usuarios` | map (correo) | Se busca por correo al iniciar sesión y se detectan repetidos. |
| `Catalogo.contenidos` + `Catalogo.orden` | map + slice | El map busca por título al instante; el slice recuerda el orden de llegada, que el map no guarda. |
| `Reproductor.historial` | slice | Importa el orden y se puede ver algo dos veces. |
| `Reproductor.favoritos` / `calificaciones` | map (título) | Sin repetidos; una calificación por contenido. |
| `Ranking` | map, luego slice | El map acumula votos del mismo contenido; el slice permite ordenar. |
| Tabla de servicios (`api`) | slice de structs | Una sola lista registra las rutas y genera el índice: no puede haber una ruta sin documentar. |

**Receptores.** Los getters usan receptor de valor (solo leen); los setters y métodos que
modifican usan receptor puntero (si no, cambiarían una copia).

**Encapsulación.** Todos los campos son privados. Los setters validan y, si el dato es
inválido, el valor anterior se conserva. `Usuario` no tiene `SetCorreo` porque el correo
es la clave del map. `Historial()`, `Favoritos()` y `Calificaciones()` devuelven copias.

**Interfaces.** `Contenido` se compone de `Describible` y `Reproducible`; `Documental` se
agregó sin cambiar el catálogo, el reproductor ni la API. `Almacen` permite guardar en un
archivo o en memoria sin que la plataforma lo sepa. Las líneas `var _ Contenido =
(*Pelicula)(nil)` obligan al compilador a verificar que cada tipo cumpla su interfaz.

**Manejo de errores.** Ningún error se descarta con `_`. Cada paquete declara sus
errores; se envuelven con `%w` para agregar contexto; el menú los traduce a mensajes con
pistas y la API a códigos HTTP, a partir de los mismos errores. Un archivo dañado no se
sobrescribe, y `recover` evita que un fallo inesperado cierre el menú.

**Retroalimentación atendida.** En la Etapa 2 el profesor señaló que `menu.go` descartaba
los errores de lectura (`nombre, _ := p.leer(...)`). Ahora `leer` devuelve `error`, cada
opción lo revisa, y si la entrada termina (Ctrl+D) el programa guarda y se cierra en
orden. Lo comprueba la prueba `TestEntradaTerminadaAMitad`.

## Pruebas

`go test ./...` ejecuta pruebas en los seis paquetes. Usan tablas de casos y comprueban
sobre todo los errores: validaciones, setters que conservan el valor, el orden del
ranking, que los datos sobrevivan a guardar y cargar, archivos dañados, entrada cortada,
`recover`, los 13 servicios con sus códigos HTTP, que las respuestas sean JSON válido y
50 peticiones simultáneas.

## Historia del proyecto

| Etapa | Semanas | Enfoque |
|---|---|---|
| 1 · AA1 | S1–S2 | Funciones sueltas en paquetes, datos en `map[string]string` |
| 2 · AA2 (avance) | S3–S4 | Structs con métodos y constructores |
| 3 · AA2 (entrega) | S5–S6 | Encapsulación, errores, interfaces, persistencia y pruebas |
| 4 · Proyecto final | S7–S8 | Servicios web JSON |
