package usuarios

import (
	"errors"
	"testing"
)

func TestRegistro(t *testing.T) {
	r := NuevoRegistro()
	if _, err := r.Registrar("Ana", "Ana@Correo.com "); err != nil {
		t.Fatal(err)
	}

	casos := []struct {
		nombre, correo string
		esperado       error
	}{
		{"Luis", "ana@correo.com", ErrCorreoDuplicado}, // normaliza mayúsculas
		{"Luis", "sin-arroba.com", ErrCorreoInvalido},
		{"Luis", "luis@dominio", ErrCorreoInvalido},
		{"L", "luis@correo.com", ErrNombreInvalido},
	}
	for _, caso := range casos {
		if _, err := r.Registrar(caso.nombre, caso.correo); !errors.Is(err, caso.esperado) {
			t.Errorf("Registrar(%q, %q): se esperaba %v, se obtuvo %v",
				caso.nombre, caso.correo, caso.esperado, err)
		}
	}
	if r.Cantidad() != 1 {
		t.Errorf("solo debía haber 1 usuario, hay %d", r.Cantidad())
	}
	if _, err := r.IniciarSesion("nadie@correo.com"); !errors.Is(err, ErrUsuarioNoExiste) {
		t.Errorf("se esperaba ErrUsuarioNoExiste, se obtuvo %v", err)
	}
}

func TestSetNombreConservaValor(t *testing.T) {
	u, err := NuevoUsuario("Ana", "ana@correo.com")
	if err != nil {
		t.Fatal(err)
	}
	if err := u.SetNombre(" "); err == nil {
		t.Fatal("SetNombre vacío debía fallar")
	}
	if u.Nombre() != "Ana" {
		t.Errorf("el nombre cambió a %q", u.Nombre())
	}
}
