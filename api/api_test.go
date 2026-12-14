package api

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/pinky96/sistema-streaming/catalogo"
	"github.com/pinky96/sistema-streaming/persistencia"
	"github.com/pinky96/sistema-streaming/reproduccion"
	"github.com/pinky96/sistema-streaming/usuarios"
)

// servidorDePrueba arma un servidor con un usuario y una película,
// guardando en memoria. httptest.NewServer lo levanta en un puerto libre
// de verdad, así las pruebas hacen peticiones HTTP reales.
func servidorDePrueba(t *testing.T) (*httptest.Server, *persistencia.Memoria) {
	t.Helper()
	e := persistencia.Estado{
		Registro:      usuarios.NuevoRegistro(),
		Catalogo:      catalogo.NuevoCatalogo(),
		Reproductores: map[string]*reproduccion.Reproductor{},
	}
	if _, err := e.Registro.Registrar("Ana", "ana@correo.com"); err != nil {
		t.Fatal(err)
	}
	p, err := catalogo.NuevaPelicula("Río Arriba", "Drama", 2023, 118)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Catalogo.Agregar(p); err != nil {
		t.Fatal(err)
	}
	mem := persistencia.NuevaMemoria()
	srv, err := NuevoServidor(e, mem, true, log.New(io.Discard, "", 0))
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv.Rutas())
	t.Cleanup(ts.Close)
	return ts, mem
}

// pedir hace una petición y devuelve el código y el cuerpo.
func pedir(t *testing.T, ts *httptest.Server, metodo, ruta, cuerpo string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(metodo, ts.URL+ruta, strings.NewReader(cuerpo))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	datos, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(datos)
}

// TestServicios recorre los servicios con una tabla de casos. El orden
// importa: cada caso parte del estado que dejaron los anteriores (por
// ejemplo, se reproduce antes de calificar).
func TestServicios(t *testing.T) {
	ts, mem := servidorDePrueba(t)
	casos := []struct {
		nombre, metodo, ruta, cuerpo string
		estado                       int
		contiene                     string // texto que debe aparecer en la respuesta
	}{
		{"índice", "GET", "/", "", 200, `"/api/ranking"`},
		{"listar usuarios", "GET", "/api/usuarios", "", 200, `"ana@correo.com"`},
		{"registrar", "POST", "/api/usuarios", `{"nombre":"Luis","correo":"luis@correo.com"}`, 201, `"luis@correo.com"`},
		{"registrar duplicado", "POST", "/api/usuarios", `{"nombre":"Luis","correo":"LUIS@correo.com"}`, 409, "ya está registrado"},
		{"registrar correo inválido", "POST", "/api/usuarios", `{"nombre":"Eva","correo":"eva"}`, 400, "correo inválido"},
		{"JSON roto", "POST", "/api/usuarios", `{"nombre":`, 400, "solicitud inválida"},
		{"campo desconocido", "POST", "/api/usuarios", `{"nombre":"Eva","correo":"e@x.com","edad":3}`, 400, "unknown field"},
		{"cuerpo vacío", "POST", "/api/usuarios", ``, 400, "vacío"},
		{"cambiar nombre", "PATCH", "/api/usuarios/ana@correo.com", `{"nombre":"Ana María"}`, 200, `"Ana María"`},
		{"catálogo", "GET", "/api/contenidos", "", 200, `"Río Arriba"`},
		{"filtrar género sin resultados", "GET", "/api/contenidos?genero=Terror", "", 200, "[]"},
		{"buscar con tilde y espacio", "GET", "/api/contenidos/r%C3%ADo%20arriba", "", 200, `"duracion_min": 118`},
		{"buscar inexistente", "GET", "/api/contenidos/Nada", "", 404, "no encontrado"},
		{"agregar documental", "POST", "/api/contenidos",
			`{"tipo":"documental","titulo":"Mar","genero":"Doc","anio":2024,"duracion_min":50,"tema":"Océano"}`, 201, `"tema": "Océano"`},
		{"agregar con año inválido", "POST", "/api/contenidos",
			`{"tipo":"pelicula","titulo":"X","genero":"Y","anio":1500,"duracion_min":50}`, 400, `"campo": "año"`},
		{"agregar tipo desconocido", "POST", "/api/contenidos",
			`{"tipo":"podcast","titulo":"X","genero":"Y","anio":2020}`, 400, "tipo de contenido desconocido"},
		{"calificar sin ver", "POST", "/api/usuarios/ana@correo.com/calificaciones", `{"titulo":"Mar","estrellas":5}`, 422, "ya reprodujiste"},
		{"reproducir", "POST", "/api/usuarios/ana@correo.com/reproducciones", `{"titulo":"mar"}`, 201, "documental"},
		{"calificar fuera de rango", "POST", "/api/usuarios/ana@correo.com/calificaciones", `{"titulo":"Mar","estrellas":9}`, 400, "1 a 5"},
		{"calificar", "POST", "/api/usuarios/ana@correo.com/calificaciones", `{"titulo":"Mar","estrellas":5}`, 201, `"estrellas": 5`},
		{"ver calificaciones", "GET", "/api/usuarios/ana@correo.com/calificaciones", "", 200, `"Mar"`},
		{"favorito", "POST", "/api/usuarios/ana@correo.com/favoritos", `{"titulo":"Río Arriba"}`, 201, `"Río Arriba"`},
		{"favorito repetido", "POST", "/api/usuarios/ana@correo.com/favoritos", `{"titulo":"Río Arriba"}`, 409, "ya está en favoritos"},
		{"ver favoritos", "GET", "/api/usuarios/ana@correo.com/favoritos", "", 200, `"Río Arriba"`},
		{"ver historial", "GET", "/api/usuarios/ana@correo.com/historial", "", 200, `"Mar"`},
		{"historial de usuario inexistente", "GET", "/api/usuarios/nadie@x.com/historial", "", 404, "no existe"},
		{"ranking", "GET", "/api/ranking", "", 200, `"promedio": 5`},
		{"método no permitido", "DELETE", "/api/ranking", "", 405, ""},
		{"ruta inexistente", "GET", "/api/peliculas", "", 404, ""},
	}
	for _, caso := range casos {
		estado, cuerpo := pedir(t, ts, caso.metodo, caso.ruta, caso.cuerpo)
		if estado != caso.estado || !strings.Contains(cuerpo, caso.contiene) {
			t.Errorf("%s: %s %s → %d %s\n  se esperaba %d y que contenga %q",
				caso.nombre, caso.metodo, caso.ruta, estado, cuerpo, caso.estado, caso.contiene)
		}
	}
	// Solo los cambios exitosos guardan: registrar, cambiar nombre,
	// agregar documental, reproducir, calificar y favorito = 6.
	if mem.Guardas() != 6 {
		t.Errorf("se esperaban 6 guardados, hubo %d", mem.Guardas())
	}
}

// TestRespuestaEsJSONValido comprueba la serialización: la respuesta se
// puede volver a convertir en los structs de Go (deserializar).
func TestRespuestaEsJSONValido(t *testing.T) {
	ts, _ := servidorDePrueba(t)
	_, cuerpo := pedir(t, ts, "GET", "/api/contenidos", "")
	var lista []ContenidoJSON
	if err := json.Unmarshal([]byte(cuerpo), &lista); err != nil {
		t.Fatalf("la respuesta no es JSON válido: %v", err)
	}
	if len(lista) != 1 || lista[0].Tipo != persistencia.TipoPelicula || lista[0].DuracionMin != 118 {
		t.Errorf("contenido inesperado: %+v", lista)
	}
}

// TestPeticionesSimultaneas lanza 50 reproducciones al mismo tiempo, cada
// una en su goroutine. Sin el sync.Mutex del Servidor, los maps y el
// slice del historial se corromperían (go test -race lo detecta).
func TestPeticionesSimultaneas(t *testing.T) {
	ts, _ := servidorDePrueba(t)
	const n = 50
	var grupo sync.WaitGroup
	for i := 0; i < n; i++ {
		grupo.Add(1)
		go func() {
			defer grupo.Done()
			resp, err := ts.Client().Post(ts.URL+"/api/usuarios/ana@correo.com/reproducciones",
				"application/json", strings.NewReader(`{"titulo":"Río Arriba"}`))
			if err != nil {
				t.Error(err)
				return
			}
			if err := resp.Body.Close(); err != nil {
				t.Error(err)
			}
		}()
	}
	grupo.Wait()

	_, cuerpo := pedir(t, ts, "GET", "/api/usuarios/ana@correo.com/historial", "")
	var historial []ContenidoJSON
	if err := json.Unmarshal([]byte(cuerpo), &historial); err != nil {
		t.Fatal(err)
	}
	if len(historial) != n {
		t.Errorf("se esperaban %d reproducciones en el historial, hay %d", n, len(historial))
	}
}

func TestNuevoServidorValida(t *testing.T) {
	if _, err := NuevoServidor(persistencia.Estado{}, persistencia.NuevaMemoria(), true, nil); err == nil {
		t.Error("con estado incompleto debía fallar")
	}
}
