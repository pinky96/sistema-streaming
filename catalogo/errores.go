package catalogo

import "errors"

// Errores del paquete catalogo. Se declaran como variables exportadas
// para que quien llama pueda reconocerlos con errors.Is y mostrar un
// mensaje distinto según el problema, en lugar de comparar textos.
var (
	// ErrDatoInvalido indica que un dato del contenido no pasó la validación
	// (título vacío, año fuera de rango, duración negativa, etc.).
	ErrDatoInvalido = errors.New("dato inválido")

	// ErrDuplicado indica que ya existe un contenido con el mismo título.
	ErrDuplicado = errors.New("el contenido ya existe en el catálogo")

	// ErrNoEncontrado indica que el título buscado no está en el catálogo.
	ErrNoEncontrado = errors.New("contenido no encontrado")
)
