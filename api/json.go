package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/pinky96/sistema-streaming/catalogo"
	"github.com/pinky96/sistema-streaming/persistencia"
	"github.com/pinky96/sistema-streaming/reproduccion"
	"github.com/pinky96/sistema-streaming/usuarios"
)

// Errores propios de la API.
var (
	// errSolicitudInvalida: el cuerpo no es JSON válido o trae campos
	// que no se esperan.
	errSolicitudInvalida = errors.New("solicitud inválida")
	// errGuardadoDesactivado: el archivo de datos estaba dañado al iniciar.
	errGuardadoDesactivado = errors.New("el guardado está desactivado porque el archivo de datos estaba dañado")
)

// tamanoMaximoCuerpo limita el JSON que se acepta (1 MB). Sin límite,
// alguien podría enviar un cuerpo enorme y agotar la memoria del servidor.
const tamanoMaximoCuerpo = 1 << 20

// ---------- Serialización: de Go a JSON ---------------------------------
//
// Serializar es convertir un valor de Go en texto JSON (json.Marshal o
// json.NewEncoder) y deserializar es lo contrario (json.Unmarshal o
// json.NewDecoder). Las etiquetas `json:"..."` de los structs indican el
// nombre de cada campo en el JSON.

// UsuarioJSON es como se ve un usuario en las respuestas.
type UsuarioJSON struct {
	Nombre string `json:"nombre"`
	Correo string `json:"correo"`
}

// ContenidoJSON es como se ve un contenido en las respuestas. Embebe el
// DTO de persistencia (sus campos aparecen al mismo nivel en el JSON) y
// agrega la ficha de una línea.
type ContenidoJSON struct {
	persistencia.ContenidoDTO
	Ficha string `json:"ficha"`
}

// CalificacionJSON es una calificación en las respuestas.
type CalificacionJSON struct {
	Titulo    string `json:"titulo"`
	Estrellas int    `json:"estrellas"`
}

// PuntajeJSON es una posición del ranking.
type PuntajeJSON struct {
	Posicion int     `json:"posicion"`
	Titulo   string  `json:"titulo"`
	Tipo     string  `json:"tipo"`
	Promedio float64 `json:"promedio"`
	Votos    int     `json:"votos"`
}

// ErrorJSON es el cuerpo de toda respuesta de error. Campo solo aparece
// en los errores de validación (*catalogo.ErrorValidacion).
type ErrorJSON struct {
	Error string `json:"error"`
	Campo string `json:"campo,omitempty"`
}

func usuarioAJSON(u *usuarios.Usuario) UsuarioJSON {
	return UsuarioJSON{Nombre: u.Nombre(), Correo: u.Correo()}
}

func contenidoAJSON(c catalogo.Contenido) (ContenidoJSON, error) {
	dto, err := persistencia.ContenidoADTO(c)
	if err != nil {
		return ContenidoJSON{}, err
	}
	return ContenidoJSON{ContenidoDTO: dto, Ficha: c.Ficha()}, nil
}

// contenidosAJSON convierte una lista. Devuelve un slice vacío (no nil)
// para que el JSON sea [] y no null cuando no hay resultados.
func contenidosAJSON(lista []catalogo.Contenido) ([]ContenidoJSON, error) {
	resultado := make([]ContenidoJSON, 0, len(lista))
	for _, c := range lista {
		cj, err := contenidoAJSON(c)
		if err != nil {
			return nil, err
		}
		resultado = append(resultado, cj)
	}
	return resultado, nil
}

// ---------- Escribir respuestas -----------------------------------------

// responderJSON serializa valor como JSON con el código de estado dado.
func (s *Servidor) responderJSON(w http.ResponseWriter, estado int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(estado)
	codificador := json.NewEncoder(w)
	codificador.SetIndent("", "  ")
	if err := codificador.Encode(valor); err != nil {
		// Las cabeceras ya se enviaron: no se puede cambiar la respuesta,
		// solo dejar constancia en el registro del servidor.
		s.registroLog.Printf("no se pudo escribir la respuesta JSON: %v", err)
	}
}

// responderError traduce un error de Go a una respuesta HTTP con el
// código de estado que corresponde y un cuerpo ErrorJSON.
func (s *Servidor) responderError(w http.ResponseWriter, err error) {
	cuerpo := ErrorJSON{Error: err.Error()}
	var ev *catalogo.ErrorValidacion
	if errors.As(err, &ev) {
		cuerpo.Campo = ev.Campo
	}
	estado := estadoHTTP(err)
	if estado == http.StatusInternalServerError {
		s.registroLog.Printf("error interno: %v", err)
	}
	s.responderJSON(w, estado, cuerpo)
}

// estadoHTTP elige el código de estado HTTP según el tipo de error.
// Es el equivalente de mensajeDeError del menú de consola: el mismo
// error de los paquetes se presenta de otra forma según quién lo recibe.
//
//	400 Bad Request          → los datos enviados no son válidos
//	404 Not Found            → no existe lo que se busca
//	409 Conflict             → choca con algo que ya existe
//	422 Unprocessable Entity → datos válidos, pero la regla no lo permite
//	503 Service Unavailable  → el guardado está desactivado
//	500 Internal Server Error→ falla del servidor (por ejemplo, el disco)
func estadoHTTP(err error) int {
	switch {
	case errors.Is(err, errSolicitudInvalida),
		errors.Is(err, catalogo.ErrDatoInvalido),
		errors.Is(err, usuarios.ErrNombreInvalido),
		errors.Is(err, usuarios.ErrCorreoInvalido),
		errors.Is(err, reproduccion.ErrCalificacionInvalida),
		errors.Is(err, persistencia.ErrDatosInconsistentes):
		return http.StatusBadRequest
	case errors.Is(err, catalogo.ErrNoEncontrado),
		errors.Is(err, usuarios.ErrUsuarioNoExiste):
		return http.StatusNotFound
	case errors.Is(err, catalogo.ErrDuplicado),
		errors.Is(err, usuarios.ErrCorreoDuplicado),
		errors.Is(err, reproduccion.ErrYaEnFavoritos):
		return http.StatusConflict
	case errors.Is(err, reproduccion.ErrNoVisto):
		return http.StatusUnprocessableEntity
	case errors.Is(err, errGuardadoDesactivado):
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}

// ---------- Leer peticiones ---------------------------------------------

// leerJSON deserializa el cuerpo de la petición en destino.
//
// Es estricta a propósito: rechaza cuerpos de más de 1 MB, campos que no
// existen en el struct (así un error de tipeo como "titlo" no pasa en
// silencio) y texto sobrante después del JSON.
func leerJSON(w http.ResponseWriter, r *http.Request, destino any) error {
	r.Body = http.MaxBytesReader(w, r.Body, tamanoMaximoCuerpo)
	decodificador := json.NewDecoder(r.Body)
	decodificador.DisallowUnknownFields()

	if err := decodificador.Decode(destino); err != nil {
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("%w: el cuerpo está vacío, se esperaba JSON", errSolicitudInvalida)
		}
		return fmt.Errorf("%w: %w", errSolicitudInvalida, err)
	}
	if decodificador.More() {
		return fmt.Errorf("%w: hay texto de más después del JSON", errSolicitudInvalida)
	}
	return nil
}

// ---------- Middleware --------------------------------------------------

// grabadorDeEstado envuelve al http.ResponseWriter para recordar qué
// código de estado se respondió.
//
// Es un ejemplo de interfaz embebida en un struct: al embeber
// http.ResponseWriter, el struct obtiene todos sus métodos (Header,
// Write, WriteHeader) y por lo tanto cumple la interfaz. Solo se
// reescribe WriteHeader para anotar el código antes de pasarlo.
type grabadorDeEstado struct {
	http.ResponseWriter
	estado int
}

func (g *grabadorDeEstado) WriteHeader(estado int) {
	g.estado = estado
	g.ResponseWriter.WriteHeader(estado)
}

// registrarPeticion es un middleware: una función que envuelve a otro
// manejador. Deja en el registro del servidor una línea por petición
// (método, ruta, código y tiempo), útil para ver qué pasa en la demo.
func (s *Servidor) registrarPeticion(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		g := &grabadorDeEstado{ResponseWriter: w, estado: http.StatusOK}
		siguiente.ServeHTTP(g, r)
		s.registroLog.Printf("%-6s %-45s %d %s", r.Method, r.URL.RequestURI(), g.estado,
			time.Since(inicio).Round(time.Microsecond))
	})
}
