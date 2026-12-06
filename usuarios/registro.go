package usuarios

import (
	"fmt"
	"sort"
)

// Registro guarda todas las cuentas de la plataforma.
//
// Decisión de diseño: map[string]*Usuario con el correo como clave.
//   - map: al iniciar sesión se busca por correo, y con un map es una
//     búsqueda directa. También detecta al instante un correo repetido.
//   - *Usuario (puntero): si un usuario cambia su nombre, el cambio se
//     hace sobre el mismo objeto guardado en el registro. Con Usuario
//     (valor) el map guardaría una copia y el cambio se perdería.
type Registro struct {
	usuarios map[string]*Usuario
}

// NuevoRegistro crea un registro vacío con su map inicializado.
func NuevoRegistro() *Registro {
	return &Registro{usuarios: make(map[string]*Usuario)}
}

// Registrar crea una cuenta nueva. Devuelve el usuario creado, o un
// error si los datos son inválidos o el correo ya está registrado.
func (r *Registro) Registrar(nombre, correo string) (*Usuario, error) {
	u, err := NuevoUsuario(nombre, correo)
	if err != nil {
		return nil, err // ya viene con ErrNombreInvalido o ErrCorreoInvalido
	}
	if _, existe := r.usuarios[u.Correo()]; existe {
		return nil, fmt.Errorf("%w: %s", ErrCorreoDuplicado, u.Correo())
	}
	r.usuarios[u.Correo()] = u
	return u, nil
}

// IniciarSesion busca la cuenta asociada al correo y la devuelve.
// Devuelve ErrUsuarioNoExiste si no hay ninguna.
func (r *Registro) IniciarSesion(correo string) (*Usuario, error) {
	correo, err := validarCorreo(correo)
	if err != nil {
		return nil, err
	}
	u, existe := r.usuarios[correo]
	if !existe {
		return nil, fmt.Errorf("%w: %s", ErrUsuarioNoExiste, correo)
	}
	return u, nil
}

// Listar devuelve los usuarios ordenados alfabéticamente por nombre.
// Se ordena porque un map no garantiza ningún orden al recorrerlo.
func (r *Registro) Listar() []*Usuario {
	lista := make([]*Usuario, 0, len(r.usuarios))
	for _, u := range r.usuarios {
		lista = append(lista, u)
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].Nombre() < lista[j].Nombre() })
	return lista
}

// Cantidad devuelve cuántas cuentas hay registradas.
func (r *Registro) Cantidad() int { return len(r.usuarios) }
