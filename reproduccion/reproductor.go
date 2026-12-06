// Package reproduccion gestiona lo que hace cada persona usuaria con los
// contenidos: reproducirlos, guardar su historial y marcar favoritos.
//
// En la Etapa 1 el historial y los favoritos eran slices sueltos en main.
// Ahora cada usuario tiene su propio Reproductor, que los encapsula.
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
)

// Reproductor guarda la actividad de un usuario.
//
// Decisiones de diseño:
//   - historial es un slice porque importa el orden (qué se vio primero
//     y qué al último) y se permiten repeticiones (ver algo dos veces).
//   - favoritos es un map con el título normalizado como clave porque un
//     favorito no puede repetirse, y el map lo comprueba al instante.
//   - Ambos guardan catalogo.Contenido (la interfaz), no un tipo
//     concreto: así sirven para películas, series y cualquier tipo nuevo.
type Reproductor struct {
	usuario   *usuarios.Usuario
	historial []catalogo.Contenido
	favoritos map[string]catalogo.Contenido
}

// NuevoReproductor crea el reproductor de un usuario.
func NuevoReproductor(u *usuarios.Usuario) (*Reproductor, error) {
	if u == nil {
		return nil, ErrSinUsuario
	}
	return &Reproductor{
		usuario:   u,
		favoritos: make(map[string]catalogo.Contenido),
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
	if c == nil {
		return "", ErrSinContenido
	}
	r.historial = append(r.historial, c)
	return c.Reproducir(), nil
}

// AgregarAFavoritos marca un contenido como favorito. Devuelve
// ErrYaEnFavoritos si ya estaba marcado.
func (r *Reproductor) AgregarAFavoritos(c catalogo.Contenido) error {
	if c == nil {
		return ErrSinContenido
	}
	k := strings.ToLower(c.Titulo())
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
