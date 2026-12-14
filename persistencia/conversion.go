package persistencia

import (
	"fmt"
	"sort"

	"github.com/pinky96/sistema-streaming/catalogo"
	"github.com/pinky96/sistema-streaming/reproduccion"
	"github.com/pinky96/sistema-streaming/usuarios"
)

// Estado agrupa los objetos vivos de la plataforma: lo que se guarda y
// lo que se reconstruye al cargar.
type Estado struct {
	Registro      *usuarios.Registro
	Catalogo      *catalogo.Catalogo
	Reproductores map[string]*reproduccion.Reproductor // clave: correo
}

// ---------- Objetos → archivo ------------------------------------------

// Exportar convierte el estado en una Instantanea lista para guardar.
func Exportar(e Estado) (Instantanea, error) {
	inst := Instantanea{Version: VersionFormato}

	for _, u := range e.Registro.Listar() {
		inst.Usuarios = append(inst.Usuarios, UsuarioDTO{Nombre: u.Nombre(), Correo: u.Correo()})
	}

	for _, c := range e.Catalogo.Todos() {
		dto, err := ContenidoADTO(c)
		if err != nil {
			return Instantanea{}, err
		}
		inst.Contenidos = append(inst.Contenidos, dto)
	}

	// Se recorren los correos en orden alfabético para que el archivo
	// salga siempre igual (un map se recorre en orden aleatorio).
	correos := make([]string, 0, len(e.Reproductores))
	for correo := range e.Reproductores {
		correos = append(correos, correo)
	}
	sort.Strings(correos)

	for _, correo := range correos {
		r := e.Reproductores[correo]
		act := ActividadDTO{Correo: correo}
		for _, c := range r.Historial() {
			act.Historial = append(act.Historial, c.Titulo())
		}
		for _, c := range r.Favoritos() {
			act.Favoritos = append(act.Favoritos, c.Titulo())
		}
		for _, cal := range r.Calificaciones() {
			act.Calificaciones = append(act.Calificaciones,
				CalificacionDTO{Titulo: cal.Contenido.Titulo(), Estrellas: cal.Estrellas})
		}
		inst.Actividad = append(inst.Actividad, act)
	}
	return inst, nil
}

// ContenidoADTO convierte un Contenido en su DTO. Es exportada porque
// también la usan los servicios web (paquete api) para responder en JSON.
//
// Aquí sí se pregunta por el tipo concreto, con un "type switch", porque
// es el único punto del sistema donde hace falta: para guardar hay que
// saber qué campos propios tiene cada tipo (duración, temporadas, tema).
// En el resto del programa se trabaja solo con la interfaz.
func ContenidoADTO(c catalogo.Contenido) (ContenidoDTO, error) {
	dto := ContenidoDTO{Titulo: c.Titulo(), Genero: c.Genero(), Anio: c.Anio()}
	switch v := c.(type) {
	case *catalogo.Pelicula:
		dto.Tipo = TipoPelicula
		dto.DuracionMin = v.Duracion()
	case *catalogo.Serie:
		dto.Tipo = TipoSerie
		dto.Temporadas = v.Temporadas()
		dto.Episodios = v.Episodios()
	case *catalogo.Documental:
		dto.Tipo = TipoDocumental
		dto.DuracionMin = v.Duracion()
		dto.Tema = v.Tema()
	default:
		// Si se agrega un tipo nuevo y se olvida este switch, se avisa
		// con un error en lugar de guardar datos incompletos.
		return ContenidoDTO{}, fmt.Errorf("no se sabe guardar el tipo %T (%q)", c, c.Titulo())
	}
	return dto, nil
}

// ---------- Archivo → objetos ------------------------------------------

// Importar reconstruye el estado a partir de una Instantanea.
//
// Usa los mismos constructores y métodos que el menú (Registrar,
// NuevaPelicula, Agregar, Calificar...), así que se aplican las mismas
// validaciones. Si algo falla, devuelve un error que dice qué elemento
// del archivo es el problema, y no devuelve un estado a medias.
func Importar(inst Instantanea) (Estado, error) {
	e := Estado{
		Registro:      usuarios.NuevoRegistro(),
		Catalogo:      catalogo.NuevoCatalogo(),
		Reproductores: make(map[string]*reproduccion.Reproductor),
	}

	for i, dto := range inst.Usuarios {
		if _, err := e.Registro.Registrar(dto.Nombre, dto.Correo); err != nil {
			return Estado{}, fmt.Errorf("usuario %d del archivo: %w", i+1, err)
		}
	}

	for i, dto := range inst.Contenidos {
		c, err := DTOAContenido(dto)
		if err != nil {
			return Estado{}, fmt.Errorf("contenido %d del archivo (%q): %w", i+1, dto.Titulo, err)
		}
		if err := e.Catalogo.Agregar(c); err != nil {
			return Estado{}, fmt.Errorf("contenido %d del archivo: %w", i+1, err)
		}
	}

	for _, act := range inst.Actividad {
		r, err := reconstruirActividad(e, act)
		if err != nil {
			return Estado{}, fmt.Errorf("actividad de %s: %w", act.Correo, err)
		}
		e.Reproductores[act.Correo] = r
	}
	return e, nil
}

// DTOAContenido llama al constructor que corresponde según el Tipo. La
// usan la carga del archivo y el servicio web que agrega contenidos.
func DTOAContenido(dto ContenidoDTO) (catalogo.Contenido, error) {
	switch dto.Tipo {
	case TipoPelicula:
		return catalogo.ComoContenido(catalogo.NuevaPelicula(dto.Titulo, dto.Genero, dto.Anio, dto.DuracionMin))
	case TipoSerie:
		return catalogo.ComoContenido(catalogo.NuevaSerie(dto.Titulo, dto.Genero, dto.Anio, dto.Temporadas, dto.Episodios))
	case TipoDocumental:
		return catalogo.ComoContenido(catalogo.NuevoDocumental(dto.Titulo, dto.Genero, dto.Anio, dto.DuracionMin, dto.Tema))
	default:
		return nil, fmt.Errorf("%w: tipo de contenido desconocido %q", ErrDatosInconsistentes, dto.Tipo)
	}
}

// reconstruirActividad crea el reproductor de un usuario y le devuelve
// su historial, favoritos y calificaciones. El historial va primero
// porque Calificar exige que el contenido ya se haya visto.
func reconstruirActividad(e Estado, act ActividadDTO) (*reproduccion.Reproductor, error) {
	u, err := e.Registro.IniciarSesion(act.Correo)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrDatosInconsistentes, err)
	}
	r, err := reproduccion.NuevoReproductor(u)
	if err != nil {
		return nil, err
	}

	// buscar traduce un título guardado al contenido del catálogo.
	buscar := func(titulo string) (catalogo.Contenido, error) {
		c, err := e.Catalogo.Buscar(titulo)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrDatosInconsistentes, err)
		}
		return c, nil
	}

	for _, titulo := range act.Historial {
		c, err := buscar(titulo)
		if err != nil {
			return nil, err
		}
		if err := r.AgregarAlHistorial(c); err != nil {
			return nil, err
		}
	}
	for _, titulo := range act.Favoritos {
		c, err := buscar(titulo)
		if err != nil {
			return nil, err
		}
		if err := r.AgregarAFavoritos(c); err != nil {
			return nil, err
		}
	}
	for _, cal := range act.Calificaciones {
		c, err := buscar(cal.Titulo)
		if err != nil {
			return nil, err
		}
		if err := r.Calificar(c, cal.Estrellas); err != nil {
			return nil, err
		}
	}
	return r, nil
}
