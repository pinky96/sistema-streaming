package main

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/pinky96/sistema-streaming/catalogo"
	"github.com/pinky96/sistema-streaming/reproduccion"
	"github.com/pinky96/sistema-streaming/usuarios"
)

// Errores propios del menú.
var (
	// errSinSesion: la opción necesita que alguien haya iniciado sesión.
	errSinSesion = errors.New("primero inicia sesión (opción 2)")

	// errEntradaInvalida: se escribió texto donde se esperaba un número.
	errEntradaInvalida = errors.New("se esperaba un número entero")

	// errEntradaTerminada: ya no hay más entrada que leer (Ctrl+D en
	// Linux/macOS, Ctrl+Z en Windows, o fin del archivo en las pruebas).
	//
	// Corrección de la Etapa 2: antes leer devolvía (texto, ok) y en casi
	// todas las opciones el ok se descartaba con "_". Si la entrada se
	// terminaba a mitad de una opción, el programa seguía con datos
	// vacíos. Ahora leer devuelve este error, cada opción lo revisa y lo
	// devuelve, y Ejecutar cierra el programa ordenadamente (guardando).
	errEntradaTerminada = errors.New("se terminó la entrada")

	// errInterno: ocurrió un panic inesperado dentro de una opción.
	errInterno = errors.New("error interno inesperado")
)

// Ejecutar muestra el menú en bucle hasta que se elija salir o se
// termine la entrada. Cada opción devuelve un error, y este es el único
// lugar donde los errores se muestran al usuario: así ninguna opción
// cierra el programa por un dato mal ingresado.
func (p *Plataforma) Ejecutar() {
	fmt.Println("=== Sistema de Gestión de Streaming ===")
	for {
		p.mostrarMenu()
		opcion, err := p.leer("Elige una opción: ")
		if err == nil && opcion == "0" {
			break
		}
		if err == nil {
			err = p.ejecutarOpcion(opcion)
		}

		// La entrada terminada no es un error del usuario: se sale del
		// bucle sin mostrar "✖", igual que con la opción 0.
		if errors.Is(err, errEntradaTerminada) {
			fmt.Println("(fin de la entrada)")
			break
		}
		if err != nil {
			fmt.Println("✖ " + mensajeDeError(err))
		}
	}
	p.salir()
}

// salir guarda los datos antes de terminar. Si no se puede guardar, lo
// dice; nunca termina en silencio como si todo hubiera salido bien.
func (p *Plataforma) salir() {
	if p.puedeGuardar {
		if err := p.guardar(); err != nil {
			fmt.Println("✖ No se pudieron guardar los datos:", err)
		} else {
			fmt.Println("✔ Datos guardados en", p.dondeSeGuarda())
		}
	}
	fmt.Println("¡Hasta pronto!")
}

// ejecutarOpcion llama a la opción elegida y devuelve su error.
//
// defer + recover: es una red de seguridad. Si por un error de
// programación alguna opción produjera un panic (por ejemplo, acceder a
// un puntero nil), recover lo atrapa y lo convierte en un error normal;
// el usuario ve un mensaje y el menú sigue funcionando en lugar de
// cerrarse. El valor de retorno tiene nombre (err) para que la función
// diferida pueda cambiarlo. No reemplaza al manejo normal de errores:
// todos los errores esperados se devuelven con return.
func (p *Plataforma) ejecutarOpcion(opcion string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%w: %v", errInterno, r)
		}
	}()

	switch opcion {
	case "1":
		return p.registrarUsuario()
	case "2":
		return p.iniciarSesion()
	case "3":
		return p.listarUsuarios()
	case "4":
		fmt.Println(catalogo.Listar(p.catalogo.Todos()))
		return nil
	case "5":
		return p.buscarContenido()
	case "6":
		return p.filtrarPorGenero()
	case "7":
		return p.agregarPelicula()
	case "8":
		return p.agregarSerie()
	case "9":
		return p.agregarDocumental()
	case "10":
		return p.reproducir()
	case "11":
		return p.agregarAFavoritos()
	case "12":
		return p.verHistorial()
	case "13":
		return p.verFavoritos()
	case "14":
		return p.calificar()
	case "15":
		return p.cambiarNombre()
	case "16":
		return p.verRanking()
	case "17":
		return p.guardarAhora()
	default:
		return fmt.Errorf("la opción %q no existe", opcion)
	}
}

// mensajeDeError traduce cada tipo de error a un mensaje con una pista
// de qué hacer.
//   - errors.Is revisa toda la cadena de errores envueltos con %w, así
//     que reconoce el error aunque venga con contexto extra.
//   - errors.As busca en la cadena un error de un TIPO concreto
//     (*catalogo.ErrorValidacion) y, si lo encuentra, lo guarda en la
//     variable para poder leer sus campos.
func mensajeDeError(err error) string {
	var ev *catalogo.ErrorValidacion
	switch {
	case errors.As(err, &ev):
		return fmt.Sprintf("%s → revisa el campo «%s» y vuelve a intentarlo", err, ev.Campo)
	case errors.Is(err, catalogo.ErrNoEncontrado):
		return err.Error() + " → revisa el título con la opción 4"
	case errors.Is(err, catalogo.ErrDuplicado), errors.Is(err, usuarios.ErrCorreoDuplicado):
		return err.Error() + " → usa otro título o correo"
	case errors.Is(err, usuarios.ErrUsuarioNoExiste):
		return err.Error() + " → regístrate con la opción 1"
	case errors.Is(err, reproduccion.ErrNoVisto):
		return err.Error() + " → reprodúcelo primero con la opción 10"
	case errors.Is(err, errInterno):
		return err.Error() + " → la operación se canceló, pero el sistema sigue funcionando"
	default:
		return err.Error()
	}
}

func (p *Plataforma) mostrarMenu() {
	estado := "sin sesión"
	if p.sesion != nil {
		estado = "sesión: " + p.sesion.Usuario().Nombre()
	}
	fmt.Printf(`
---------------- MENÚ (%s) ----------------
 USUARIOS     1. Registrarse   2. Iniciar sesión   3. Listar usuarios
 CATÁLOGO     4. Ver catálogo  5. Buscar  6. Filtrar por género
              7. Agregar película  8. Agregar serie  9. Agregar documental
 MI CUENTA   10. Reproducir   11. Agregar a favoritos  12. Ver historial
             13. Ver favoritos 14. Calificar  15. Cambiar mi nombre
 PLATAFORMA  16. Mejor calificados  17. Guardar ahora
              0. Salir (guarda automáticamente)
`, estado)
}

// ---------- Lectura de datos ------------------------------------------

// leer muestra una pregunta y devuelve la línea escrita, sin espacios a
// los lados. Si ya no hay entrada devuelve errEntradaTerminada; si hubo
// un error de lectura, lo envuelve junto con errEntradaTerminada, porque
// después de un error el lector ya no puede seguir leyendo.
func (p *Plataforma) leer(pregunta string) (string, error) {
	fmt.Print(pregunta)
	if !p.entrada.Scan() {
		fmt.Println()
		if err := p.entrada.Err(); err != nil {
			return "", fmt.Errorf("%w: %w", errEntradaTerminada, err)
		}
		return "", errEntradaTerminada
	}
	return strings.TrimSpace(p.entrada.Text()), nil
}

// leerEntero lee un número. Devuelve el error de lectura si la entrada
// terminó, o errEntradaInvalida si lo escrito no es un número.
func (p *Plataforma) leerEntero(pregunta string) (int, error) {
	texto, err := p.leer(pregunta)
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(texto)
	if err != nil {
		return 0, fmt.Errorf("%w: %q", errEntradaInvalida, texto)
	}
	return n, nil
}

// ---------- Usuarios ---------------------------------------------------

func (p *Plataforma) registrarUsuario() error {
	nombre, err := p.leer("Nombre: ")
	if err != nil {
		return err
	}
	correo, err := p.leer("Correo: ")
	if err != nil {
		return err
	}
	u, err := p.registro.Registrar(nombre, correo)
	if err != nil {
		return err
	}
	fmt.Println("✔ Cuenta creada:", u)
	return nil
}

func (p *Plataforma) iniciarSesion() error {
	correo, err := p.leer("Correo: ")
	if err != nil {
		return err
	}
	u, err := p.registro.IniciarSesion(correo)
	if err != nil {
		return err
	}
	// Cada usuario conserva su propio reproductor (historial, favoritos y
	// calificaciones) aunque cierre sesión y vuelva a entrar.
	rep, existe := p.reproductores[u.Correo()]
	if !existe {
		rep, err = reproduccion.NuevoReproductor(u)
		if err != nil {
			return err
		}
		p.reproductores[u.Correo()] = rep
	}
	p.sesion = rep
	fmt.Printf("✔ Bienvenida/o, %s\n", u.Nombre())
	return nil
}

func (p *Plataforma) listarUsuarios() error {
	fmt.Printf("Usuarios registrados (%d):\n", p.registro.Cantidad())
	for _, u := range p.registro.Listar() {
		fmt.Println("  -", u) // usa Usuario.String() (interfaz fmt.Stringer)
	}
	return nil
}

func (p *Plataforma) cambiarNombre() error {
	if p.sesion == nil {
		return errSinSesion
	}
	nuevo, err := p.leer("Nuevo nombre: ")
	if err != nil {
		return err
	}
	// SetNombre valida: si falla, el nombre anterior se mantiene.
	if err := p.sesion.Usuario().SetNombre(nuevo); err != nil {
		return err
	}
	fmt.Println("✔ Nombre actualizado:", p.sesion.Usuario())
	return nil
}

// ---------- Catálogo ---------------------------------------------------

func (p *Plataforma) buscarContenido() error {
	titulo, err := p.leer("Título a buscar: ")
	if err != nil {
		return err
	}
	c, err := p.catalogo.Buscar(titulo)
	if err != nil {
		return err
	}
	fmt.Println("✔ Encontrado:", c.Ficha())
	return nil
}

func (p *Plataforma) filtrarPorGenero() error {
	genero, err := p.leer("Género: ")
	if err != nil {
		return err
	}
	fmt.Println(catalogo.Listar(p.catalogo.FiltrarPorGenero(genero)))
	return nil
}

// leerDatosBase pide los datos comunes a todos los tipos de contenido.
// Se detiene en el primer error para no seguir preguntando de más.
func (p *Plataforma) leerDatosBase() (titulo, genero string, anio int, err error) {
	if titulo, err = p.leer("Título: "); err != nil {
		return "", "", 0, err
	}
	if genero, err = p.leer("Género: "); err != nil {
		return "", "", 0, err
	}
	if anio, err = p.leerEntero("Año: "); err != nil {
		return "", "", 0, err
	}
	return titulo, genero, anio, nil
}

// agregarAlCatalogo agrega un contenido ya construido y muestra su ficha.
// Lo comparten las tres opciones de agregar: recibe la interfaz, así que
// no le importa si es película, serie o documental.
func (p *Plataforma) agregarAlCatalogo(c catalogo.Contenido, err error) error {
	if err != nil {
		return err
	}
	if err := p.catalogo.Agregar(c); err != nil {
		return err
	}
	fmt.Println("✔ Agregado:", c.Ficha())
	return nil
}

func (p *Plataforma) agregarPelicula() error {
	titulo, genero, anio, err := p.leerDatosBase()
	if err != nil {
		return err
	}
	duracion, err := p.leerEntero("Duración (min): ")
	if err != nil {
		return err
	}
	return p.agregarAlCatalogo(catalogo.ComoContenido(
		catalogo.NuevaPelicula(titulo, genero, anio, duracion)))
}

func (p *Plataforma) agregarSerie() error {
	titulo, genero, anio, err := p.leerDatosBase()
	if err != nil {
		return err
	}
	temporadas, err := p.leerEntero("Temporadas: ")
	if err != nil {
		return err
	}
	episodios, err := p.leerEntero("Total de episodios: ")
	if err != nil {
		return err
	}
	return p.agregarAlCatalogo(catalogo.ComoContenido(
		catalogo.NuevaSerie(titulo, genero, anio, temporadas, episodios)))
}

func (p *Plataforma) agregarDocumental() error {
	titulo, genero, anio, err := p.leerDatosBase()
	if err != nil {
		return err
	}
	duracion, err := p.leerEntero("Duración (min): ")
	if err != nil {
		return err
	}
	tema, err := p.leer("Tema: ")
	if err != nil {
		return err
	}
	return p.agregarAlCatalogo(catalogo.ComoContenido(
		catalogo.NuevoDocumental(titulo, genero, anio, duracion, tema)))
}

// ---------- Mi cuenta (requiere sesión) --------------------------------

// pedirContenido exige sesión, pide un título y lo busca en el catálogo.
// Lo comparten reproducir, agregarAFavoritos y calificar.
func (p *Plataforma) pedirContenido() (catalogo.Contenido, error) {
	if p.sesion == nil {
		return nil, errSinSesion
	}
	titulo, err := p.leer("Título: ")
	if err != nil {
		return nil, err
	}
	return p.catalogo.Buscar(titulo)
}

func (p *Plataforma) reproducir() error {
	c, err := p.pedirContenido()
	if err != nil {
		return err
	}
	mensaje, err := p.sesion.Reproducir(c)
	if err != nil {
		return err
	}
	fmt.Println(mensaje)
	return nil
}

func (p *Plataforma) agregarAFavoritos() error {
	c, err := p.pedirContenido()
	if err != nil {
		return err
	}
	if err := p.sesion.AgregarAFavoritos(c); err != nil {
		return err
	}
	fmt.Printf("✔ %q agregado a favoritos\n", c.Titulo())
	return nil
}

func (p *Plataforma) calificar() error {
	c, err := p.pedirContenido()
	if err != nil {
		return err
	}
	// Se revisa antes de pedir las estrellas para no hacer escribir un
	// dato que se va a rechazar. Calificar lo vuelve a revisar por su
	// cuenta, así el Reproductor nunca depende de que el menú lo haga.
	if !p.sesion.YaVio(c) {
		return fmt.Errorf("%w: %q", reproduccion.ErrNoVisto, c.Titulo())
	}
	estrellas, err := p.leerEntero(fmt.Sprintf("Estrellas (%d a %d): ",
		reproduccion.MinEstrellas, reproduccion.MaxEstrellas))
	if err != nil {
		return err
	}
	if err := p.sesion.Calificar(c, estrellas); err != nil {
		return err
	}
	fmt.Printf("✔ %q calificado con %s\n", c.Titulo(), dibujarEstrellas(float64(estrellas)))
	return nil
}

func (p *Plataforma) verHistorial() error {
	if p.sesion == nil {
		return errSinSesion
	}
	fmt.Println("Historial (del más antiguo al más reciente):")
	fmt.Println(catalogo.Listar(p.sesion.Historial()))
	return nil
}

func (p *Plataforma) verFavoritos() error {
	if p.sesion == nil {
		return errSinSesion
	}
	fmt.Println("Favoritos:")
	fmt.Println(catalogo.Listar(p.sesion.Favoritos()))
	if cals := p.sesion.Calificaciones(); len(cals) > 0 {
		fmt.Println("Mis calificaciones:")
		for _, cal := range cals {
			fmt.Printf("  %s  %s\n", dibujarEstrellas(float64(cal.Estrellas)), cal.Contenido.Titulo())
		}
	}
	return nil
}

// ---------- Plataforma -------------------------------------------------

// verRanking muestra los contenidos mejor calificados por todos los
// usuarios. No requiere sesión: es información pública de la plataforma.
func (p *Plataforma) verRanking() error {
	reps := make([]*reproduccion.Reproductor, 0, len(p.reproductores))
	for _, r := range p.reproductores {
		reps = append(reps, r)
	}
	ranking := reproduccion.Ranking(reps)
	if len(ranking) == 0 {
		fmt.Println("  (todavía nadie ha calificado contenidos; usa la opción 14)")
		return nil
	}
	fmt.Println("Mejor calificados:")
	for i, pt := range ranking {
		fmt.Printf("  %d. %s %.1f (%d voto(s)) · %s [%s]\n",
			i+1, dibujarEstrellas(pt.Promedio), pt.Promedio, pt.Votos,
			pt.Contenido.Titulo(), pt.Contenido.Tipo())
	}
	return nil
}

func (p *Plataforma) guardarAhora() error {
	if err := p.guardar(); err != nil {
		return err
	}
	fmt.Println("✔ Datos guardados en", p.dondeSeGuarda())
	return nil
}

// dibujarEstrellas convierte un puntaje en estrellas llenas y vacías,
// redondeando al entero más cercano: 4.5 → ★★★★★, 3.2 → ★★★☆☆.
func dibujarEstrellas(puntaje float64) string {
	llenas := int(math.Round(puntaje))
	if llenas < 0 {
		llenas = 0
	}
	if llenas > reproduccion.MaxEstrellas {
		llenas = reproduccion.MaxEstrellas
	}
	return strings.Repeat("★", llenas) + strings.Repeat("☆", reproduccion.MaxEstrellas-llenas)
}
