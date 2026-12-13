package catalogo

import (
	"fmt"
	"strings"
)

// Catalogo agrupa todos los contenidos de la plataforma.
//
// Decisión de diseño: se usan dos estructuras de datos juntas.
//   - contenidos (map): la operación más frecuente es buscar por título,
//     y con un map la búsqueda es directa, sin recorrer toda la lista.
//     También permite detectar duplicados al agregar.
//   - orden (slice): un map de Go no conserva el orden de inserción, y
//     al listar el catálogo queremos mostrarlo en el orden en que se
//     agregaron los contenidos. El slice guarda ese orden.
//
// Ambos campos son no exportados: solo se modifican con Agregar, así
// nunca pueden quedar desincronizados.
type Catalogo struct {
	contenidos map[string]Contenido // clave: título normalizado
	orden      []string             // claves en orden de llegada
}

// NuevoCatalogo crea un catálogo vacío listo para usarse. El constructor
// es necesario porque un map sin inicializar (nil) produce un panic al
// escribir en él.
func NuevoCatalogo() *Catalogo {
	return &Catalogo{contenidos: make(map[string]Contenido)}
}

// clave normaliza un título para usarlo como clave del map, de modo que
// "Río Arriba", "río arriba" y "  RÍO ARRIBA " se consideren el mismo.
func clave(titulo string) string {
	return strings.ToLower(strings.TrimSpace(titulo))
}

// Agregar incorpora un contenido (película, serie o documental).
// Devuelve ErrDatoInvalido si el contenido es nil y ErrDuplicado si ya
// existe otro con el mismo título.
func (c *Catalogo) Agregar(contenido Contenido) error {
	if contenido == nil {
		return invalido("contenido", "no se puede agregar un contenido vacío")
	}
	k := clave(contenido.Titulo())
	if _, existe := c.contenidos[k]; existe {
		return fmt.Errorf("%w: %q", ErrDuplicado, contenido.Titulo())
	}
	c.contenidos[k] = contenido
	c.orden = append(c.orden, k)
	return nil
}

// Buscar devuelve el contenido con ese título, sin distinguir mayúsculas.
// Si no existe devuelve ErrNoEncontrado, envuelto con el título buscado
// para que el mensaje sea claro.
func (c *Catalogo) Buscar(titulo string) (Contenido, error) {
	contenido, existe := c.contenidos[clave(titulo)]
	if !existe {
		return nil, fmt.Errorf("%w: %q", ErrNoEncontrado, strings.TrimSpace(titulo))
	}
	return contenido, nil
}

// FiltrarPorGenero devuelve los contenidos de un género, en el orden del
// catálogo. Devuelve un slice vacío (no un error) si no hay ninguno,
// porque no encontrar resultados en un filtro es un caso normal.
func (c *Catalogo) FiltrarPorGenero(genero string) []Contenido {
	resultado := []Contenido{}
	for _, k := range c.orden {
		if strings.EqualFold(c.contenidos[k].Genero(), strings.TrimSpace(genero)) {
			resultado = append(resultado, c.contenidos[k])
		}
	}
	return resultado
}

// Todos devuelve todos los contenidos en orden de llegada. Devuelve un
// slice nuevo: modificarlo no altera el catálogo.
func (c *Catalogo) Todos() []Contenido {
	resultado := make([]Contenido, 0, len(c.orden))
	for _, k := range c.orden {
		resultado = append(resultado, c.contenidos[k])
	}
	return resultado
}

// Cantidad devuelve cuántos contenidos hay en el catálogo.
func (c *Catalogo) Cantidad() int { return len(c.orden) }

// Listar devuelve una lista numerada para imprimir en consola.
//
// Polimorfismo: se llama a Ficha() sin saber si cada elemento es una
// Pelicula, una Serie o un Documental; cada tipo responde con su propio
// formato.
//
// Es genérica ([T Describible]) para aceptar tanto []Contenido como
// []Describible: Listar solo necesita describir, así que pide la
// interfaz más pequeña posible. En Go un []Contenido no se puede pasar
// donde se espera un []Describible, y el parámetro de tipo T resuelve eso.
func Listar[T Describible](contenidos []T) string {
	if len(contenidos) == 0 {
		return "  (no hay contenidos para mostrar)"
	}
	lineas := make([]string, 0, len(contenidos))
	for i, c := range contenidos {
		lineas = append(lineas, fmt.Sprintf("  %d. %s", i+1, c.Ficha()))
	}
	return strings.Join(lineas, "\n")
}
