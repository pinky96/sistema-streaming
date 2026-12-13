package reproduccion

import (
	"errors"
	"testing"

	"github.com/pinky96/sistema-streaming/catalogo"
	"github.com/pinky96/sistema-streaming/usuarios"
)

// nuevoRep es una función auxiliar de las pruebas: crea un reproductor
// y detiene la prueba si algo falla.
func nuevoRep(t *testing.T, correo string) *Reproductor {
	t.Helper()
	u, err := usuarios.NuevoUsuario("Prueba", correo)
	if err != nil {
		t.Fatal(err)
	}
	r, err := NuevoReproductor(u)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func peli(t *testing.T, titulo string) catalogo.Contenido {
	t.Helper()
	p, err := catalogo.NuevaPelicula(titulo, "Drama", 2020, 90)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestNuevoReproductorSinUsuario(t *testing.T) {
	if _, err := NuevoReproductor(nil); !errors.Is(err, ErrSinUsuario) {
		t.Errorf("se esperaba ErrSinUsuario, se obtuvo %v", err)
	}
}

func TestCalificar(t *testing.T) {
	r := nuevoRep(t, "a@b.com")
	a := peli(t, "A")

	if err := r.Calificar(a, 4); !errors.Is(err, ErrNoVisto) {
		t.Errorf("calificar sin ver: se esperaba ErrNoVisto, se obtuvo %v", err)
	}
	if _, err := r.Reproducir(a); err != nil {
		t.Fatal(err)
	}
	for _, malas := range []int{0, 6, -1} {
		if err := r.Calificar(a, malas); !errors.Is(err, ErrCalificacionInvalida) {
			t.Errorf("%d estrellas: se esperaba ErrCalificacionInvalida, se obtuvo %v", malas, err)
		}
	}
	if err := r.Calificar(a, 3); err != nil {
		t.Fatal(err)
	}
	if err := r.Calificar(a, 5); err != nil { // la segunda reemplaza a la primera
		t.Fatal(err)
	}
	cals := r.Calificaciones()
	if len(cals) != 1 || cals[0].Estrellas != 5 {
		t.Errorf("se esperaba una calificación de 5, se obtuvo %+v", cals)
	}
}

func TestFavoritosYHistorial(t *testing.T) {
	r := nuevoRep(t, "a@b.com")
	a := peli(t, "A")
	if err := r.AgregarAFavoritos(a); err != nil {
		t.Fatal(err)
	}
	if err := r.AgregarAFavoritos(a); !errors.Is(err, ErrYaEnFavoritos) {
		t.Errorf("se esperaba ErrYaEnFavoritos, se obtuvo %v", err)
	}

	// Historial devuelve una copia: modificarla no cambia el original.
	if _, err := r.Reproducir(a); err != nil {
		t.Fatal(err)
	}
	copia := r.Historial()
	copia[0] = nil
	if r.Historial()[0] == nil {
		t.Error("modificar la copia alteró el historial real")
	}
}

func TestRanking(t *testing.T) {
	a, b, c := peli(t, "A"), peli(t, "B"), peli(t, "C")
	ana, luis := nuevoRep(t, "ana@x.com"), nuevoRep(t, "luis@x.com")

	ver := func(r *Reproductor, cont catalogo.Contenido, estrellas int) {
		t.Helper()
		if _, err := r.Reproducir(cont); err != nil {
			t.Fatal(err)
		}
		if err := r.Calificar(cont, estrellas); err != nil {
			t.Fatal(err)
		}
	}
	ver(ana, a, 5)
	ver(luis, a, 4) // A: promedio 4.5 con 2 votos
	ver(ana, b, 3)  // B: 3.0
	ver(luis, c, 5) // C: 5.0 con 1 voto

	ranking := Ranking([]*Reproductor{ana, luis, nil})
	esperado := []string{"C", "A", "B"}
	if len(ranking) != len(esperado) {
		t.Fatalf("se esperaban %d resultados, hubo %d", len(esperado), len(ranking))
	}
	for i, titulo := range esperado {
		if ranking[i].Contenido.Titulo() != titulo {
			t.Errorf("puesto %d: %q, se esperaba %q", i+1, ranking[i].Contenido.Titulo(), titulo)
		}
	}
	if ranking[1].Promedio != 4.5 || ranking[1].Votos != 2 {
		t.Errorf("A debía tener 4.5 con 2 votos, tiene %+v", ranking[1])
	}
}
