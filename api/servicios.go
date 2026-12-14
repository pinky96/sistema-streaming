package api

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/pinky96/sistema-streaming/catalogo"
	"github.com/pinky96/sistema-streaming/persistencia"
	"github.com/pinky96/sistema-streaming/reproduccion"
)

// Patrón de cada manejador (handler):
//  1. Leer y validar la entrada (ruta, parámetros o cuerpo JSON). Esto
//     se hace ANTES de tomar el candado, porque no toca datos compartidos.
//  2. Tomar el candado (s.mu.Lock) y soltarlo al terminar (defer Unlock).
//  3. Llamar al método del paquete correspondiente.
//  4. Si hubo cambios, guardar.
//  5. Responder en JSON: el resultado o el error con su código HTTP.

// Cuerpos JSON que reciben los servicios.
type (
	solicitudRegistro struct {
		Nombre string `json:"nombre"`
		Correo string `json:"correo"`
	}
	solicitudNombre struct {
		Nombre string `json:"nombre"`
	}
	solicitudTitulo struct {
		Titulo string `json:"titulo"`
	}
	solicitudCalificacion struct {
		Titulo    string `json:"titulo"`
		Estrellas int    `json:"estrellas"`
	}
)

// guardarYResponder guarda los cambios y, si todo sale bien, responde con
// el estado y el valor indicados. Lo usan todos los servicios que
// modifican datos.
func (s *Servidor) guardarYResponder(w http.ResponseWriter, estado int, valor any) {
	if err := s.guardar(); err != nil {
		s.responderError(w, fmt.Errorf("el cambio se aplicó pero no se pudo guardar: %w", err))
		return
	}
	s.responderJSON(w, estado, valor)
}

// indice (GET /) describe los servicios disponibles. Así, al abrir
// http://localhost:8080 en el navegador se ve qué ofrece la API.
func (s *Servidor) indice(w http.ResponseWriter, r *http.Request) {
	s.responderJSON(w, http.StatusOK, map[string]any{
		"sistema":   "Sistema de Gestión de Streaming",
		"servicios": s.servicios(),
	})
}

// ---------- Usuarios ----------------------------------------------------

// 1. GET /api/usuarios → lista de usuarios ordenada por nombre.
func (s *Servidor) listarUsuarios(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	lista := make([]UsuarioJSON, 0, s.registro.Cantidad())
	for _, u := range s.registro.Listar() {
		lista = append(lista, usuarioAJSON(u))
	}
	s.responderJSON(w, http.StatusOK, lista)
}

// 2. POST /api/usuarios {"nombre","correo"} → 201 con el usuario creado.
func (s *Servidor) registrarUsuario(w http.ResponseWriter, r *http.Request) {
	var sol solicitudRegistro
	if err := leerJSON(w, r, &sol); err != nil {
		s.responderError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	u, err := s.registro.Registrar(sol.Nombre, sol.Correo)
	if err != nil {
		s.responderError(w, err)
		return
	}
	s.guardarYResponder(w, http.StatusCreated, usuarioAJSON(u))
}

// 3. PATCH /api/usuarios/{correo} {"nombre"} → usuario con el nombre nuevo.
// PATCH significa "modificar una parte del recurso".
func (s *Servidor) cambiarNombre(w http.ResponseWriter, r *http.Request) {
	var sol solicitudNombre
	if err := leerJSON(w, r, &sol); err != nil {
		s.responderError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	u, err := s.registro.IniciarSesion(r.PathValue("correo"))
	if err != nil {
		s.responderError(w, err)
		return
	}
	if err := u.SetNombre(sol.Nombre); err != nil {
		s.responderError(w, err)
		return
	}
	s.guardarYResponder(w, http.StatusOK, usuarioAJSON(u))
}

// ---------- Catálogo ----------------------------------------------------

// 4. GET /api/contenidos[?genero=Drama] → catálogo completo o filtrado.
// El filtro va como parámetro de consulta (?genero=) porque es opcional.
func (s *Servidor) listarContenidos(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	lista := s.catalogo.Todos()
	if genero := strings.TrimSpace(r.URL.Query().Get("genero")); genero != "" {
		lista = s.catalogo.FiltrarPorGenero(genero)
	}
	respuesta, err := contenidosAJSON(lista)
	if err != nil {
		s.responderError(w, err)
		return
	}
	s.responderJSON(w, http.StatusOK, respuesta)
}

// 5. GET /api/contenidos/{titulo} → un contenido. Los espacios y tildes
// del título van codificados en la URL (Río%20Arriba); PathValue los
// decodifica.
func (s *Servidor) buscarContenido(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, err := s.catalogo.Buscar(r.PathValue("titulo"))
	if err != nil {
		s.responderError(w, err)
		return
	}
	respuesta, err := contenidoAJSON(c)
	if err != nil {
		s.responderError(w, err)
		return
	}
	s.responderJSON(w, http.StatusOK, respuesta)
}

// 6. POST /api/contenidos {"tipo":"pelicula"|"serie"|"documental", ...}
// → 201 con el contenido creado.
//
// Polimorfismo a través de JSON: el mismo servicio crea los tres tipos.
// DTOAContenido elige el constructor según "tipo" y, desde ahí, el
// catálogo recibe un catalogo.Contenido sin saber cuál es.
func (s *Servidor) agregarContenido(w http.ResponseWriter, r *http.Request) {
	var dto persistencia.ContenidoDTO
	if err := leerJSON(w, r, &dto); err != nil {
		s.responderError(w, err)
		return
	}
	c, err := persistencia.DTOAContenido(dto)
	if err != nil {
		s.responderError(w, err)
		return
	}
	respuesta, err := contenidoAJSON(c)
	if err != nil {
		s.responderError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.catalogo.Agregar(c); err != nil {
		s.responderError(w, err)
		return
	}
	s.guardarYResponder(w, http.StatusCreated, respuesta)
}

// ---------- Actividad del usuario ---------------------------------------

// contenidoParaUsuario busca al usuario de la ruta ({correo}) y el
// contenido con el título recibido en el JSON. Lo comparten reproducir,
// agregarFavorito y calificar. Se llama con el candado tomado.
func (s *Servidor) contenidoParaUsuario(r *http.Request, titulo string) (*reproduccion.Reproductor, catalogo.Contenido, error) {
	rep, err := s.reproductorDe(r.PathValue("correo"))
	if err != nil {
		return nil, nil, err
	}
	c, err := s.catalogo.Buscar(titulo)
	if err != nil {
		return nil, nil, err
	}
	return rep, c, nil
}

// 7. POST /api/usuarios/{correo}/reproducciones {"titulo"} → 201 con el
// mensaje de reproducción (distinto según el tipo: polimorfismo).
func (s *Servidor) reproducir(w http.ResponseWriter, r *http.Request) {
	var sol solicitudTitulo
	if err := leerJSON(w, r, &sol); err != nil {
		s.responderError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	rep, c, err := s.contenidoParaUsuario(r, sol.Titulo)
	if err != nil {
		s.responderError(w, err)
		return
	}
	mensaje, err := rep.Reproducir(c)
	if err != nil {
		s.responderError(w, err)
		return
	}
	s.guardarYResponder(w, http.StatusCreated, map[string]string{
		"mensaje": mensaje,
		"titulo":  c.Titulo(),
		"tipo":    c.Tipo(),
	})
}

// 8. GET /api/usuarios/{correo}/historial → lo reproducido, en orden.
func (s *Servidor) verHistorial(w http.ResponseWriter, r *http.Request) {
	s.responderListaDeUsuario(w, r, (*reproduccion.Reproductor).Historial)
}

// 9. POST /api/usuarios/{correo}/favoritos {"titulo"} → 201.
func (s *Servidor) agregarFavorito(w http.ResponseWriter, r *http.Request) {
	var sol solicitudTitulo
	if err := leerJSON(w, r, &sol); err != nil {
		s.responderError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	rep, c, err := s.contenidoParaUsuario(r, sol.Titulo)
	if err != nil {
		s.responderError(w, err)
		return
	}
	if err := rep.AgregarAFavoritos(c); err != nil {
		s.responderError(w, err)
		return
	}
	respuesta, err := contenidoAJSON(c)
	if err != nil {
		s.responderError(w, err)
		return
	}
	s.guardarYResponder(w, http.StatusCreated, respuesta)
}

// 10. GET /api/usuarios/{correo}/favoritos → favoritos por título.
func (s *Servidor) verFavoritos(w http.ResponseWriter, r *http.Request) {
	s.responderListaDeUsuario(w, r, (*reproduccion.Reproductor).Favoritos)
}

// responderListaDeUsuario es común a historial y favoritos. Recibe como
// parámetro el MÉTODO a llamar: (*reproduccion.Reproductor).Historial es
// una "expresión de método", una función que recibe el reproductor como
// primer argumento. Así no se repite el mismo código dos veces.
func (s *Servidor) responderListaDeUsuario(w http.ResponseWriter, r *http.Request,
	obtener func(*reproduccion.Reproductor) []catalogo.Contenido) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rep, err := s.reproductorDe(r.PathValue("correo"))
	if err != nil {
		s.responderError(w, err)
		return
	}
	respuesta, err := contenidosAJSON(obtener(rep))
	if err != nil {
		s.responderError(w, err)
		return
	}
	s.responderJSON(w, http.StatusOK, respuesta)
}

// 11. POST /api/usuarios/{correo}/calificaciones {"titulo","estrellas"}
// → 201. Si ya estaba calificado, la calificación se reemplaza.
func (s *Servidor) calificar(w http.ResponseWriter, r *http.Request) {
	var sol solicitudCalificacion
	if err := leerJSON(w, r, &sol); err != nil {
		s.responderError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	rep, c, err := s.contenidoParaUsuario(r, sol.Titulo)
	if err != nil {
		s.responderError(w, err)
		return
	}
	if err := rep.Calificar(c, sol.Estrellas); err != nil {
		s.responderError(w, err)
		return
	}
	s.guardarYResponder(w, http.StatusCreated, CalificacionJSON{Titulo: c.Titulo(), Estrellas: sol.Estrellas})
}

// 12. GET /api/usuarios/{correo}/calificaciones → calificaciones del usuario.
func (s *Servidor) verCalificaciones(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rep, err := s.reproductorDe(r.PathValue("correo"))
	if err != nil {
		s.responderError(w, err)
		return
	}
	cals := rep.Calificaciones()
	respuesta := make([]CalificacionJSON, 0, len(cals))
	for _, cal := range cals {
		respuesta = append(respuesta, CalificacionJSON{Titulo: cal.Contenido.Titulo(), Estrellas: cal.Estrellas})
	}
	s.responderJSON(w, http.StatusOK, respuesta)
}

// ---------- Plataforma --------------------------------------------------

// 13. GET /api/ranking → contenidos mejor calificados por todos.
func (s *Servidor) verRanking(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	reps := make([]*reproduccion.Reproductor, 0, len(s.reproductores))
	for _, rep := range s.reproductores {
		reps = append(reps, rep)
	}
	ranking := reproduccion.Ranking(reps)
	respuesta := make([]PuntajeJSON, 0, len(ranking))
	for i, pt := range ranking {
		respuesta = append(respuesta, PuntajeJSON{
			Posicion: i + 1,
			Titulo:   pt.Contenido.Titulo(),
			Tipo:     pt.Contenido.Tipo(),
			Promedio: pt.Promedio,
			Votos:    pt.Votos,
		})
	}
	s.responderJSON(w, http.StatusOK, respuesta)
}
