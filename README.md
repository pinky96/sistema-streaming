# Sistema de Gestión de Streaming

Proyecto de Programación Orientada a Objetos (UIDE), desarrollado en Go.

| Etapa | Trabajo | Enfoque |
|-------|---------|---------|
| 1 | Aprendizaje Autónomo 1: planeación | Funciones sueltas en paquetes, datos en `map[string]string` |
| 2 | Desarrollo del sistema de gestión | Structs con métodos y constructores, encapsulación, manejo de errores e interfaz `Contenido` |
| 3 | Continuación del plan y desarrollo del sistema (Unidad 3) | **Interfaces compuestas, error propio, persistencia con la interfaz `Almacen`, calificaciones y ranking, pruebas automáticas** |

## Cómo compilar, probar y ejecutar

```bash
go build ./...    # compila todos los paquetes
go vet ./...      # revisión estática
go test ./...     # corre las pruebas automáticas (go test -v ./... para ver cada una)
go run .          # abre el menú interactivo
```

La primera vez se cargan datos de ejemplo. Al salir (opción 0, o cuando termina la
entrada) todo se guarda en `streaming.json`, y la próxima ejecución continúa desde
ahí. Para volver a empezar, borra ese archivo.

Solo se usa la biblioteca estándar de Go. Requiere Go 1.21 o superior.

## Estructura

```
sistema-streaming/
├── main.go                  → struct Plataforma: arranque, carga y guardado
├── menu.go                  → menú de consola; único lugar donde se muestran los errores
├── main_test.go             → pruebas del menú (entrada simulada)
├── usuarios/
│   ├── usuario.go           → struct Usuario + errores del paquete
│   ├── registro.go          → struct Registro (alta, inicio de sesión, listado)
│   └── usuarios_test.go
├── catalogo/
│   ├── contenido.go         → interfaces Describible, Reproducible y Contenido + datosBase
│   ├── pelicula.go          → struct Pelicula     (implementa Contenido)
│   ├── serie.go             → struct Serie        (implementa Contenido)
│   ├── documental.go        → struct Documental   (implementa Contenido)  ← Etapa 3
│   ├── catalogo.go          → struct Catalogo (agregar, buscar, filtrar, listar)
│   ├── errores.go           → errores del paquete + tipo ErrorValidacion  ← Etapa 3
│   └── catalogo_test.go
├── reproduccion/
│   ├── reproductor.go       → struct Reproductor (reproducir, historial, favoritos, calificar)
│   ├── ranking.go           → Ranking de mejor calificados                ← Etapa 3
│   └── reproductor_test.go
├── persistencia/                                                          ← Etapa 3
│   ├── almacen.go           → interfaz Almacen, errores y DTOs del archivo
│   ├── archivo_json.go      → ArchivoJSON (implementa Almacen, guarda en disco)
│   ├── memoria.go           → Memoria     (implementa Almacen, para pruebas)
│   ├── conversion.go        → Exportar / Importar entre objetos y archivo
│   └── persistencia_test.go
└── docs/
    ├── guion_video_etapa2.md
    └── guion_videos_etapa3.md  → guiones del video explicativo y del de demostración
```

## Etapa 3: qué se agregó y dónde está

| Pedido de la tarea | Dónde se ve en el código |
|---|---|
| Identificar las clases y acoplarlas a las funcionalidades | Sección [Clases del sistema](#clases-del-sistema) de este README |
| Encapsulación | Todos los campos siguen privados; `Documental` y `Memoria` también. `Calificaciones()` y `Historial()` devuelven copias. Los DTOs de `persistencia` permiten guardar sin abrir los campos de los structs |
| Manejo de errores | `catalogo/errores.go` (tipo `ErrorValidacion`), `menu.go` (`errors.As`, `recover`, fin de entrada), `persistencia/archivo_json.go` (archivo inexistente, dañado, `errors.Join`) |
| Interfaces | `Describible` + `Reproducible` → `Contenido`; `Almacen` con dos implementaciones; `error`, `io.Reader` y `fmt.Stringer` de la biblioteca estándar |
| Estructuras de datos | `Ranking` (map para acumular + slice para ordenar), calificaciones en map, ver [Slice o map](#2-slice-o-map) |
| Comentarios en lo complejo | `Ranking`, `ErrorValidacion`, `ComoContenido`, `ArchivoJSON.Guardar`, `ejecutarOpcion`, `contenidoADTO` |

Funcionalidades nuevas en el menú: **9** agregar documental, **14** calificar
(1 a 5 estrellas, solo lo que ya viste), **16** mejor calificados y **17** guardar.
Además, los datos se guardan al salir y se recuperan al volver a abrir.

## Corrección de la retroalimentación de la Etapa 2

> *"Revisa solo los errores de lectura que descartas en `menu.go`."*

**El problema:** `leer` devolvía `(texto, ok)`, y casi todas las opciones hacían
`nombre, _ := p.leer(...)`. Si la entrada se terminaba a mitad de una opción
(Ctrl+D), el `ok` en `false` se ignoraba y la opción seguía con un texto vacío.
`leerEntero` hacía lo mismo y reportaba "se esperaba un número" cuando el problema
real era que ya no había entrada.

**La solución:**

1. `leer` ahora devuelve `(string, error)`. Si no hay más entrada devuelve
   `errEntradaTerminada`; si el lector falló, envuelve ese error también
   (`p.entrada.Err()`), que antes nunca se consultaba.
2. Cada opción revisa el error de **cada** lectura y lo devuelve con `return`.
3. `Ejecutar` reconoce `errEntradaTerminada` con `errors.Is`, sale del bucle sin
   mostrarlo como error del usuario y guarda los datos antes de cerrar.
4. Ya no queda ningún error descartado con `_` en el proyecto (ni en las pruebas).
   Donde el código sí tenía que limpiar después de un fallo (borrar el archivo
   temporal), los dos errores se informan juntos con `errors.Join`.
5. La prueba `TestEntradaTerminadaAMitad` (en `main_test.go`) lo comprueba: con la
   entrada cortada a mitad del registro, no se crea ningún usuario a medias y los
   datos se guardan.

## Clases del sistema

Go no tiene clases: usa **structs con métodos**. Esta tabla relaciona cada struct
con las funcionalidades del plan (AA1) que cumple.

| Struct (paquete) | Responsabilidad | Funcionalidades del plan | Interfaces que cumple |
|---|---|---|---|
| `Usuario` (usuarios) | Datos de una persona usuaria | Cambiar nombre | `fmt.Stringer` |
| `Registro` (usuarios) | Guardar las cuentas | Registrar, iniciar sesión, listar usuarios | — |
| `Pelicula` (catalogo) | Contenido de una sola pieza | Agregar película, reproducir | `Contenido` |
| `Serie` (catalogo) | Contenido con temporadas y episodios | Agregar serie, reproducir | `Contenido` |
| `Documental` (catalogo) | Contenido con tema | Agregar documental, reproducir | `Contenido` |
| `Catalogo` (catalogo) | Agrupar los contenidos | Buscar, filtrar por género, listar | — |
| `ErrorValidacion` (catalogo) | Error con el campo que falló | Mensajes claros al validar | `error` |
| `Reproductor` (reproduccion) | Actividad de un usuario | Reproducir, favoritos, historial, calificar | — |
| `ArchivoJSON` (persistencia) | Guardar en disco | Guardar y cargar los datos | `Almacen` |
| `Memoria` (persistencia) | Guardar en memoria (pruebas) | Probar sin crear archivos | `Almacen` |
| `Plataforma` (main) | Unir los módulos y la sesión | Menú, carga al iniciar, guardado al salir | — |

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
    Catalogo o-- Contenido : guarda
    Registro o-- Usuario : guarda
    Reproductor --> Usuario : pertenece a
    Reproductor o-- Contenido : historial, favoritos, calificaciones
    Plataforma --> Registro
    Plataforma --> Catalogo
    Plataforma --> Reproductor
    Plataforma --> Almacen : usa la interfaz
```

## Decisiones de diseño

### 1. Entidades elegidas

Son los sustantivos del problema: una **persona usuaria** (`Usuario`) que
pertenece a un **registro** de cuentas (`Registro`), **contenidos** de tres tipos
(`Pelicula`, `Serie`, `Documental`) agrupados en un **catálogo** (`Catalogo`), y
la **actividad** de cada usuario (`Reproductor`). En la Etapa 3 se agrega el
**almacén** donde se guarda todo (`Almacen`).

Separé `Usuario` de `Reproductor` para que el paquete `usuarios` no dependa del
catálogo: un usuario existe aunque nunca haya reproducido nada.

### 2. Slice o map

Regla que seguí: **map** cuando busco por una clave (correo o título) o no quiero
repetidos; **slice** cuando importa el orden.

| Archivo | Struct → campo | Tipo | Por qué ese tipo |
|---|---|---|---|
| `usuarios/registro.go` | `Registro` → `usuarios` | map (clave: correo) | Al iniciar sesión se busca por correo y se detectan correos repetidos. |
| `catalogo/catalogo.go` | `Catalogo` → `contenidos` | map (clave: título) | Lo que más se hace es buscar por título y evitar repetidos. |
| `catalogo/catalogo.go` | `Catalogo` → `orden` | slice | Un map no recuerda el orden; este slice permite listar siempre igual. |
| `reproduccion/reproductor.go` | `Reproductor` → `historial` | slice | Importa el orden y se puede ver lo mismo dos veces. |
| `reproduccion/reproductor.go` | `Reproductor` → `favoritos` | map (clave: título) | Un favorito no se repite. |
| `reproduccion/reproductor.go` | `Reproductor` → `calificaciones` | map (clave: título) | Una calificación por contenido; calificar otra vez reemplaza. |
| `reproduccion/ranking.go` | `Ranking` → `totales` | map, luego slice | El map suma votos del mismo contenido entre usuarios; el slice permite ordenar el resultado. |

### 3. Receptor de valor o de puntero

- **Getters** (`Titulo()`, `Nombre()`, `Tema()`…) usan **receptor de valor**:
  solo leen.
- **Setters y métodos que modifican** (`SetNombre`, `SetTema`, `Agregar`,
  `Calificar`…) usan **receptor puntero**: con receptor de valor Go trabajaría
  sobre una copia y el cambio se perdería.
- Los **constructores devuelven punteros** y los maps guardan punteros, para que
  un cambio se vea en todas partes donde se usa ese objeto.

### 4. Encapsulación

- Todos los campos están en minúscula (**no exportados**). Desde otro paquete
  solo se accede por métodos: `Titulo()` / `SetTitulo()`.
- Los setters **validan** antes de asignar. Si el dato es inválido devuelven un
  error y el campo conserva su valor anterior (lo comprueban las pruebas
  `TestSetterConservaValor` y `TestSetNombreConservaValor`).
- Los constructores `NuevoX` son la única forma de crear objetos válidos.
- `Usuario` no tiene `SetCorreo`: el correo es la clave del map del `Registro`.
- `Historial()`, `Favoritos()` y `Calificaciones()` devuelven **copias**.
- **Persistencia sin romper la encapsulación:** `encoding/json` solo puede leer
  campos públicos. En lugar de hacer públicos los campos de `Pelicula` o
  `Usuario`, se usan structs **DTO** separados (`ContenidoDTO`, `UsuarioDTO`…) que
  solo sirven para el archivo. Al cargar, los objetos se reconstruyen con los
  constructores, así que un archivo editado a mano con un año imposible se rechaza
  igual que si se escribiera en el menú.

### 5. Interfaces

| Interfaz | Métodos | La cumplen | Dónde se aprovecha |
|---|---|---|---|
| `catalogo.Describible` | `Titulo`, `Genero`, `Anio`, `Tipo`, `Ficha` | los tres contenidos | `catalogo.Listar` solo pide esta |
| `catalogo.Reproducible` | `Reproducir` | los tres contenidos | — |
| `catalogo.Contenido` | `Describible` + `Reproducible` | `Pelicula`, `Serie`, `Documental` | `Catalogo`, `Reproductor`, `Ranking` |
| `persistencia.Almacen` | `Guardar`, `Cargar` | `ArchivoJSON`, `Memoria` | `Plataforma` guarda sin saber dónde |
| `error` (Go) | `Error` | `*ErrorValidacion` | el menú lee el campo con `errors.As` |
| `io.Reader` (Go) | `Read` | `os.Stdin`, `strings.Reader` | las pruebas simulan el teclado |
| `fmt.Stringer` (Go) | `String` | `Usuario` | `fmt.Println(u)` |

Conceptos de interfaces que aparecen en el código:

- **Composición de interfaces:** `Contenido` se arma juntando `Describible` y
  `Reproducible`. Cada función pide solo lo que usa.
- **Implementación implícita:** en Go no se escribe "implements"; basta con tener
  los métodos. Para que el compilador lo verifique igual se usa
  `var _ Contenido = (*Pelicula)(nil)`: si falta un método, no compila.
- **Polimorfismo:** `Reproductor.Reproducir(c)` llama a `c.Reproducir()` y cada
  tipo responde con su mensaje, sin ningún `if` por tipo. `Documental` se agregó
  sin cambiar ni una línea de `Catalogo` ni de `Reproductor`.
- **Type switch:** `persistencia.contenidoADTO` sí pregunta el tipo concreto,
  porque para guardar necesita los campos propios de cada uno. Es el único lugar
  del sistema donde hace falta.
- **Aserción de tipo con `ok`:** `Plataforma.dondeSeGuarda` pregunta si el almacén
  tiene un método `Ruta()` (el `ArchivoJSON` sí, la `Memoria` no) sin arriesgar un
  *panic*.
- **Inyección de dependencias:** `NuevaPlataforma(entrada io.Reader, almacen
  persistencia.Almacen)` recibe interfaces. El programa real le pasa el teclado y
  un archivo; las pruebas, un texto y una memoria.
- **Trampa del nil:** un `*Pelicula` nil guardado en una variable `Contenido` no es
  igual a `nil`. `catalogo.ComoContenido` evita ese problema al convertir el
  resultado de los constructores.

### 6. Manejo de errores

| Técnica | Ejemplo en el código |
|---|---|
| Errores propios como variables | `ErrNoEncontrado`, `ErrNoVisto`, `ErrSinDatos`, `errEntradaTerminada`… |
| Tipo de error propio (struct que cumple `error`) | `catalogo.ErrorValidacion{Campo, Motivo}` con `Unwrap()` |
| Envolver con contexto | `fmt.Errorf("contenido %d del archivo (%q): %w", ...)` |
| Envolver dos errores | `fmt.Errorf("%w (%s): %w", ErrArchivoInvalido, archivo, errJSON)` |
| Reconocer el error | `errors.Is(err, catalogo.ErrNoEncontrado)` |
| Recuperar el struct del error | `errors.As(err, &ev)` → `ev.Campo` |
| Juntar errores | `errors.Join(errRenombrar, errBorrar)` |
| Distinguir situaciones | `Cargar`: archivo inexistente (normal) / dañado (avisar) / otro fallo |
| No perder datos ante un error | archivo dañado → no se sobrescribe; escritura en temporal + renombrar |
| Red de seguridad | `defer` + `recover` en `ejecutarOpcion` convierte un *panic* en error |

El menú (`menu.go`) sigue siendo el único lugar que muestra errores, con una pista
distinta según el tipo, y el programa nunca se cierra por un dato mal ingresado.

### 7. Pruebas automáticas

`go test ./...` ejecuta pruebas en todos los paquetes. Usan **tablas de casos**
(una lista de entradas con el resultado esperado) y comprueban sobre todo los
errores: que cada dato inválido se rechace con el error correcto, que un setter
fallido no cambie el valor, que el ranking ordene bien, que los datos sobrevivan a
guardar y cargar (con `ArchivoJSON` y con `Memoria`, usando la misma función
porque recibe la interfaz), que un archivo dañado se detecte y que el menú
sobreviva a una entrada cortada y a un *panic*.

### 8. Comentarios

Toda función, tipo y error exportado tiene un comentario de documentación que
empieza con su nombre (convención de Go, visible con `go doc`). En las partes
complejas el comentario explica **por qué** se hizo así.

## De funciones (Etapa 1) a structs (Etapa 2 y 3)

| Funcionalidad | Etapa 1: función suelta | Etapa 2 y 3: struct y método |
|---|---|---|
| Registrar usuario | `usuarios.RegistrarUsuario(map, ...)` | `Registro.Registrar(nombre, correo)` |
| Iniciar sesión | `usuarios.IniciarSesion(map, correo)` | `Registro.IniciarSesion(correo)` |
| Listar usuarios | `usuarios.ListarUsuarios(map)` | `Registro.Listar()` |
| Agregar contenido | `catalogo.AgregarContenido(slice, ...)` | `NuevaPelicula` / `NuevaSerie` / `NuevoDocumental` + `Catalogo.Agregar(c)` |
| Buscar contenido | `catalogo.BuscarContenido(slice, titulo)` | `Catalogo.Buscar(titulo)` |
| Filtrar por género | `catalogo.FiltrarPorGenero(slice, genero)` | `Catalogo.FiltrarPorGenero(genero)` |
| Listar catálogo | `catalogo.ListarCatalogo(slice)` | `Catalogo.Todos()` + `catalogo.Listar(...)` |
| Reproducir | `reproduccion.ReproducirContenido(slice, titulo)` | `Reproductor.Reproducir(c)` |
| Agregar a favoritos | `reproduccion.AgregarAFavoritos(slice, titulo)` | `Reproductor.AgregarAFavoritos(c)` |
| Ver historial | `reproduccion.VerHistorial(slice)` | `Reproductor.Historial()` |
| Ver favoritos *(Etapa 2)* | — | `Reproductor.Favoritos()` |
| Cambiar nombre *(Etapa 2)* | — | `Usuario.SetNombre(nombre)` |
| Calificar *(Etapa 3)* | — | `Reproductor.Calificar(c, estrellas)` |
| Mejor calificados *(Etapa 3)* | — | `reproduccion.Ranking(reproductores)` |
| Guardar y cargar *(Etapa 3)* | — | `Almacen.Guardar` / `Almacen.Cargar` + `Exportar` / `Importar` |
