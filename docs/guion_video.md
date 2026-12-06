# Guion del video: Desarrollo del Sistema de Gestión (≈ 10 min)

Es un solo video con dos partes: explicación del diseño y demostración.
Lo que va entre `[ ]` es lo que debe verse en pantalla.

---

## PARTE 1: Explicación del diseño

### 1. Introducción (0:00 – 0:30)
`[Portada: nombre, materia, UIDE, github.com/pinky96/sistema-streaming]`

> "Hola, soy [nombre] y este es el desarrollo de mi Sistema de Gestión de
> Streaming en Go. En el Aprendizaje Autónomo 1 lo hice con funciones sueltas y
> datos en maps de strings. En esta etapa lo convertí a structs con métodos y
> constructores, y le agregué encapsulación, manejo de errores e interfaces. Es
> el mismo repositorio. Primero explico el diseño y después lo muestro
> funcionando."

### 2. Del AA1 a los structs (0:30 – 1:30)
`[README.md → tabla "De funciones (Etapa 1) a structs (Etapa 2)"]`

> "Conservé todas las funcionalidades del AA1: registrar, iniciar sesión, listar
> usuarios, agregar, buscar, filtrar y listar contenido, reproducir, favoritos e
> historial. La diferencia es que ahora cada una es un método del struct
> responsable. Por ejemplo, `usuarios.RegistrarUsuario` pasó a ser
> `Registro.Registrar`, y `catalogo.BuscarContenido` ahora es `Catalogo.Buscar`.
> Además agregué ver favoritos y cambiar el nombre."

`[Árbol de carpetas en VS Code]`

> "Mantuve los tres paquetes de la etapa anterior: `usuarios`, `catalogo` y
> `reproduccion`. Elegí estas entidades porque son los sustantivos del
> problema: el usuario, el registro de cuentas, la película, la serie, el
> catálogo y el reproductor, que guarda la actividad de cada usuario. Separé
> el usuario del reproductor para que `usuarios` no dependa del catálogo."

### 3. Slice o map (1:30 – 2:40)
`[catalogo/catalogo.go → struct Catalogo]`

> "En el catálogo combiné un map y un slice. El map, con el título como clave,
> sirve porque lo que más hago es buscar por título y evitar duplicados. Pero un
> map de Go no guarda el orden, así que el slice `orden` recuerda en qué orden
> se agregó cada contenido para listarlos siempre igual. Los dos campos son
> privados y solo cambian con `Agregar`, así que nunca se desincronizan."

`[usuarios/registro.go → map[string]*Usuario]`

> "Los usuarios van en un map con el correo como clave, porque al iniciar sesión
> busco por correo."

`[reproduccion/reproductor.go → historial y favoritos]`

> "En el reproductor, el historial es un slice porque importa el orden y se
> puede ver algo dos veces. Los favoritos son un map porque no se pueden
> repetir."

### 4. Receptor de valor o de puntero (2:40 – 3:30)
`[usuarios/usuario.go → Nombre() y SetNombre()]`

> "Los getters, como `Nombre()`, usan receptor de valor porque solo leen. Los
> setters, como `SetNombre`, usan receptor puntero, `(u *Usuario)`. Si fuera de
> valor, Go cambiaría una copia y el cambio se perdería."

`[registro.go → map[string]*Usuario]`

> "Por eso los constructores devuelven punteros y el registro guarda
> `*Usuario`. Cuando cambie mi nombre, el cambio se verá también en la lista de
> usuarios. Lo voy a mostrar en la demo."

### 5. Encapsulación (3:30 – 4:40)
`[catalogo/contenido.go → datosBase y sus setters]`

> "Todos los campos están en minúscula: no se exportan. Desde afuera solo se
> accede con métodos al estilo Go, `Titulo()` y `SetTitulo()`. Los setters
> validan antes de asignar: `SetAnio` rechaza años antes de 1888, el año de la
> primera película. Si el dato es inválido, devuelven un error y el campo no
> cambia."

`[pelicula.go → struct Pelicula con datosBase embebido]`

> "Go no tiene herencia, así que uso composición: `Pelicula` y `Serie` embeben
> `datosBase` y reutilizan sus campos y validaciones."

`[usuario.go → comentario de Correo()]`

> "Una decisión a propósito: `Usuario` no tiene `SetCorreo`, porque el correo es
> la clave del map. Si se pudiera cambiar, el registro quedaría inconsistente."

`[reproductor.go → Historial()]`

> "Y `Historial()` devuelve una copia, para que nadie pueda borrar el historial
> real desde afuera."

### 6. Manejo de errores (4:40 – 5:40)
`[catalogo/errores.go]`

> "Cada paquete tiene sus propios errores: `ErrNoEncontrado`, `ErrDuplicado`,
> `ErrDatoInvalido`, `ErrCorreoInvalido`, entre otros."

`[catalogo.go → Buscar()]`

> "Las funciones que pueden fallar devuelven un `error`. `Buscar` lo envuelve
> con `fmt.Errorf` y `%w`, que añade el título buscado sin perder el tipo de
> error."

`[menu.go → Ejecutar() y mensajeDeError()]`

> "Cada opción del menú devuelve su error, y este es el único lugar donde se
> muestran. Con `errors.Is` reconozco el tipo y doy una pista distinta. Ningún
> error se ignora y el programa nunca se cierra por un dato mal escrito."

### 7. Interfaz y polimorfismo (5:40 – 6:40)
`[contenido.go → interface Contenido]`

> "La interfaz `Contenido` define `Titulo`, `Genero`, `Anio`, `Tipo`, `Ficha` y
> `Reproducir`. La implementan dos structs, `Pelicula` y `Serie`. En Go no se
> escribe `implements`: basta con tener los métodos."

`[pelicula.go y serie.go lado a lado → Reproducir()]`

> "Cada una reproduce distinto: la película muestra su duración y la serie
> empieza en temporada 1, episodio 1."

`[reproductor.go → Reproducir(c catalogo.Contenido)]`

> "El reproductor recibe un `Contenido` y llama a `c.Reproducir()` sin saber si
> es película o serie, y sin ningún `if` por tipo. Eso es polimorfismo. Si
> mañana agrego un `Documental`, solo implemento la interfaz."

### 8. Comentarios (6:40 – 7:00)
`[Pasar por varios comentarios]`

> "Todo lo exportado está documentado con comentarios que empiezan con su
> nombre, como pide Go. En las partes complejas explico el porqué: el map más el
> slice, la ausencia de `SetCorreo` y la copia del historial. Todas estas
> decisiones también están en el README."

---

## PARTE 2: Demostración

### 9. Compila y corre (7:00 – 7:15)
`[Terminal: go build ./... → go vet ./... → go run .]`

> "Compila y pasa `go vet` sin errores. Lo ejecuto: el menú arranca con datos
> de ejemplo cargados."

### 10. Usuarios (7:15 – 7:55)
| Escribir | Se ve |
|---|---|
| `1` → `Pinky` → `pinkycorreo` | ✖ correo inválido |
| `1` → `Pinky` → `pinky@correo.com` | ✔ Cuenta creada |
| `1` → `Otra` → `PINKY@correo.com` | ✖ el correo ya está registrado |
| `3` | lista ordenada de usuarios |

> "El constructor rechaza el correo sin arroba. Con datos correctos se crea la
> cuenta. Si repito el correo, aunque sea en mayúsculas, el map lo detecta."

### 11. Catálogo (7:55 – 8:45)
| Escribir | Se ve |
|---|---|
| `4` | películas y series juntas, cada una con su formato |
| `5` → `río arriba` | ✔ Encontrado |
| `5` → `xyz` | ✖ contenido no encontrado → pista |
| `6` → `documental` | una película y una serie |
| `7` → `Yasuní Vivo` → `Documental` → `1500` → `90` | ✖ el año debe estar entre 1888 y … |
| `7` → `Yasuní Vivo` → `Documental` → `abc` | ✖ se esperaba un número entero |
| `7` → `Yasuní Vivo` → `Documental` → `2025` → `88` | ✔ Agregada |

> "En el listado, películas y series conviven porque las dos son `Contenido`. La
> búsqueda no distingue mayúsculas. Un año imposible lo rechaza el setter, y
> letras donde va un número las rechaza el menú."

### 12. Mi cuenta: polimorfismo (8:45 – 9:35)
| Escribir | Se ve |
|---|---|
| `9` | ✖ primero inicia sesión |
| `2` → `pinky@correo.com` | ✔ Bienvenida/o |
| `9` → `la nube andina` | ▶ película con duración |
| `9` → `código abierto` | ▶ serie T1:E1 |
| `10` → `Río Arriba` y otra vez `10` → `río arriba` | ✔ y luego ✖ ya está en favoritos |
| `11` | historial en orden |

> "Sin sesión no se puede reproducir. Ya dentro, reproduzco una película y una
> serie con el mismo método, y cada una muestra su propio mensaje: es el
> polimorfismo. El favorito no se repite y el historial queda en orden."

### 13. Encapsulación en acción (9:35 – 9:55)
| Escribir | Se ve |
|---|---|
| `13` → `P` | ✖ nombre inválido |
| `13` → `Pinky M` | ✔ Nombre actualizado |
| `3` | la lista ya muestra "Pinky M" |

> "El setter valida, y como el registro guarda un puntero, el cambio aparece
> también en la lista de usuarios."

### 14. Cierre (9:55 – 10:10)
`[GitHub: repositorio, commits y README]`

> "Funcionan todas las funcionalidades del AA1, más dos nuevas. El código y el
> README con las decisiones de diseño están en el repositorio. Gracias."
