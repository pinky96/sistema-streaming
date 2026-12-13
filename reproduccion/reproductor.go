// Package reproduccion gestiona lo que hace cada persona usuaria con los
// contenidos: reproducirlos, guardar su historial y marcar favoritos.
//
// En la Etapa 1 el historial y los favoritos eran slices sueltos en main.
// En la Etapa 2 cada usuario pasó a tener su propio Reproductor, que los
// encapsula. En la Etapa 3 se agregan las calificaciones (1 a 5
// estrellas) y el ranking de mejor calificados (ranking.go).
package reproduccion

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/pinky96/sistema-streaming/catalogo"
	"github.com/pinky96/sistema-streaming/usuarios"
)

// Errores del paquete reproduccion, reconocibles con errors.Is.
var (
	// ErrSinUsuario indica que se intentó crear un reproductor sin usuario.
	ErrSinUsuario = errors.New("el reproductor necesita un usuario")
	// ErrSinContenido indica que se pasó un contenido nil.
	ErrSinContenido = errors.New("no se indicó qué contenido reproducir")
	// ErrYaEnFavoritos indica que el contenido ya estaba en favoritos.
	ErrYaEnFavoritos = errors.New("el contenido ya está en favoritos")
	// ErrCalificacionInvalida indica estrellas fuera del rango 1 a 5.
	ErrCalificacionInvalida = errors.New("la calificación debe ser de 1 a 5 estrellas")
	// ErrNoVisto indica que se quiso calificar algo que no se ha visto.
	ErrNoVisto = errors.New("solo puedes calificar lo que ya reprodujiste")
)

// Límites de una calificación.
const (
	MinEstrellas = 1
	MaxEstrellas = 5
)

// Calificacion es una "foto" de la calificación que un usuario le dio a
// un contenido. Sus campos son exportados porque es solo un valor de
// lectura: Calificaciones() entrega copias, así que modificarlas no
// altera los datos guardados en el Reproductor.
type Calificacion struct {
	Contenido catalogo.Contenido
	Estrellas int
}

// Reproductor guarda la actividad de un usuario.
//
// Decisiones de diseño:
//   - historial es un slice porque importa el orden (qué se vio primero
//     y qué al último) y se permiten repeticiones (ver algo dos veces).
//   - favoritos es un map con el título normalizado como clave porque un
//     favorito no puede repetirse, y el map lo comprueba al instante.
//   - calificaciones es un map porque cada contenido tiene UNA sola
//     calificación por usuario: si vuelve a calificar, se reemplaza.
//   - Todos guardan catalogo.Contenido (la interfaz), no un tipo
//     concreto: así sirven para películas, series, documentales y
//     cualquier tipo nuevo.
type Reproductor struct {
	usuario        *usuarios.Usuario
	historial      []catalogo.Contenido
	favoritos      map[string]catalogo.Contenido
	calificaciones map[string]Calificacion
}

// clave normaliza un título para usarlo en los maps del reproductor.
func clave(c catalogo.Contenido) string {
	return strings.ToLower(strings.TrimSpace(c.Titulo()))
}

// NuevoReproductor crea el reproductor de un usuario.
func NuevoReproductor(u *usuarios.Usuario) (*Reproductor, error) {
	if u == nil {
		return nil, ErrSinUsuario
	}
	return &Reproductor{
		usuario:        u,
		favoritos:      make(map[string]catalogo.Contenido),
		calificaciones: make(map[string]Calificacion),
	}, nil
}

// Usuario devuelve el dueño del reproductor.
func (r *Reproductor) Usuario() *usuarios.Usuario { return r.usuario }

// Reproducir reproduce un contenido y lo agrega al historial.
//
// Polimorfismo: recibe la interfaz catalogo.Contenido y llama a
// c.Reproducir(). Si c es una Pelicula se ejecuta Pelicula.Reproducir,
// si es una Serie se ejecuta Serie.Reproducir; este método no necesita
// saberlo ni usar un if por cada tipo.
func (r *Reproductor) Reproducir(c catalogo.Contenido) (string, error) {
	if err := r.AgregarAlHistorial(c); err != nil {
		return "", err
	}
	return c.Reproducir(), nil
}

// AgregarAlHistorial registra un contenido como visto sin mostrar el
// mensaje de reproducción. Lo usa Reproducir y también la persistencia,
// que reconstruye el historial al cargar los datos guardados.
func (r *Reproductor) AgregarAlHistorial(c catalogo.Contenido) error {
	if c == nil {
		return ErrSinContenido
	}
	r.historial = append(r.historial, c)
	return nil
}

// AgregarAFavoritos marca un contenido como favorito. Devuelve
// ErrYaEnFavoritos si ya estaba marcado.
func (r *Reproductor) AgregarAFavoritos(c catalogo.Contenido) error {
	if c == nil {
		return ErrSinContenido
	}
	k := clave(c)
	if _, existe := r.favoritos[k]; existe {
		return fmt.Errorf("%w: %q", ErrYaEnFavoritos, c.Titulo())
	}
	r.favoritos[k] = c
	return nil
}

// Historial devuelve una copia del historial, del más antiguo al más
// reciente. Se devuelve una copia para que nadie pueda borrar o alterar
// el historial real desde fuera del paquete (encapsulación).
func (r *Reproductor) Historial() []catalogo.Contenido {
	copia := make([]catalogo.Contenido, len(r.historial))
	copy(copia, r.historial)
	return copia
}

// Favoritos devuelve los favoritos ordenados por título. Se ordenan
// porque un map no conserva ningún orden.
func (r *Reproductor) Favoritos() []catalogo.Contenido {
	lista := make([]catalogo.Contenido, 0, len(r.favoritos))
	for _, c := range r.favoritos {
		lista = append(lista, c)
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].Titulo() < lista[j].Titulo() })
	return lista
}

// Calificar guarda de 1 a 5 estrellas para un contenido. Reglas:
//   - las estrellas deben estar entre MinEstrellas y MaxEstrellas;
//   - solo se califica lo que ya está en el historial (lo que se vio);
//   - si ya estaba calificado, la calificación nueva reemplaza a la vieja.
//
// Las validaciones van antes de modificar el map: si algo falla, no se
// guarda nada.
func (r *Reproductor) Calificar(c catalogo.Contenido, estrellas int) error {
	if c == nil {
		return ErrSinContenido
	}
	if estrellas < MinEstrellas || estrellas > MaxEstrellas {
		return fmt.Errorf("%w (se recibió %d)", ErrCalificacionInvalida, estrellas)
	}
	if !r.YaVio(c) {
		return fmt.Errorf("%w: %q", ErrNoVisto, c.Titulo())
	}
	r.calificaciones[clave(c)] = Calificacion{Contenido: c, Estrellas: estrellas}
	return nil
}

// YaVio indica si el contenido está en el historial. Recorre el slice
// porque el historial está ordenado por fecha, no indexado por título.
// El menú lo usa para avisar antes de pedir las estrellas.
func (r *Reproductor) YaVio(c catalogo.Contenido) bool {
	k := clave(c)
	for _, visto := range r.historial {
		if clave(visto) == k {
			return true
		}
	}
	return false
}

// Calificaciones devuelve las calificaciones del usuario ordenadas por
// título. Son copias (Calificacion es un struct, se copia por valor).
func (r *Reproductor) Calificaciones() []Calificacion {
	lista := make([]Calificacion, 0, len(r.calificaciones))
	for _, cal := range r.calificaciones {
		lista = append(lista, cal)
	}
	sort.Slice(lista, func(i, j int) bool {
		return lista[i].Contenido.Titulo() < lista[j].Contenido.Titulo()
	})
	return lista
}
