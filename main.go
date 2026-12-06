// Sistema de Gestión de Streaming — Programación Orientada a Objetos (UIDE)
// Etapa 2: desarrollo con structs, encapsulación, manejo de errores e
// interfaces.
//
// main.go solo arma la plataforma con datos de ejemplo y arranca el menú.
// La lógica está en los paquetes usuarios, catalogo y reproduccion; la
// interacción con la consola está en menu.go.
package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/pinky96/sistema-streaming/catalogo"
	"github.com/pinky96/sistema-streaming/reproduccion"
	"github.com/pinky96/sistema-streaming/usuarios"
)

// Plataforma une los tres módulos del sistema y recuerda quién tiene la
// sesión abierta.
type Plataforma struct {
	registro      *usuarios.Registro
	catalogo      *catalogo.Catalogo
	reproductores map[string]*reproduccion.Reproductor // clave: correo
	sesion        *reproduccion.Reproductor            // nil = nadie conectado
	entrada       *bufio.Scanner
}

// NuevaPlataforma crea la plataforma vacía, leyendo de la entrada estándar.
func NuevaPlataforma() *Plataforma {
	return &Plataforma{
		registro:      usuarios.NuevoRegistro(),
		catalogo:      catalogo.NuevoCatalogo(),
		reproductores: make(map[string]*reproduccion.Reproductor),
		entrada:       bufio.NewScanner(os.Stdin),
	}
}

// cargarDatosDeEjemplo agrega algunos usuarios y contenidos para que la
// demostración no empiece vacía. Si algún dato fallara, el error se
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

	// Se construyen con los constructores, que validan; por eso cada
	// uno devuelve (contenido, error).
	var contenidos []catalogo.Contenido
	if peli, err := catalogo.NuevaPelicula("La Nube Andina", "Documental", 2024, 95); err == nil {
		contenidos = append(contenidos, peli)
	} else {
		fmt.Println("Error al cargar contenido de ejemplo:", err)
	}
	if peli, err := catalogo.NuevaPelicula("Río Arriba", "Drama", 2023, 118); err == nil {
		contenidos = append(contenidos, peli)
	} else {
		fmt.Println("Error al cargar contenido de ejemplo:", err)
	}
	if serie, err := catalogo.NuevaSerie("Código Abierto", "Documental", 2026, 2, 16); err == nil {
		contenidos = append(contenidos, serie)
	} else {
		fmt.Println("Error al cargar contenido de ejemplo:", err)
	}
	if serie, err := catalogo.NuevaSerie("Selva Adentro", "Aventura", 2025, 1, 8); err == nil {
		contenidos = append(contenidos, serie)
	} else {
		fmt.Println("Error al cargar contenido de ejemplo:", err)
	}

	for _, c := range contenidos {
		if err := p.catalogo.Agregar(c); err != nil {
			fmt.Println("Error al cargar contenido de ejemplo:", err)
		}
	}
}

func main() {
	p := NuevaPlataforma()
	p.cargarDatosDeEjemplo()
	p.Ejecutar()
}
