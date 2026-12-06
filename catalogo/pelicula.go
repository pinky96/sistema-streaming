package catalogo

import "fmt"

// Pelicula es un contenido de una sola pieza con una duración en minutos.
// Embebe datosBase, así que obtiene Titulo, Genero, Anio y sus setters.
type Pelicula struct {
	datosBase
	duracionMin int
}

// NuevaPelicula crea una película validando todos sus datos.
// Devuelve un puntero para que los setters modifiquen siempre la misma
// película guardada en el catálogo, y un error si algún dato es inválido.
func NuevaPelicula(titulo, genero string, anio, duracionMin int) (*Pelicula, error) {
	base, err := nuevosDatosBase(titulo, genero, anio)
	if err != nil {
		return nil, err
	}
	p := &Pelicula{datosBase: base}
	if err := p.SetDuracion(duracionMin); err != nil {
		return nil, err
	}
	return p, nil
}

// Duracion devuelve la duración en minutos.
func (p Pelicula) Duracion() int { return p.duracionMin }

// SetDuracion cambia la duración. Debe ser mayor que cero.
func (p *Pelicula) SetDuracion(minutos int) error {
	if minutos <= 0 {
		return fmt.Errorf("%w: la duración debe ser mayor a 0 minutos", ErrDatoInvalido)
	}
	p.duracionMin = minutos
	return nil
}

// Tipo identifica la película dentro de los listados.
func (p Pelicula) Tipo() string { return "Película" }

// Ficha resume la película en una línea.
func (p Pelicula) Ficha() string {
	return fmt.Sprintf("[%s] %s (%s, %d) · %d min", p.Tipo(), p.titulo, p.genero, p.anio, p.duracionMin)
}

// Reproducir devuelve el mensaje de reproducción de una película: se
// reproduce completa, así que muestra la duración total.
func (p Pelicula) Reproducir() string {
	return fmt.Sprintf("▶ Reproduciendo la película %q (%d min)", p.titulo, p.duracionMin)
}
