package catalogo

import (
	"errors"
	"fmt"
)

// Errores del paquete catalogo. Se declaran como variables exportadas
// para que quien llama pueda reconocerlos con errors.Is y mostrar un
// mensaje distinto según el problema, en lugar de comparar textos.
var (
	// ErrDatoInvalido indica que un dato del contenido no pasó la validación
	// (título vacío, año fuera de rango, duración negativa, etc.).
	// Los errores de tipo *ErrorValidacion "envuelven" este error, así que
	// errors.Is(err, ErrDatoInvalido) también los reconoce.
	ErrDatoInvalido = errors.New("dato inválido")

	// ErrDuplicado indica que ya existe un contenido con el mismo título.
	ErrDuplicado = errors.New("el contenido ya existe en el catálogo")

	// ErrNoEncontrado indica que el título buscado no está en el catálogo.
	ErrNoEncontrado = errors.New("contenido no encontrado")
)

// ErrorValidacion es un error con datos: además del mensaje, guarda QUÉ
// campo falló y POR QUÉ.
//
// En Go, error es una interfaz con un solo método:
//
//	type error interface { Error() string }
//
// Cualquier tipo que tenga el método Error() string cumple la interfaz y
// puede devolverse donde se espera un error. Así se crean errores propios
// con más información que un texto fijo.
//
// Con errors.As, quien recibe el error puede recuperar el struct y leer
// el campo que falló (el menú lo usa para decir "revisa el campo año").
type ErrorValidacion struct {
	Campo  string // nombre del campo que falló: "título", "año", ...
	Motivo string // explicación para la persona usuaria
}

// Error cumple la interfaz error.
func (e *ErrorValidacion) Error() string {
	return fmt.Sprintf("%s en %s: %s", ErrDatoInvalido, e.Campo, e.Motivo)
}

// Unwrap conecta este error con ErrDatoInvalido. Gracias a este método,
// errors.Is(err, ErrDatoInvalido) devuelve true para cualquier
// *ErrorValidacion: el código que solo pregunta "¿es un dato inválido?"
// sigue funcionando sin conocer el struct.
func (e *ErrorValidacion) Unwrap() error { return ErrDatoInvalido }

// invalido es un atajo para crear un *ErrorValidacion. Devuelve el tipo
// error (la interfaz) para usarlo directamente en un return.
func invalido(campo, motivo string) error {
	return &ErrorValidacion{Campo: campo, Motivo: motivo}
}
