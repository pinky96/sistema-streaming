// Package persistencia guarda y recupera los datos de la plataforma para
// que no se pierdan al cerrar el programa (Etapa 3).
//
// Diseño en dos capas:
//
//  1. La interfaz Almacen dice QUÉ se puede hacer (guardar y cargar),
//     sin decir DÓNDE. Hay dos implementaciones:
//     - ArchivoJSON: guarda en un archivo .json en el disco.
//     - Memoria: guarda en una variable; la usan las pruebas, para no
//     crear archivos.
//     La Plataforma solo conoce la interfaz, así que se puede cambiar el
//     lugar de guardado (por ejemplo, a una base de datos) sin tocarla.
//
//  2. Los structs de dominio (Usuario, Pelicula, ...) tienen sus campos
//     privados por encapsulación, y el paquete encoding/json solo puede
//     leer y escribir campos exportados. Por eso se usan structs "DTO"
//     (objetos de transferencia de datos) con campos públicos, que solo
//     existen para pasar datos al archivo y de vuelta. Al cargar, los
//     objetos se reconstruyen con los constructores (NuevaPelicula, ...),
//     así que un archivo editado a mano con datos inválidos se rechaza
//     igual que si se escribieran en el menú.
package persistencia

import "errors"

// Almacen es la interfaz de cualquier lugar donde se puedan guardar los
// datos de la plataforma.
type Almacen interface {
	// Guardar escribe la instantánea completa, reemplazando la anterior.
	Guardar(Instantanea) error
	// Cargar devuelve la última instantánea guardada. Si nunca se guardó
	// nada devuelve ErrSinDatos, que no es una falla: es la primera vez.
	Cargar() (Instantanea, error)
}

// Errores del paquete persistencia, reconocibles con errors.Is.
var (
	// ErrSinDatos indica que todavía no hay nada guardado.
	ErrSinDatos = errors.New("todavía no hay datos guardados")
	// ErrArchivoInvalido indica que el archivo existe pero no se puede
	// interpretar (JSON roto o versión desconocida).
	ErrArchivoInvalido = errors.New("el archivo de datos no es válido")
	// ErrDatosInconsistentes indica que el archivo se leyó bien pero sus
	// datos no encajan (por ejemplo, un favorito que no está en el catálogo).
	ErrDatosInconsistentes = errors.New("los datos guardados no son consistentes")
)

// VersionFormato identifica la forma del archivo. Si en el futuro cambia
// la estructura, se sube este número y los archivos viejos se detectan
// en lugar de leerse mal.
const VersionFormato = 1

// ---------- DTOs: la forma de los datos dentro del archivo -------------
// Las etiquetas `json:"..."` indican el nombre de cada campo en el
// archivo; "omitempty" omite el campo cuando está vacío.

// Instantanea es todo el estado de la plataforma en un momento dado.
type Instantanea struct {
	Version    int            `json:"version"`
	Usuarios   []UsuarioDTO   `json:"usuarios"`
	Contenidos []ContenidoDTO `json:"contenidos"`
	Actividad  []ActividadDTO `json:"actividad"`
}

// UsuarioDTO es un usuario tal como se guarda en el archivo.
type UsuarioDTO struct {
	Nombre string `json:"nombre"`
	Correo string `json:"correo"`
}

// Valores posibles de ContenidoDTO.Tipo.
const (
	TipoPelicula   = "pelicula"
	TipoSerie      = "serie"
	TipoDocumental = "documental"
)

// ContenidoDTO guarda cualquier tipo de contenido. El campo Tipo indica
// cuál es, y según eso se usan unos campos u otros. Hace falta porque
// el archivo JSON no sabe nada de interfaces: al cargar hay que saber si
// se debe llamar a NuevaPelicula, NuevaSerie o NuevoDocumental.
type ContenidoDTO struct {
	Tipo        string `json:"tipo"`
	Titulo      string `json:"titulo"`
	Genero      string `json:"genero"`
	Anio        int    `json:"anio"`
	DuracionMin int    `json:"duracion_min,omitempty"` // película y documental
	Temporadas  int    `json:"temporadas,omitempty"`   // serie
	Episodios   int    `json:"episodios,omitempty"`    // serie
	Tema        string `json:"tema,omitempty"`         // documental
}

// ActividadDTO es lo que hizo un usuario. Los contenidos se guardan por
// título (no copiados): al cargar se buscan en el catálogo, así cada
// contenido existe una sola vez en memoria.
type ActividadDTO struct {
	Correo         string            `json:"correo"`
	Historial      []string          `json:"historial"`
	Favoritos      []string          `json:"favoritos"`
	Calificaciones []CalificacionDTO `json:"calificaciones"`
}

// CalificacionDTO es una calificación tal como se guarda en el archivo.
type CalificacionDTO struct {
	Titulo    string `json:"titulo"`
	Estrellas int    `json:"estrellas"`
}
