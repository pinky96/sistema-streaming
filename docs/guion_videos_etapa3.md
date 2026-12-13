# Guiones de los videos: Etapa 3

La entrega pide **dos videos**: uno explicativo del avance y uno de demostración
de funcionalidades. Lo que va entre `[ ]` es lo que debe verse en pantalla y lo
que va en `código` es lo que se escribe en la terminal.

---

# VIDEO 1: Explicación del avance (≈ 8 min)

### 1. Introducción (0:00 – 0:40)
`[Portada: nombre, materia, UIDE, github.com/pinky96/sistema-streaming]`

> "Hola, soy [nombre] y este es el avance final de mi Sistema de Gestión de
> Streaming en Go. En la etapa anterior pasé de funciones sueltas a structs con
> encapsulación, manejo de errores y una interfaz. En esta etapa apliqué los
> temas de la Unidad 3: dividí la interfaz en interfaces más pequeñas, creé un
> tipo de error propio, agregué una segunda interfaz para guardar los datos,
> calificaciones con un ranking y pruebas automáticas. Empiezo por la corrección
> que me pidió el profesor."

### 2. Corrección de la retroalimentación (0:40 – 2:00)
`[README.md → sección "Corrección de la retroalimentación de la Etapa 2"]`

> "En la Etapa 2 el comentario fue revisar los errores de lectura que descartaba
> en `menu.go`. Tenía razón: `leer` devolvía el texto y un `ok`, y en casi todas
> las opciones yo escribía `nombre, _ := p.leer(...)`. Ese guion bajo tiraba la
> información de si la lectura funcionó. Si la entrada se terminaba en medio de un
> registro, el programa seguía con un nombre vacío."

`[menu.go → función leer y la variable errEntradaTerminada]`

> "Ahora `leer` devuelve un `error`. Si ya no hay entrada devuelve
> `errEntradaTerminada`, y si el lector falló también lo informa, cosa que antes
> no revisaba nunca."

`[menu.go → registrarUsuario, mostrando los dos if err != nil]`

> "Cada opción revisa el error de cada lectura y lo devuelve."

`[menu.go → Ejecutar, el errors.Is(err, errEntradaTerminada)]`

> "Y `Ejecutar` lo reconoce con `errors.Is`, sale del menú sin mostrarlo como
> error del usuario y guarda los datos antes de cerrar. Ya no queda ningún error
> descartado en todo el proyecto, y hay una prueba automática que lo comprueba."

### 3. Clases del sistema (2:00 – 2:50)
`[README.md → tabla "Clases del sistema" y el diagrama]`

> "Go no tiene clases, usa structs con métodos. En esta tabla relaciono cada
> struct con las funcionalidades del plan: `Registro` registra e inicia sesión,
> `Catalogo` busca y filtra, `Reproductor` reproduce, guarda favoritos, historial
> y ahora calificaciones. Los nuevos son `Documental`, `ErrorValidacion`,
> `ArchivoJSON` y `Memoria`. En el diagrama se ven las dos interfaces del sistema:
> `Contenido`, que cumplen los tres tipos de contenido, y `Almacen`, que cumplen
> los dos lugares donde se puede guardar."

### 4. Interfaces compuestas y Documental (2:50 – 4:00)
`[catalogo/contenido.go → Describible, Reproducible y Contenido]`

> "Antes tenía una sola interfaz grande. Ahora la dividí en dos con una sola
> responsabilidad cada una: `Describible`, lo necesario para mostrar un
> contenido, y `Reproducible`, lo necesario para reproducirlo. `Contenido` se arma
> juntando las dos. Así cada función pide solo lo que usa: `Listar` solo necesita
> describir, así que pide `Describible`."

`[las líneas var _ Contenido = (*Pelicula)(nil)]`

> "En Go no se escribe 'implements': basta con tener los métodos. Estas líneas
> le piden al compilador que verifique que los tres tipos cumplen la interfaz; si
> a alguno le falta un método, el programa no compila."

`[catalogo/documental.go]`

> "Para probar que la interfaz sirve agregué un tercer tipo, `Documental`, que
> además tiene un tema. Solo creé este archivo. El catálogo, el reproductor y el
> ranking funcionan con documentales sin haber cambiado ni una línea, porque
> trabajan con la interfaz. Eso es el polimorfismo."

### 5. Error propio (4:00 – 5:00)
`[catalogo/errores.go → struct ErrorValidacion]`

> "En Go, `error` también es una interfaz: cualquier tipo con un método
> `Error() string` es un error. Creé `ErrorValidacion`, un error que además del
> mensaje guarda qué campo falló. Su método `Unwrap` lo conecta con
> `ErrDatoInvalido`, así el código que solo pregunta '¿es un dato inválido?' con
> `errors.Is` sigue funcionando."

`[menu.go → mensajeDeError, el case errors.As]`

> "En el menú uso `errors.As`, que busca un error de ese tipo y me deja leer sus
> campos. Así el mensaje le dice a la persona exactamente qué campo revisar."

### 6. Persistencia con la interfaz Almacen (5:00 – 6:30)
`[persistencia/almacen.go → interfaz Almacen]`

> "Antes, al cerrar el programa se perdía todo. Creé la interfaz `Almacen` con
> dos métodos, `Guardar` y `Cargar`. La implementan `ArchivoJSON`, que guarda en
> un archivo, y `Memoria`, que uso en las pruebas para no crear archivos. La
> plataforma solo conoce la interfaz: podría guardar en una base de datos sin
> cambiarla."

`[almacen.go → ContenidoDTO]`

> "Hubo un problema con la encapsulación: la librería de JSON solo puede leer
> campos públicos, y mis campos son privados. En lugar de abrirlos, usé structs
> aparte, llamados DTO, que solo sirven para el archivo. Al cargar, los objetos se
> reconstruyen con los constructores, así que si alguien edita el archivo y pone
> un año imposible, se rechaza igual que en el menú."

`[archivo_json.go → Cargar]`

> "`Cargar` distingue tres casos: si el archivo no existe es la primera vez y se
> cargan datos de ejemplo; si existe pero está dañado se avisa y **no** se
> sobrescribe, para no perder la información; y cualquier otro problema del disco
> se informa con contexto."

### 7. Calificaciones y ranking (6:30 – 7:20)
`[reproduccion/ranking.go → función Ranking]`

> "Cada usuario puede calificar de 1 a 5 estrellas lo que ya vio; las
> calificaciones van en un map porque hay una sola por contenido. El ranking junta
> las de todos en dos pasos: primero un map con el título como clave suma
> estrellas y cuenta votos, porque el mismo contenido aparece en varios usuarios.
> Después lo paso a un slice, porque un map no tiene orden, y lo ordeno por
> promedio, luego por votos y luego por título."

### 8. Pruebas y cierre (7:20 – 8:00)
`[Terminal: go test ./...]`

> "Por último, agregué pruebas automáticas en todos los paquetes. Revisan sobre
> todo los errores: que cada dato inválido se rechace con el error correcto, que
> los datos sobrevivan a guardar y cargar, y que el menú aguante una entrada
> cortada. En el siguiente video muestro todo funcionando. Gracias."

---

# VIDEO 2: Demostración de funcionalidades (≈ 7 min)

**Antes de grabar:** abre la terminal en la carpeta del proyecto y borra los datos
de ejecuciones anteriores con `rm streaming.json` (en Windows: `del streaming.json`).

### 1. Pruebas automáticas (0:00 – 0:40)
`go test -v ./...`

> "Primero corro las pruebas: todas pasan. Por ejemplo, `TestEntradaTerminadaAMitad`
> es la que comprueba la corrección del menú."

### 2. Primera ejecución y catálogo (0:40 – 1:20)
`go run .` → **4**

> "Como no hay datos guardados, carga los de ejemplo. En el catálogo ya aparece un
> documental, con su tema, junto a las películas y las series."

### 3. Agregar documental y error de validación (1:20 – 2:20)
**9** → `Mar de Fondo` → `Documental` → `1500` → `60` → `Océano`

> "Si pongo un año imposible, el error dice exactamente qué campo revisar. Eso
> viene del `ErrorValidacion` y `errors.As`."

**9** → `Mar de Fondo` → `Documental` → `2024` → `60` → `Océano` → **4**

> "Con datos correctos se agrega y aparece en el catálogo."

### 4. Calificar con validaciones (2:20 – 3:40)
**2** → `ana@correo.com`
**10** → `voces del yasuní` *(en minúsculas a propósito)*

> "Busca sin importar mayúsculas y el documental se reproduce con su propio
> mensaje."

**14** → `Río Arriba`

> "Ana no ha visto esta película, así que no puede calificarla, y el sistema avisa
> antes de pedir las estrellas."

**14** → `Voces del Yasuní` → `7`

> "Siete estrellas no es válido."

**14** → `Voces del Yasuní` → `5`

> "Con cinco sí se guarda."

### 5. Segundo usuario y ranking (3:40 – 4:40)
**2** → `luis@correo.com`
**10** → `Voces del Yasuní` → **14** → `Voces del Yasuní` → `4`
**10** → `Río Arriba` → **14** → `Río Arriba` → `3`
**16**

> "El ranking junta las calificaciones de los dos usuarios. Voces del Yasuní tiene
> 4,5 de promedio con dos votos y queda primero; Río Arriba tiene 3."

**13**

> "En favoritos también aparecen mis calificaciones."

### 6. Guardar y volver a abrir (4:40 – 5:30)
**0**

> "Al salir se guardan los datos en `streaming.json`."

`[Abrir streaming.json en VS Code un momento]`

> "Este es el archivo: usuarios, contenidos con su tipo, y la actividad de cada
> usuario."

`go run .` → **16**

> "Al volver a abrir dice 'Datos cargados' y el ranking sigue igual: no se perdió
> nada."

### 7. Entrada cortada: la corrección del profesor (5:30 – 6:10)
**1** → `Carla` → *(en lugar del correo, presionar Ctrl+D; en Windows Ctrl+Z y Enter)*

> "Simulo que la entrada se termina en medio del registro. Antes el programa
> seguía con datos vacíos; ahora reconoce el fin de la entrada, no crea un usuario
> a medias, guarda y se cierra ordenadamente."

### 8. Archivo dañado (6:10 – 7:00)
`cp streaming.json respaldo.json` *(Windows: `copy streaming.json respaldo.json`)*

`[En VS Code, borrar la última llave } de streaming.json y guardar]`

`go run .` → **17** → **0**

> "Si el archivo está dañado, el sistema lo dice, arranca con datos de ejemplo y
> desactiva el guardado: si intento guardar, se niega, para no sobrescribir el
> archivo y perder la información."

`mv respaldo.json streaming.json` *(Windows: `move respaldo.json streaming.json`)*

> "Recupero el respaldo y todo vuelve a la normalidad. Esa fue la demostración.
> Gracias."
