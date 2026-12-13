package catalogo

import (
	"errors"
	"testing"
)

// TestConstructoresValidan revisa, con una tabla de casos, que cada
// constructor rechace los datos inválidos con un *ErrorValidacion que
// indique el campo correcto.
func TestConstructoresValidan(t *testing.T) {
	casos := []struct {
		nombre string
		crear  func() (Contenido, error)
		campo  string // campo que debe fallar; "" si debe funcionar
	}{
		{"película válida", func() (Contenido, error) { return ComoContenido(NuevaPelicula("A", "Drama", 2020, 90)) }, ""},
		{"título vacío", func() (Contenido, error) { return ComoContenido(NuevaPelicula("  ", "Drama", 2020, 90)) }, "título"},
		{"año imposible", func() (Contenido, error) { return ComoContenido(NuevaPelicula("A", "Drama", 1500, 90)) }, "año"},
		{"duración cero", func() (Contenido, error) { return ComoContenido(NuevaPelicula("A", "Drama", 2020, 0)) }, "duración"},
		{"serie sin temporadas", func() (Contenido, error) { return ComoContenido(NuevaSerie("S", "Drama", 2020, 0, 5)) }, "temporadas"},
		{"serie con pocos episodios", func() (Contenido, error) { return ComoContenido(NuevaSerie("S", "Drama", 2020, 3, 2)) }, "episodios"},
		{"documental válido", func() (Contenido, error) { return ComoContenido(NuevoDocumental("D", "Doc", 2020, 50, "Mar")) }, ""},
		{"documental sin tema", func() (Contenido, error) { return ComoContenido(NuevoDocumental("D", "Doc", 2020, 50, " ")) }, "tema"},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			c, err := caso.crear()
			if caso.campo == "" {
				if err != nil || c == nil {
					t.Fatalf("se esperaba éxito, se obtuvo %v", err)
				}
				return
			}
			if c != nil {
				t.Error("con error, el contenido debe ser un nil verdadero")
			}
			// errors.Is funciona gracias al método Unwrap de ErrorValidacion.
			if !errors.Is(err, ErrDatoInvalido) {
				t.Fatalf("se esperaba ErrDatoInvalido, se obtuvo %v", err)
			}
			var ev *ErrorValidacion
			if !errors.As(err, &ev) || ev.Campo != caso.campo {
				t.Fatalf("se esperaba error en el campo %q, se obtuvo %v", caso.campo, err)
			}
		})
	}
}

// TestSetterConservaValor revisa la encapsulación: un setter que falla
// no cambia el valor anterior.
func TestSetterConservaValor(t *testing.T) {
	p, err := NuevaPelicula("A", "Drama", 2020, 90)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.SetDuracion(-5); err == nil {
		t.Fatal("SetDuracion(-5) debía fallar")
	}
	if p.Duracion() != 90 {
		t.Errorf("la duración cambió a %d; debía seguir en 90", p.Duracion())
	}
}

func TestCatalogo(t *testing.T) {
	cat := NuevoCatalogo()
	titulos := []string{"Zeta", "Alfa", "Medio"}
	for _, titulo := range titulos {
		p, err := NuevaPelicula(titulo, "Drama", 2020, 90)
		if err != nil {
			t.Fatal(err)
		}
		if err := cat.Agregar(p); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("conserva el orden de llegada", func(t *testing.T) {
		for i, c := range cat.Todos() {
			if c.Titulo() != titulos[i] {
				t.Errorf("posición %d: %q, se esperaba %q", i, c.Titulo(), titulos[i])
			}
		}
	})
	t.Run("rechaza duplicados sin importar mayúsculas", func(t *testing.T) {
		d, err := NuevoDocumental(" ALFA ", "Doc", 2020, 30, "x")
		if err != nil {
			t.Fatal(err)
		}
		if err := cat.Agregar(d); !errors.Is(err, ErrDuplicado) {
			t.Errorf("se esperaba ErrDuplicado, se obtuvo %v", err)
		}
	})
	t.Run("buscar inexistente", func(t *testing.T) {
		if _, err := cat.Buscar("nada"); !errors.Is(err, ErrNoEncontrado) {
			t.Errorf("se esperaba ErrNoEncontrado, se obtuvo %v", err)
		}
	})
	t.Run("rechaza contenido nil", func(t *testing.T) {
		if err := cat.Agregar(nil); !errors.Is(err, ErrDatoInvalido) {
			t.Errorf("se esperaba ErrDatoInvalido, se obtuvo %v", err)
		}
	})
}

// TestPolimorfismo revisa que cada tipo responda con su propio mensaje
// aunque se los use a través de la misma interfaz.
func TestPolimorfismo(t *testing.T) {
	var contenidos []Contenido
	for _, crear := range []func() (Contenido, error){
		func() (Contenido, error) { return ComoContenido(NuevaPelicula("P", "G", 2020, 90)) },
		func() (Contenido, error) { return ComoContenido(NuevaSerie("S", "G", 2020, 1, 3)) },
		func() (Contenido, error) { return ComoContenido(NuevoDocumental("D", "G", 2020, 40, "Mar")) },
	} {
		c, err := crear()
		if err != nil {
			t.Fatal(err)
		}
		contenidos = append(contenidos, c)
	}
	vistos := map[string]bool{}
	for _, c := range contenidos {
		vistos[c.Reproducir()] = true
	}
	if len(vistos) != 3 {
		t.Errorf("se esperaban 3 mensajes distintos, hubo %d", len(vistos))
	}
}
