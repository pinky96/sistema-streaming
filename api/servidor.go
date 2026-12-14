// Package api expone las funcionalidades del sistema como servicios web
// REST que reciben y responden en JSON (Unidad 4).
//
// Cómo encaja con el resto del sistema:
//
//	navegador / curl / app ──HTTP+JSON──▶ api ──▶ usuarios, catalogo,
//	                                              reproduccion
//	                                         └──▶ persistencia (guardar)
//
// El paquete api no tiene lógica de negocio propia: traduce cada
// petición HTTP a una llamada a los métodos que ya existían (Registrar,
// Buscar, Calificar, ...) y traduce el resultado, o el error, a JSON.
// Por eso las mismas validaciones del menú de consola protegen también
// a los servicios web.
package api

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/pinky96/sistema-streaming/catalogo"
	"github.com/pinky96/sistema-streaming/persistencia"
	"github.com/pinky96/sistema-streaming/reproduccion"
	"github.com/pinky96/sistema-streaming/usuarios"
)

// Servidor atiende los servicios web.
//
// Concurrencia: el paquete net/http atiende cada petición en su propia
// goroutine, así que dos personas pueden llamar a la API al mismo tiempo.
// Los maps de Go NO se pueden modificar desde dos goroutines a la vez
// (el programa puede fallar o corromper los datos). Por eso todo acceso
// a los datos pasa por el candado mu (sync.Mutex): una petición lo toma,
// trabaja y lo suelta; si otra llega mientras tanto, espera su turno.
type Servidor struct {
	mu            sync.Mutex
	registro      *usuarios.Registro
	catalogo      *catalogo.Catalogo
	reproductores map[string]*reproduccion.Reproductor
	almacen       persistencia.Almacen // interfaz: archivo o memoria
	puedeGuardar  bool
	registroLog   *log.Logger
}

// NuevoServidor crea el servidor a partir del estado ya cargado.
// puedeGuardar es false si el archivo de datos estaba dañado al iniciar.
// Si registroLog es nil, se usa el logger estándar de Go.
func NuevoServidor(e persistencia.Estado, almacen persistencia.Almacen, puedeGuardar bool, registroLog *log.Logger) (*Servidor, error) {
	if e.Registro == nil || e.Catalogo == nil || e.Reproductores == nil {
		return nil, errors.New("el estado de la plataforma está incompleto")
	}
	if almacen == nil {
		return nil, errors.New("falta el almacén de datos")
	}
	if registroLog == nil {
		registroLog = log.Default()
	}
	return &Servidor{
		registro:      e.Registro,
		catalogo:      e.Catalogo,
		reproductores: e.Reproductores,
		almacen:       almacen,
		puedeGuardar:  puedeGuardar,
		registroLog:   registroLog,
	}, nil
}

// servicio describe un servicio web: método HTTP, ruta, para qué sirve
// y qué función lo atiende.
//
// Los campos en mayúscula se serializan a JSON (el índice de la API los
// muestra); manejador está en minúscula, así que encoding/json lo ignora.
type servicio struct {
	Metodo      string `json:"metodo"`
	Ruta        string `json:"ruta"`
	Descripcion string `json:"descripcion"`
	manejador   http.HandlerFunc
}

// servicios es la tabla de todos los servicios web. Es la única fuente
// de verdad: Rutas registra cada fila y el índice (GET /) la muestra,
// así nunca puede haber una ruta sin documentar.
//
// En las rutas, lo que va entre llaves es variable y se lee con
// r.PathValue: {correo} o {titulo}.
func (s *Servidor) servicios() []servicio {
	return []servicio{
		// Usuarios
		{"GET", "/api/usuarios", "Listar usuarios", s.listarUsuarios},
		{"POST", "/api/usuarios", "Registrar usuario {nombre, correo}", s.registrarUsuario},
		{"PATCH", "/api/usuarios/{correo}", "Cambiar nombre {nombre}", s.cambiarNombre},
		// Catálogo
		{"GET", "/api/contenidos", "Ver catálogo (filtro opcional ?genero=)", s.listarContenidos},
		{"GET", "/api/contenidos/{titulo}", "Buscar contenido por título", s.buscarContenido},
		{"POST", "/api/contenidos", "Agregar película, serie o documental {tipo, ...}", s.agregarContenido},
		// Actividad del usuario
		{"POST", "/api/usuarios/{correo}/reproducciones", "Reproducir {titulo}", s.reproducir},
		{"GET", "/api/usuarios/{correo}/historial", "Ver historial", s.verHistorial},
		{"POST", "/api/usuarios/{correo}/favoritos", "Agregar a favoritos {titulo}", s.agregarFavorito},
		{"GET", "/api/usuarios/{correo}/favoritos", "Ver favoritos", s.verFavoritos},
		{"POST", "/api/usuarios/{correo}/calificaciones", "Calificar {titulo, estrellas}", s.calificar},
		{"GET", "/api/usuarios/{correo}/calificaciones", "Ver calificaciones del usuario", s.verCalificaciones},
		// Plataforma
		{"GET", "/api/ranking", "Mejor calificados", s.verRanking},
	}
}

// Rutas devuelve el enrutador con todos los servicios web.
//
// Desde Go 1.22 cada patrón puede llevar el método HTTP ("GET /ruta") y
// partes variables entre llaves. Si la ruta existe pero el método no
// coincide, Go responde automáticamente 405 (Method Not Allowed).
func (s *Servidor) Rutas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.indice) // {$}: solo la raíz exacta "/"
	for _, sv := range s.servicios() {
		mux.HandleFunc(sv.Metodo+" "+sv.Ruta, sv.manejador)
	}
	// Toda petición pasa primero por registrarPeticion (middleware).
	return s.registrarPeticion(mux)
}

// guardar escribe el estado en el almacén. Se llama después de cada
// cambio, con el candado ya tomado por quien llama.
func (s *Servidor) guardar() error {
	if !s.puedeGuardar {
		return errGuardadoDesactivado
	}
	inst, err := persistencia.Exportar(persistencia.Estado{
		Registro:      s.registro,
		Catalogo:      s.catalogo,
		Reproductores: s.reproductores,
	})
	if err != nil {
		return err
	}
	return s.almacen.Guardar(inst)
}

// reproductorDe devuelve el reproductor del usuario con ese correo y lo
// crea si es la primera vez. Devuelve ErrUsuarioNoExiste si el correo no
// está registrado. Se llama con el candado ya tomado.
func (s *Servidor) reproductorDe(correo string) (*reproduccion.Reproductor, error) {
	u, err := s.registro.IniciarSesion(correo)
	if err != nil {
		return nil, err
	}
	r, existe := s.reproductores[u.Correo()]
	if !existe {
		r, err = reproduccion.NuevoReproductor(u)
		if err != nil {
			return nil, err
		}
		s.reproductores[u.Correo()] = r
	}
	return r, nil
}

// ---------- Arranque y apagado ordenado ---------------------------------

// Escuchar arranca el servidor HTTP y lo mantiene funcionando hasta que
// se cancele ctx (por ejemplo, con Ctrl+C). Entonces deja de aceptar
// peticiones nuevas, espera hasta 5 segundos a que terminen las que
// están en curso y devuelve nil.
func Escuchar(ctx context.Context, direccion string, manejador http.Handler) error {
	srv := &http.Server{
		Addr:    direccion,
		Handler: manejador,
		// Sin este límite, un cliente lento podría mantener conexiones
		// abiertas indefinidamente (ataque "Slowloris").
		ReadHeaderTimeout: 5 * time.Second,
	}

	// ListenAndServe bloquea, así que corre en otra goroutine y avisa por
	// un canal si termina con error (por ejemplo, el puerto está ocupado).
	errServidor := make(chan error, 1)
	go func() {
		errServidor <- srv.ListenAndServe()
	}()

	select {
	case err := <-errServidor:
		return fmt.Errorf("el servidor se detuvo: %w", err)
	case <-ctx.Done():
		apagar, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelar()
		if err := srv.Shutdown(apagar); err != nil {
			return fmt.Errorf("no se pudo apagar el servidor ordenadamente: %w", err)
		}
		// Después de Shutdown, ListenAndServe devuelve http.ErrServerClosed,
		// que significa "se cerró porque lo pedimos": no es un error.
		if err := <-errServidor; !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}
