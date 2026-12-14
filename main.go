// Sistema de Gestión de Streaming — Programación Orientada a Objetos (UIDE)
// Proyecto integrador de las 4 unidades.
//
// main.go arma la plataforma, carga los datos guardados (o los de
// ejemplo la primera vez) y arranca en uno de dos modos:
//
//	go run .        → menú de consola (menu.go)
//	go run . -api   → servicios web JSON en http://localhost:8080 (paquete api)
//
// Los dos modos usan los mismos paquetes (usuarios, catalogo,
// reproduccion, persistencia) y el mismo archivo de datos.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"

	"github.com/pinky96/sistema-streaming/api"
	"github.com/pinky96/sistema-streaming/catalogo"
	"github.com/pinky96/sistema-streaming/persistencia"
	"github.com/pinky96/sistema-streaming/reproduccion"
	"github.com/pinky96/sistema-streaming/usuarios"
)

// archivoDatos es el archivo donde se guardan los datos entre ejecuciones.
const archivoDatos = "streaming.json"

// Plataforma une los módulos del sistema y recuerda quién tiene la
// sesión abierta.
type Plataforma struct {
	registro      *usuarios.Registro
	catalogo      *catalogo.Catalogo
	reproductores map[string]*reproduccion.Reproductor // clave: correo
	sesion        *reproduccion.Reproductor            // nil = nadie conectado
	entrada       *bufio.Scanner

	// almacen es una INTERFAZ: la plataforma no sabe si guarda en un
	// archivo o en memoria. main le pasa un ArchivoJSON y las pruebas una
	// Memoria (inyección de dependencias).
	almacen persistencia.Almacen
	// puedeGuardar se apaga si el archivo existente está dañado, para no
	// sobrescribirlo con datos de ejemplo y perder la información.
	puedeGuardar bool
}

// NuevaPlataforma crea la plataforma vacía.
//
// Recibe la entrada como io.Reader (otra interfaz de la biblioteca
// estándar): en el programa real es os.Stdin (el teclado) y en las
// pruebas un texto con las respuestas ya escritas.
func NuevaPlataforma(entrada io.Reader, almacen persistencia.Almacen) *Plataforma {
	return &Plataforma{
		registro:      usuarios.NuevoRegistro(),
		catalogo:      catalogo.NuevoCatalogo(),
		reproductores: make(map[string]*reproduccion.Reproductor),
		entrada:       bufio.NewScanner(entrada),
		almacen:       almacen,
		puedeGuardar:  true,
	}
}

// Iniciar carga los datos guardados. Cada resultado posible de la carga
// se maneja distinto:
//   - sin error: se usan los datos guardados;
//   - ErrSinDatos: es la primera ejecución, se cargan datos de ejemplo;
//   - cualquier otro error: el archivo existe pero está dañado. Se avisa,
//     se usan datos de ejemplo y se desactiva el guardado para no
//     sobrescribir el archivo (así se puede revisar o recuperar).
func (p *Plataforma) Iniciar() {
	err := p.cargar()
	switch {
	case err == nil:
		fmt.Printf("✔ Datos cargados: %d usuario(s), %d contenido(s)\n",
			p.registro.Cantidad(), p.catalogo.Cantidad())
	case errors.Is(err, persistencia.ErrSinDatos):
		fmt.Println("Primera ejecución: se cargan datos de ejemplo.")
		p.cargarDatosDeEjemplo()
	default:
		fmt.Println("✖ No se pudieron cargar los datos guardados:", err)
		fmt.Println("  Se usarán datos de ejemplo y NO se guardará nada al salir,")
		fmt.Println("  para no sobrescribir el archivo. Revísalo o bórralo.")
		p.cargarDatosDeEjemplo()
		p.puedeGuardar = false
	}
}

// cargar lee el almacén y reemplaza el estado de la plataforma. Si algo
// falla, el estado actual no se toca: Importar no devuelve datos a medias.
func (p *Plataforma) cargar() error {
	inst, err := p.almacen.Cargar()
	if err != nil {
		return err
	}
	estado, err := persistencia.Importar(inst)
	if err != nil {
		return fmt.Errorf("%w: %w", persistencia.ErrDatosInconsistentes, err)
	}
	p.registro = estado.Registro
	p.catalogo = estado.Catalogo
	p.reproductores = estado.Reproductores
	p.sesion = nil
	return nil
}

// errGuardadoDesactivado se devuelve al intentar guardar después de
// encontrar un archivo dañado al iniciar.
var errGuardadoDesactivado = errors.New("el guardado está desactivado porque el archivo de datos estaba dañado")

// guardar escribe el estado actual en el almacén.
func (p *Plataforma) guardar() error {
	if !p.puedeGuardar {
		return errGuardadoDesactivado
	}
	inst, err := persistencia.Exportar(persistencia.Estado{
		Registro:      p.registro,
		Catalogo:      p.catalogo,
		Reproductores: p.reproductores,
	})
	if err != nil {
		return err
	}
	return p.almacen.Guardar(inst)
}

// dondeSeGuarda describe el almacén para los mensajes.
//
// Usa una aserción de tipo con "ok": pregunta si el almacén, además de
// cumplir Almacen, tiene un método Ruta(). ArchivoJSON lo tiene y Memoria
// no. Si no lo tiene, ok es false y no hay panic.
func (p *Plataforma) dondeSeGuarda() string {
	if conRuta, ok := p.almacen.(interface{ Ruta() string }); ok {
		return conRuta.Ruta()
	}
	return "memoria"
}

// cargarDatosDeEjemplo agrega algunos usuarios y contenidos para que la
// primera ejecución no empiece vacía. Si algún dato fallara, el error se
// muestra en lugar de ignorarse.
func (p *Plataforma) cargarDatosDeEjemplo() {
	for _, u := range [][2]string{
		{"Ana Quito", "ana@correo.com"},
		{"Luis Ríos", "luis@correo.com"},
	} {
		if _, err := p.registro.Registrar(u[0], u[1]); err != nil {
			fmt.Println("Error al cargar usuario de ejemplo:", err)
		}
	}

	// Cada elemento es una función que construye un contenido. Así todos
	// se recorren en un solo for, aunque sean de tipos distintos.
	ejemplos := []func() (catalogo.Contenido, error){
		func() (catalogo.Contenido, error) {
			return catalogo.ComoContenido(catalogo.NuevaPelicula("La Nube Andina", "Documental", 2024, 95))
		},
		func() (catalogo.Contenido, error) {
			return catalogo.ComoContenido(catalogo.NuevaPelicula("Río Arriba", "Drama", 2023, 118))
		},
		func() (catalogo.Contenido, error) {
			return catalogo.ComoContenido(catalogo.NuevaSerie("Código Abierto", "Documental", 2026, 2, 16))
		},
		func() (catalogo.Contenido, error) {
			return catalogo.ComoContenido(catalogo.NuevaSerie("Selva Adentro", "Aventura", 2025, 1, 8))
		},
		func() (catalogo.Contenido, error) {
			return catalogo.ComoContenido(catalogo.NuevoDocumental("Voces del Yasuní", "Documental", 2025, 72, "Amazonía"))
		},
	}
	for _, crear := range ejemplos {
		c, err := crear()
		if err == nil {
			err = p.catalogo.Agregar(c)
		}
		if err != nil {
			fmt.Println("Error al cargar contenido de ejemplo:", err)
		}
	}
}

// servirAPI arranca los servicios web con el estado ya cargado y los
// mantiene funcionando hasta que se presione Ctrl+C.
func (p *Plataforma) servirAPI(direccion string) error {
	srv, err := api.NuevoServidor(persistencia.Estado{
		Registro:      p.registro,
		Catalogo:      p.catalogo,
		Reproductores: p.reproductores,
	}, p.almacen, p.puedeGuardar, log.New(os.Stdout, "[api] ", log.Ltime))
	if err != nil {
		return err
	}

	// signal.NotifyContext crea un contexto que se cancela al recibir
	// Ctrl+C (os.Interrupt). api.Escuchar lo vigila para apagarse en orden.
	ctx, detener := signal.NotifyContext(context.Background(), os.Interrupt)
	defer detener()

	fmt.Printf("Servicios web en http://%s  (Ctrl+C para detener)\n", direccion)
	if err := api.Escuchar(ctx, direccion, srv.Rutas()); err != nil {
		return err
	}
	fmt.Println("\nServidor detenido. Los datos se guardaron después de cada cambio.")
	return nil
}

func main() {
	// Opciones de la línea de comandos (paquete flag).
	modoAPI := flag.Bool("api", false, "arranca los servicios web en lugar del menú")
	direccion := flag.String("dir", "localhost:8080", "dirección y puerto de los servicios web")
	flag.Parse()

	almacen, err := persistencia.NuevoArchivoJSON(archivoDatos)
	if err != nil {
		fmt.Println("No se pudo preparar el almacenamiento:", err)
		os.Exit(1)
	}
	p := NuevaPlataforma(os.Stdin, almacen)
	p.Iniciar()

	if *modoAPI {
		if err := p.servirAPI(*direccion); err != nil {
			fmt.Println("✖", err)
			os.Exit(1)
		}
		return
	}
	p.Ejecutar()
}
