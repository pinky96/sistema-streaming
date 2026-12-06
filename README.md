# Sistema de Gestión de Streaming

Proyecto de Programación Orientada a Objetos (UIDE), desarrollado en Go.

| Etapa | Trabajo | Enfoque |
|-------|---------|---------|
| 1 | Aprendizaje Autónomo 1: planeación | Funciones sueltas en paquetes, datos en `map[string]string` |
| 2 | Desarrollo del sistema de gestión | **Structs con métodos y constructores, encapsulación, manejo de errores e interfaces** |

## Cómo compilar y ejecutar

```bash
go build ./...   # compila todos los paquetes
go vet ./...     # revisión estática
go run .         # abre el menú interactivo (trae datos de ejemplo cargados)
```

Solo se usa la biblioteca estándar de Go (`fmt`, `errors`, `strings`, `strconv`,
`sort`, `bufio`, `os`, `time`).

## Estructura

```
sistema-streaming/
├── main.go                  → struct Plataforma, datos de ejemplo y arranque
├── menu.go                  → menú de consola; único lugar donde se muestran los errores
├── usuarios/
│   ├── usuario.go           → struct Usuario + errores del paquete
│   └── registro.go          → struct Registro (alta, inicio de sesión, listado)
├── catalogo/
│   ├── contenido.go         → interfaz Contenido + datosBase (campos comunes)
│   ├── pelicula.go          → struct Pelicula   (implementa Contenido)
│   ├── serie.go             → struct Serie      (implementa Contenido)
│   ├── catalogo.go          → struct Catalogo   (agregar, buscar, filtrar, listar)
│   └── errores.go           → errores del paquete
├── reproduccion/
│   └── reproductor.go       → struct Reproductor (reproducir, historial, favoritos)
└── docs/
    └── guion_video.md       → guion del video
```

## De funciones (Etapa 1) a structs (Etapa 2)

Cada funcionalidad definida en el Aprendizaje Autónomo 1 se conserva y pasa a
ser un método del struct responsable:

| Funcionalidad (AA1) | Etapa 1: función suelta | Etapa 2: struct y método |
|---|---|---|
| Registrar usuario | `usuarios.RegistrarUsuario(map, ...)` | `Registro.Registrar(nombre, correo)` |
| Iniciar sesión | `usuarios.IniciarSesion(map, correo)` | `Registro.IniciarSesion(correo)` |
| Listar usuarios | `usuarios.ListarUsuarios(map)` | `Registro.Listar()` |
| Agregar contenido | `catalogo.AgregarContenido(slice, ...)` | `NuevaPelicula` / `NuevaSerie` + `Catalogo.Agregar(c)` |
| Buscar contenido | `catalogo.BuscarContenido(slice, titulo)` | `Catalogo.Buscar(titulo)` |
| Filtrar por género | `catalogo.FiltrarPorGenero(slice, genero)` | `Catalogo.FiltrarPorGenero(genero)` |
| Listar catálogo | `catalogo.ListarCatalogo(slice)` | `Catalogo.Todos()` + `catalogo.Listar(...)` |
| Reproducir | `reproduccion.ReproducirContenido(slice, titulo)` | `Reproductor.Reproducir(c)` |
| Agregar a favoritos | `reproduccion.AgregarAFavoritos(slice, titulo)` | `Reproductor.AgregarAFavoritos(c)` |
| Ver historial | `reproduccion.VerHistorial(slice)` | `Reproductor.Historial()` |
| *(nuevo)* Ver favoritos | — | `Reproductor.Favoritos()` |
| *(nuevo)* Cambiar nombre | — | `Usuario.SetNombre(nombre)` |

## Decisiones de diseño

### 1. Entidades elegidas

Son los sustantivos del problema: una **persona usuaria** (`Usuario`) que
pertenece a un **registro** de cuentas (`Registro`), **contenidos** de dos tipos
(`Pelicula` y `Serie`) agrupados en un **catálogo** (`Catalogo`), y la
**actividad** de cada usuario (`Reproductor`). `Plataforma` (en `main`) une los
tres módulos y guarda quién tiene la sesión abierta.

Separé `Usuario` de `Reproductor` para que el paquete `usuarios` no dependa del
catálogo: un usuario existe aunque nunca haya reproducido nada.

### 2. Slice o map

Cada struct guarda sus datos en un campo. Elegí map o slice según para qué se usa ese campo:

| Archivo | Struct → campo | Tipo | Qué guarda | Por qué ese tipo |
|---|---|---|---|---|
| `usuarios/registro.go` | `Registro` → `usuarios` | map (clave: correo) | Las cuentas registradas | Al iniciar sesión se busca por correo; con un map se encuentra directo y se detecta si el correo ya existe. |
| `catalogo/catalogo.go` | `Catalogo` → `contenidos` | map (clave: título) | Las películas y series | Lo que más se hace es buscar por título y evitar títulos repetidos. |
| `catalogo/catalogo.go` | `Catalogo` → `orden` | slice | Los títulos en orden de llegada | Un map no recuerda el orden; este slice sirve para listar el catálogo siempre igual. |
| `reproduccion/reproductor.go` | `Reproductor` → `historial` | slice | Lo que el usuario reprodujo | Importa el orden (qué se vio primero) y se puede ver lo mismo dos veces. |
| `reproduccion/reproductor.go` | `Reproductor` → `favoritos` | map (clave: título) | Lo que marcó como favorito | Un favorito no se repite; el map lo comprueba al instante. |

**Regla que seguí:** map cuando busco por una clave (correo o título) o no quiero repetidos; slice cuando importa el orden.

### 3. Receptor de valor o de puntero

- **Getters** (`Titulo()`, `Nombre()`, `Duracion()`…) usan **receptor de
  valor**: solo leen y no modifican el struct.
- **Setters y métodos que modifican** (`SetNombre`, `SetAnio`, `Agregar`,
  `Reproducir`…) usan **receptor puntero**: con receptor de valor Go trabajaría
  sobre una copia y el cambio se perdería al salir del método.
- Los **constructores devuelven punteros** (`*Usuario`, `*Pelicula`…) y los maps
  guardan punteros, para que un cambio, como el nombre de un usuario, se vea en
  todas partes donde se usa ese objeto.

### 4. Encapsulación

- Todos los campos están en minúscula (**no exportados**). Desde otro paquete
  solo se accede por métodos al estilo Go: `Titulo()` / `SetTitulo()`.
- Los setters **validan** antes de asignar. Si el dato es inválido devuelven un
  error y el campo conserva su valor anterior.
- Los constructores `NuevoX` son la única forma de crear objetos válidos e
  inicializan los maps internos (un map `nil` produce *panic* al escribir).
- `Usuario` no tiene `SetCorreo` a propósito: el correo es la clave del map del
  `Registro`, y cambiarlo dejaría el map inconsistente.
- `Reproductor.Historial()` devuelve una **copia** del slice, para que nadie
  pueda alterar el historial real desde afuera.
- `datosBase` (los campos comunes de los contenidos) no se exporta. `Pelicula`
  y `Serie` lo **embeben** (composición en lugar de herencia, que Go no tiene).

### 5. Manejo de errores

- Toda función que puede fallar devuelve `error` como último valor, y quien la
  llama siempre lo revisa: no se ignora ningún error con `_`.
- Cada paquete declara **errores propios** (`ErrNoEncontrado`, `ErrDuplicado`,
  `ErrDatoInvalido`, `ErrCorreoInvalido`, `ErrUsuarioNoExiste`,
  `ErrYaEnFavoritos`…).
- Se **envuelven** con `fmt.Errorf("%w: ...")` para añadir contexto (qué título,
  qué correo) sin perder el tipo de error.
- El menú (`menu.go`) es el único lugar que muestra errores. Usa `errors.Is`
  para dar una pista distinta según el tipo, y el programa nunca se cierra por
  un dato mal ingresado.

### 6. Interfaz y polimorfismo

`catalogo.Contenido` define `Titulo`, `Genero`, `Anio`, `Tipo`, `Ficha` y
`Reproducir`. La implementan **dos structs**, `Pelicula` y `Serie` (en Go la
implementación es implícita: basta con tener los métodos).

Se usa de forma polimórfica en:

- `Catalogo` guarda `Contenido`, no un tipo concreto.
- `catalogo.Listar` llama a `Ficha()` y cada tipo responde con su formato.
- `Reproductor.Reproducir(c Contenido)` llama a `c.Reproducir()`: la película
  muestra su duración y la serie empieza en T1:E1, sin ningún `if` por tipo.

Para agregar, por ejemplo, un `Documental`, basta con crear el struct con esos
métodos. El catálogo, el reproductor y el menú no cambian.

### 7. Comentarios

Toda función, tipo y error exportado tiene un comentario de documentación que
empieza con su nombre (convención de Go, visible con `go doc`). En las partes
complejas el comentario explica **por qué** se hizo así: el map más el slice del
catálogo, la falta de `SetCorreo`, la copia del historial y el uso de `errors.Is`.

## Video

Enlace del video: *(agregar URL)*
