package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/pinky96/sistema-streaming/catalogo"
	"github.com/pinky96/sistema-streaming/reproduccion"
	"github.com/pinky96/sistema-streaming/usuarios"
)

// errSinSesion se devuelve cuando una opción necesita que alguien haya
// iniciado sesión (reproducir, favoritos, historial, cambiar nombre).
var errSinSesion = errors.New("primero inicia sesión (opción 2)")

// errEntradaInvalida se devuelve cuando se escribe texto donde se
// esperaba un número.
var errEntradaInvalida = errors.New("se esperaba un número entero")

// Ejecutar muestra el menú en bucle hasta que se elija salir o se
// termine la entrada. Cada opción devuelve un error, y este es el único
// lugar donde los errores se muestran al usuario: así ninguna opción
// cierra el programa por un dato mal ingresado.
func (p *Plataforma) Ejecutar() {
	fmt.Println("=== Sistema de Gestión de Streaming ===")
	for {
		p.mostrarMenu()
		opcion, ok := p.leer("Elige una opción: ")
		if !ok || opcion == "0" {
			fmt.Println("¡Hasta pronto!")
			return
		}

		var err error
		switch opcion {
		case "1":
			err = p.registrarUsuario()
		case "2":
			err = p.iniciarSesion()
		case "3":
			p.listarUsuarios()
		case "4":
			fmt.Println(catalogo.Listar(p.catalogo.Todos()))
		case "5":
			err = p.buscarContenido()
		case "6":
			p.filtrarPorGenero()
		case "7":
			err = p.agregarPelicula()
		case "8":
			err = p.agregarSerie()
		case "9":
			err = p.reproducir()
		case "10":
			err = p.agregarAFavoritos()
		case "11":
			err = p.verHistorial()
		case "12":
			err = p.verFavoritos()
		case "13":
			err = p.cambiarNombre()
		default:
			err = fmt.Errorf("la opción %q no existe", opcion)
		}

		if err != nil {
			fmt.Println("✖ " + mensajeDeError(err))
		}
	}
}

// mensajeDeError traduce cada tipo de error a un mensaje con una pista
// de qué hacer. errors.Is revisa toda la cadena de errores envueltos
// con %w, así que reconoce el error aunque venga con contexto extra.
func mensajeDeError(err error) string {
	switch {
	case errors.Is(err, catalogo.ErrNoEncontrado):
		return err.Error() + " → revisa el título con la opción 4"
	case errors.Is(err, catalogo.ErrDuplicado), errors.Is(err, usuarios.ErrCorreoDuplicado):
		return err.Error() + " → usa otro título o correo"
	case errors.Is(err, usuarios.ErrUsuarioNoExiste):
		return err.Error() + " → regístrate con la opción 1"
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
              7. Agregar película   8. Agregar serie
 MI CUENTA    9. Reproducir   10. Agregar a favoritos
             11. Ver historial 12. Ver favoritos  13. Cambiar mi nombre
              0. Salir
`, estado)
}

// ---------- Lectura de datos ------------------------------------------

// leer muestra una pregunta y devuelve la línea escrita. ok es false si
// la entrada terminó (por ejemplo, Ctrl+D).
func (p *Plataforma) leer(pregunta string) (string, bool) {
	fmt.Print(pregunta)
	if !p.entrada.Scan() {
		fmt.Println()
		return "", false
	}
	return strings.TrimSpace(p.entrada.Text()), true
}

// leerEntero lee un número y devuelve errEntradaInvalida si no lo es.
func (p *Plataforma) leerEntero(pregunta string) (int, error) {
	texto, _ := p.leer(pregunta)
	n, err := strconv.Atoi(texto)
	if err != nil {
		return 0, fmt.Errorf("%w: %q", errEntradaInvalida, texto)
	}
	return n, nil
}

// ---------- Usuarios ---------------------------------------------------

func (p *Plataforma) registrarUsuario() error {
	nombre, _ := p.leer("Nombre: ")
	correo, _ := p.leer("Correo: ")
	u, err := p.registro.Registrar(nombre, correo)
	if err != nil {
		return err
	}
	fmt.Println("✔ Cuenta creada:", u)
	return nil
}

func (p *Plataforma) iniciarSesion() error {
	correo, _ := p.leer("Correo: ")
	u, err := p.registro.IniciarSesion(correo)
	if err != nil {
		return err
	}
	// Cada usuario conserva su propio reproductor (historial y favoritos)
	// aunque cierre sesión y vuelva a entrar.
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

func (p *Plataforma) listarUsuarios() {
	fmt.Printf("Usuarios registrados (%d):\n", p.registro.Cantidad())
	for _, u := range p.registro.Listar() {
		fmt.Println("  -", u)
	}
}

func (p *Plataforma) cambiarNombre() error {
	if p.sesion == nil {
		return errSinSesion
	}
	nuevo, _ := p.leer("Nuevo nombre: ")
	// SetNombre valida: si falla, el nombre anterior se mantiene.
	if err := p.sesion.Usuario().SetNombre(nuevo); err != nil {
		return err
	}
	fmt.Println("✔ Nombre actualizado:", p.sesion.Usuario())
	return nil
}

// ---------- Catálogo ---------------------------------------------------

func (p *Plataforma) buscarContenido() error {
	titulo, _ := p.leer("Título a buscar: ")
	c, err := p.catalogo.Buscar(titulo)
	if err != nil {
		return err
	}
	fmt.Println("✔ Encontrado:", c.Ficha())
	return nil
}

func (p *Plataforma) filtrarPorGenero() {
	genero, _ := p.leer("Género: ")
	fmt.Println(catalogo.Listar(p.catalogo.FiltrarPorGenero(genero)))
}

// leerDatosBase pide los datos comunes a películas y series.
func (p *Plataforma) leerDatosBase() (titulo, genero string, anio int, err error) {
	titulo, _ = p.leer("Título: ")
	genero, _ = p.leer("Género: ")
	anio, err = p.leerEntero("Año: ")
	return titulo, genero, anio, err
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
	peli, err := catalogo.NuevaPelicula(titulo, genero, anio, duracion)
	if err != nil {
		return err
	}
	if err := p.catalogo.Agregar(peli); err != nil {
		return err
	}
	fmt.Println("✔ Agregada:", peli.Ficha())
	return nil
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
	serie, err := catalogo.NuevaSerie(titulo, genero, anio, temporadas, episodios)
	if err != nil {
		return err
	}
	if err := p.catalogo.Agregar(serie); err != nil {
		return err
	}
	fmt.Println("✔ Agregada:", serie.Ficha())
	return nil
}

// ---------- Mi cuenta (requiere sesión) --------------------------------

// pedirContenido exige sesión, pide un título y lo busca en el catálogo.
// Lo comparten reproducir y agregarAFavoritos.
func (p *Plataforma) pedirContenido() (catalogo.Contenido, error) {
	if p.sesion == nil {
		return nil, errSinSesion
	}
	titulo, _ := p.leer("Título: ")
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
	return nil
}
