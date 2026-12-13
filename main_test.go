package main

import (
	"errors"
	"strings"
	"testing"

	"github.com/pinky96/sistema-streaming/persistencia"
)

// plataformaDePrueba crea una plataforma que "lee del teclado" el texto
// indicado y guarda en memoria. Es posible porque NuevaPlataforma recibe
// interfaces (io.Reader y persistencia.Almacen), no tipos concretos.
func plataformaDePrueba(entrada string) (*Plataforma, *persistencia.Memoria) {
	mem := persistencia.NuevaMemoria()
	p := NuevaPlataforma(strings.NewReader(entrada), mem)
	p.cargarDatosDeEjemplo()
	return p, mem
}

// TestEntradaTerminadaAMitad comprueba la corrección pedida en la Etapa 2:
// si la entrada se termina en medio de una opción, el error ya no se
// descarta. La opción lo devuelve, el menú sale ordenadamente y guarda.
func TestEntradaTerminadaAMitad(t *testing.T) {
	// "1" = registrarse; se escribe el nombre pero la entrada termina
	// antes del correo.
	p, mem := plataformaDePrueba("1\nCarla\n")
	p.Ejecutar()

	if p.registro.Cantidad() != 2 {
		t.Errorf("no debía registrarse a nadie con datos incompletos; hay %d usuarios", p.registro.Cantidad())
	}
	if mem.Guardas() != 1 {
		t.Errorf("debía guardar una vez al salir; guardó %d", mem.Guardas())
	}
}

// TestLeerDevuelveErrEntradaTerminada revisa directamente el método leer.
func TestLeerDevuelveErrEntradaTerminada(t *testing.T) {
	p, _ := plataformaDePrueba("")
	if _, err := p.leer("?"); !errors.Is(err, errEntradaTerminada) {
		t.Errorf("se esperaba errEntradaTerminada, se obtuvo %v", err)
	}
	if _, err := p.leerEntero("?"); !errors.Is(err, errEntradaTerminada) {
		t.Errorf("leerEntero: se esperaba errEntradaTerminada, se obtuvo %v", err)
	}
}

// TestFlujoCompleto simula una sesión: iniciar sesión, reproducir,
// calificar y cargar los datos en una plataforma nueva.
func TestFlujoCompleto(t *testing.T) {
	entrada := strings.Join([]string{
		"2", "ana@correo.com", // iniciar sesión
		"10", "voces del yasuní", // reproducir (sin importar mayúsculas)
		"14", "Voces del Yasuní", "5", // calificar
		"14", "Río Arriba", // calificar sin haber visto → error antes de pedir estrellas
		"7", "X", "Drama", "abc", // año no numérico → error, sigue
		"0",
	}, "\n") + "\n"
	p, mem := plataformaDePrueba(entrada)
	p.Ejecutar()

	// Una plataforma nueva con el mismo almacén recupera la calificación.
	nueva := NuevaPlataforma(strings.NewReader(""), mem)
	if err := nueva.cargar(); err != nil {
		t.Fatal(err)
	}
	rep := nueva.reproductores["ana@correo.com"]
	if rep == nil {
		t.Fatal("no se recuperó la actividad de Ana")
	}
	cals := rep.Calificaciones()
	if len(cals) != 1 || cals[0].Estrellas != 5 {
		t.Errorf("se esperaba una calificación de 5, hay %+v", cals)
	}
}

// TestRecoverAtrapaPanic comprueba la red de seguridad de ejecutarOpcion:
// se fuerza un panic dejando el catálogo en nil y el menú lo convierte en
// un error normal en lugar de cerrarse.
func TestRecoverAtrapaPanic(t *testing.T) {
	p, _ := plataformaDePrueba("")
	p.catalogo = nil // estado imposible en uso normal
	err := p.ejecutarOpcion("4")
	if !errors.Is(err, errInterno) {
		t.Errorf("se esperaba errInterno, se obtuvo %v", err)
	}
}

func TestDibujarEstrellas(t *testing.T) {
	casos := map[float64]string{0: "☆☆☆☆☆", 3.2: "★★★☆☆", 4.5: "★★★★★", 9: "★★★★★"}
	for puntaje, esperado := range casos {
		if obtenido := dibujarEstrellas(puntaje); obtenido != esperado {
			t.Errorf("dibujarEstrellas(%v) = %s, se esperaba %s", puntaje, obtenido, esperado)
		}
	}
}
