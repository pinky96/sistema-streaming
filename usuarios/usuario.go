// Package usuarios modela a las personas usuarias de la plataforma y el
// registro que las agrupa (alta, inicio de sesión y listado).
//
// En la Etapa 1 un usuario era una entrada de un map[string]string
// (correo → nombre). Ahora es un struct con campos no exportados y
// acceso por métodos.
package usuarios

import (
	"errors"
	"fmt"
	"strings"
)

// Errores del paquete usuarios, reconocibles con errors.Is.
var (
	// ErrNombreInvalido indica un nombre vacío o demasiado corto.
	ErrNombreInvalido = errors.New("nombre inválido")
	// ErrCorreoInvalido indica un correo sin formato válido.
	ErrCorreoInvalido = errors.New("correo inválido")
	// ErrCorreoDuplicado indica que el correo ya tiene una cuenta.
	ErrCorreoDuplicado = errors.New("el correo ya está registrado")
	// ErrUsuarioNoExiste indica que no hay cuenta con ese correo.
	ErrUsuarioNoExiste = errors.New("no existe una cuenta con ese correo")
)

// Usuario representa a una persona registrada en la plataforma.
type Usuario struct {
	nombre string
	correo string // identificador único: no tiene setter (ver Correo)
}

// NuevoUsuario crea un usuario validando nombre y correo. Es la única
// forma de crear un Usuario válido desde fuera del paquete, porque sus
// campos no se exportan.
func NuevoUsuario(nombre, correo string) (*Usuario, error) {
	u := &Usuario{}
	if err := u.SetNombre(nombre); err != nil {
		return nil, err
	}
	correo, err := validarCorreo(correo)
	if err != nil {
		return nil, err
	}
	u.correo = correo
	return u, nil
}

// Nombre devuelve el nombre de la persona usuaria.
func (u Usuario) Nombre() string { return u.nombre }

// Correo devuelve el correo de la persona usuaria.
//
// No existe SetCorreo a propósito: el correo es la clave con la que el
// Registro guarda al usuario en su map. Si se pudiera cambiar desde
// afuera, el map quedaría apuntando a una clave vieja.
func (u Usuario) Correo() string { return u.correo }

// SetNombre cambia el nombre. Usa receptor puntero para modificar el
// usuario original y valida que tenga al menos 2 caracteres.
func (u *Usuario) SetNombre(nombre string) error {
	nombre = strings.TrimSpace(nombre)
	if len([]rune(nombre)) < 2 {
		return fmt.Errorf("%w: debe tener al menos 2 caracteres", ErrNombreInvalido)
	}
	u.nombre = nombre
	return nil
}

// String permite imprimir un Usuario directamente con fmt.
func (u Usuario) String() string {
	return fmt.Sprintf("%s <%s>", u.nombre, u.correo)
}

// validarCorreo normaliza el correo (minúsculas, sin espacios) y revisa
// un formato mínimo: texto antes y después de una única "@", y un punto
// en el dominio. No pretende cubrir todo el estándar de correos, solo
// evitar errores de tipeo evidentes.
func validarCorreo(correo string) (string, error) {
	correo = strings.ToLower(strings.TrimSpace(correo))
	partes := strings.Split(correo, "@")
	if len(partes) != 2 || partes[0] == "" || !strings.Contains(partes[1], ".") ||
		strings.HasPrefix(partes[1], ".") || strings.HasSuffix(partes[1], ".") {
		return "", fmt.Errorf("%w: %q (ejemplo válido: nombre@correo.com)", ErrCorreoInvalido, correo)
	}
	return correo, nil
}
