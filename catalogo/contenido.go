// Package catalogo modela los contenidos de la plataforma (películas y
// series) y el catálogo que los agrupa.
//
// En la Etapa 1 cada contenido era un map[string]string. Ahora cada tipo
// de contenido es un struct con campos no exportados, y todos cumplen la
// interfaz Contenido, lo que permite tratarlos de forma polimórfica.
package catalogo

import (
	"fmt"
	"strings"
	"time"
)

// Contenido es la interfaz que cumple todo lo que puede estar en el
// catálogo y reproducirse.
//
// Por qué una interfaz: el catálogo, la búsqueda y el reproductor no
// necesitan saber si trabajan con una película o con una serie; solo
// necesitan estos métodos. Si mañana se agrega un Documental, basta con
// implementar la interfaz y nada más del sistema cambia.
type Contenido interface {
	Titulo() string
	Genero() string
	Anio() int
	Tipo() string       // "Película", "Serie", ...
	Ficha() string      // descripción de una línea para listados
	Reproducir() string // mensaje de reproducción propio de cada tipo
}

// datosBase agrupa los campos que comparten todos los contenidos.
// No se exporta: fuera del paquete solo se accede a través de los
// métodos de Pelicula y Serie, que lo embeben (composición en lugar de
// herencia, que Go no tiene).
type datosBase struct {
	titulo string
	genero string
	anio   int
}

// anioMinimo es el año de la primera película de la historia (1888).
// Se usa para rechazar años imposibles.
const anioMinimo = 1888

// nuevosDatosBase valida y construye los datos comunes. Lo usan los
// constructores NuevaPelicula y NuevaSerie para no repetir validaciones.
func nuevosDatosBase(titulo, genero string, anio int) (datosBase, error) {
	var d datosBase
	if err := d.SetTitulo(titulo); err != nil {
		return datosBase{}, err
	}
	if err := d.SetGenero(genero); err != nil {
		return datosBase{}, err
	}
	if err := d.SetAnio(anio); err != nil {
		return datosBase{}, err
	}
	return d, nil
}

// Getters: receptor de valor porque solo leen y no modifican el struct.

// Titulo devuelve el título del contenido.
func (d datosBase) Titulo() string { return d.titulo }

// Genero devuelve el género del contenido.
func (d datosBase) Genero() string { return d.genero }

// Anio devuelve el año de estreno.
func (d datosBase) Anio() int { return d.anio }

// Setters: receptor puntero porque modifican el struct original. Con
// receptor de valor el cambio se haría sobre una copia y se perdería.
// Todos validan antes de asignar: si el dato es inválido, el campo
// conserva su valor anterior y se devuelve un error.

// SetTitulo cambia el título. No acepta títulos vacíos.
func (d *datosBase) SetTitulo(titulo string) error {
	titulo = strings.TrimSpace(titulo)
	if titulo == "" {
		return fmt.Errorf("%w: el título no puede estar vacío", ErrDatoInvalido)
	}
	d.titulo = titulo
	return nil
}

// SetGenero cambia el género. No acepta géneros vacíos.
func (d *datosBase) SetGenero(genero string) error {
	genero = strings.TrimSpace(genero)
	if genero == "" {
		return fmt.Errorf("%w: el género no puede estar vacío", ErrDatoInvalido)
	}
	d.genero = genero
	return nil
}

// SetAnio cambia el año de estreno. Debe estar entre 1888 y el año
// siguiente al actual (se permiten estrenos anunciados).
func (d *datosBase) SetAnio(anio int) error {
	maximo := time.Now().Year() + 1
	if anio < anioMinimo || anio > maximo {
		return fmt.Errorf("%w: el año debe estar entre %d y %d", ErrDatoInvalido, anioMinimo, maximo)
	}
	d.anio = anio
	return nil
}
