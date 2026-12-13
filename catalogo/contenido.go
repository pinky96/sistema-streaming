// Package catalogo modela los contenidos de la plataforma (películas y
// series) y el catálogo que los agrupa.
//
// En la Etapa 1 cada contenido era un map[string]string. En la Etapa 2
// cada tipo de contenido pasó a ser un struct con campos no exportados
// que cumple la interfaz Contenido. En la Etapa 3 la interfaz se divide
// en interfaces más pequeñas, se agrega el tipo Documental y los errores
// de validación pasan a ser un tipo propio (*ErrorValidacion).
package catalogo

import (
	"fmt"
	"strings"
	"time"
)

// ---------- Interfaces ------------------------------------------------
//
// En la Etapa 2 había una sola interfaz grande. En la Etapa 3 se divide
// en dos interfaces pequeñas, cada una con una sola responsabilidad, y
// Contenido se arma juntándolas (composición de interfaces):
//
//	Describible  → lo que se necesita para MOSTRAR un contenido
//	Reproducible → lo que se necesita para REPRODUCIRLO
//	Contenido    → Describible + Reproducible
//
// Ventaja: cada función pide solo lo que usa. Listar, por ejemplo, solo
// necesita describir, así que recibe Describible; cualquier cosa con
// título y ficha (aunque no se pueda reproducir) podría listarse.

// Describible lo cumple todo lo que se puede mostrar en un listado.
type Describible interface {
	Titulo() string
	Genero() string
	Anio() int
	Tipo() string  // "Película", "Serie", "Documental", ...
	Ficha() string // descripción de una línea para listados
}

// Reproducible lo cumple todo lo que se puede reproducir.
type Reproducible interface {
	Reproducir() string // mensaje de reproducción propio de cada tipo
}

// Contenido es la interfaz que cumple todo lo que puede estar en el
// catálogo: se puede describir Y reproducir.
//
// Por qué una interfaz: el catálogo, la búsqueda y el reproductor no
// necesitan saber si trabajan con una película, una serie o un
// documental; solo necesitan estos métodos. Documental se agregó en la
// Etapa 3 implementando la interfaz, y Catalogo y Reproductor no
// cambiaron ni una línea.
type Contenido interface {
	Describible
	Reproducible
}

// Comprobación en tiempo de compilación: si algún tipo deja de cumplir
// la interfaz (por ejemplo, se borra su método Ficha), el programa no
// compila y el error aparece aquí, no cuando alguien lo use. La variable
// se llama _ porque no se usa: solo sirve para que el compilador revise.
var (
	_ Contenido = (*Pelicula)(nil)
	_ Contenido = (*Serie)(nil)
	_ Contenido = (*Documental)(nil)
)

// ComoContenido convierte el resultado de un constructor (*Pelicula,
// *Serie, *Documental) en (Contenido, error).
//
// Evita una trampa clásica de las interfaces en Go: si un constructor
// falla devuelve un puntero nil, y al guardar ese puntero en una
// variable de tipo interfaz, la interfaz NO es nil (tiene un tipo
// adentro aunque el valor sea nil), y un "if c == nil" no lo detecta.
// Aquí, si hay error, se devuelve un nil verdadero.
//
// Es genérica ([T Contenido]) para servir con los tres constructores.
func ComoContenido[T Contenido](c T, err error) (Contenido, error) {
	if err != nil {
		return nil, err
	}
	return c, nil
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
// conserva su valor anterior y se devuelve un *ErrorValidacion.

// limpiar quita los espacios del principio y del final. Se usa en todos
// los setters de texto para que "  Drama " se guarde como "Drama".
func limpiar(texto string) string { return strings.TrimSpace(texto) }

// SetTitulo cambia el título. No acepta títulos vacíos.
func (d *datosBase) SetTitulo(titulo string) error {
	titulo = limpiar(titulo)
	if titulo == "" {
		return invalido("título", "no puede estar vacío")
	}
	d.titulo = titulo
	return nil
}

// SetGenero cambia el género. No acepta géneros vacíos.
func (d *datosBase) SetGenero(genero string) error {
	genero = limpiar(genero)
	if genero == "" {
		return invalido("género", "no puede estar vacío")
	}
	d.genero = genero
	return nil
}

// SetAnio cambia el año de estreno. Debe estar entre 1888 y el año
// siguiente al actual (se permiten estrenos anunciados).
func (d *datosBase) SetAnio(anio int) error {
	maximo := time.Now().Year() + 1
	if anio < anioMinimo || anio > maximo {
		return invalido("año", fmt.Sprintf("debe estar entre %d y %d", anioMinimo, maximo))
	}
	d.anio = anio
	return nil
}
