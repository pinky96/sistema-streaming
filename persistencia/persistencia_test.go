package persistencia

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/pinky96/sistema-streaming/catalogo"
	"github.com/pinky96/sistema-streaming/reproduccion"
	"github.com/pinky96/sistema-streaming/usuarios"
)

// estadoDePrueba arma un estado con los tres tipos de contenido y algo
// de actividad, para comprobar que todo sobrevive al guardar y cargar.
func estadoDePrueba(t *testing.T) Estado {
	t.Helper()
	e := Estado{
		Registro:      usuarios.NuevoRegistro(),
		Catalogo:      catalogo.NuevoCatalogo(),
		Reproductores: map[string]*reproduccion.Reproductor{},
	}
	u, err := e.Registro.Registrar("Ana", "ana@correo.com")
	if err != nil {
		t.Fatal(err)
	}
	var contenidos []catalogo.Contenido
	for _, crear := range []func() (catalogo.Contenido, error){
		func() (catalogo.Contenido, error) {
			return catalogo.ComoContenido(catalogo.NuevaPelicula("Peli", "Drama", 2020, 90))
		},
		func() (catalogo.Contenido, error) {
			return catalogo.ComoContenido(catalogo.NuevaSerie("Serie", "Drama", 2021, 2, 10))
		},
		func() (catalogo.Contenido, error) {
			return catalogo.ComoContenido(catalogo.NuevoDocumental("Doc", "Doc", 2022, 40, "Mar"))
		},
	} {
		c, err := crear()
		if err == nil {
			err = e.Catalogo.Agregar(c)
		}
		if err != nil {
			t.Fatal(err)
		}
		contenidos = append(contenidos, c)
	}
	s, d := contenidos[1], contenidos[2]
	r, err := reproduccion.NuevoReproductor(u)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Reproducir(d); err != nil {
		t.Fatal(err)
	}
	if err := r.Calificar(d, 4); err != nil {
		t.Fatal(err)
	}
	if err := r.AgregarAFavoritos(s); err != nil {
		t.Fatal(err)
	}
	e.Reproductores[u.Correo()] = r
	return e
}

// probarIdaYVuelta guarda y vuelve a cargar con cualquier Almacen. Como
// recibe la interfaz, la misma prueba sirve para ArchivoJSON y Memoria.
func probarIdaYVuelta(t *testing.T, a Almacen) {
	t.Helper()
	inst, err := Exportar(estadoDePrueba(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Guardar(inst); err != nil {
		t.Fatal(err)
	}
	leida, err := a.Cargar()
	if err != nil {
		t.Fatal(err)
	}
	e, err := Importar(leida)
	if err != nil {
		t.Fatal(err)
	}

	if e.Catalogo.Cantidad() != 3 {
		t.Errorf("se esperaban 3 contenidos, hay %d", e.Catalogo.Cantidad())
	}
	doc, err := e.Catalogo.Buscar("Doc")
	if err != nil {
		t.Fatal(err)
	}
	if d, ok := doc.(*catalogo.Documental); !ok || d.Tema() != "Mar" {
		t.Errorf("el documental no se recuperó bien: %#v", doc)
	}
	r := e.Reproductores["ana@correo.com"]
	if r == nil {
		t.Fatal("no se recuperó la actividad de Ana")
	}
	if len(r.Historial()) != 1 || len(r.Favoritos()) != 1 {
		t.Errorf("historial o favoritos incompletos")
	}
	if cals := r.Calificaciones(); len(cals) != 1 || cals[0].Estrellas != 4 {
		t.Errorf("calificación incorrecta: %+v", cals)
	}
}

func TestIdaYVueltaMemoria(t *testing.T) { probarIdaYVuelta(t, NuevaMemoria()) }

func TestIdaYVueltaArchivo(t *testing.T) {
	a, err := NuevoArchivoJSON(filepath.Join(t.TempDir(), "datos.json"))
	if err != nil {
		t.Fatal(err)
	}
	probarIdaYVuelta(t, a)
}

func TestSinDatos(t *testing.T) {
	a, err := NuevoArchivoJSON(filepath.Join(t.TempDir(), "no-existe.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, alm := range []Almacen{a, NuevaMemoria()} {
		if _, err := alm.Cargar(); !errors.Is(err, ErrSinDatos) {
			t.Errorf("%T: se esperaba ErrSinDatos, se obtuvo %v", alm, err)
		}
	}
}

func TestArchivoDanado(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "roto.json")
	casos := map[string]string{
		"JSON cortado":      `{"version": 1, "usuarios": [`,
		"versión que no es": `{"version": 99}`,
	}
	for nombre, contenido := range casos {
		if err := os.WriteFile(ruta, []byte(contenido), 0o600); err != nil {
			t.Fatal(err)
		}
		a, err := NuevoArchivoJSON(ruta)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := a.Cargar(); !errors.Is(err, ErrArchivoInvalido) {
			t.Errorf("%s: se esperaba ErrArchivoInvalido, se obtuvo %v", nombre, err)
		}
	}
}

func TestImportarRechazaDatosInvalidos(t *testing.T) {
	casos := map[string]Instantanea{
		"año imposible":    {Contenidos: []ContenidoDTO{{Tipo: TipoPelicula, Titulo: "A", Genero: "B", Anio: 1500, DuracionMin: 9}}},
		"tipo desconocido": {Contenidos: []ContenidoDTO{{Tipo: "podcast", Titulo: "A", Genero: "B", Anio: 2020}}},
		"favorito que no existe": {
			Usuarios:  []UsuarioDTO{{Nombre: "Ana", Correo: "ana@correo.com"}},
			Actividad: []ActividadDTO{{Correo: "ana@correo.com", Favoritos: []string{"Fantasma"}}},
		},
		"actividad sin usuario": {Actividad: []ActividadDTO{{Correo: "nadie@correo.com"}}},
	}
	for nombre, inst := range casos {
		if _, err := Importar(inst); err == nil {
			t.Errorf("%s: Importar debía fallar", nombre)
		}
	}
	// El año imposible debe llegar como error de validación del catálogo.
	_, err := Importar(casos["año imposible"])
	var ev *catalogo.ErrorValidacion
	if !errors.As(err, &ev) || ev.Campo != "año" {
		t.Errorf("se esperaba un ErrorValidacion en «año», se obtuvo %v", err)
	}
}
