package catalogo

import "fmt"

// Documental es el tipo de contenido agregado en la Etapa 3. Se parece a
// una película (una sola pieza con duración), pero además tiene un tema
// y se reproduce con su propio mensaje.
//
// Sirve como prueba de que la interfaz Contenido cumple su objetivo: para
// agregar este tipo solo se creó este archivo. Catalogo, Reproductor y
// Listar funcionan con documentales sin haber cambiado, porque trabajan
// con la interfaz y no con tipos concretos.
type Documental struct {
	datosBase
	duracionMin int
	tema        string // de qué trata: "Ecología", "Historia", ...
}

// NuevoDocumental crea un documental validando todos sus datos.
func NuevoDocumental(titulo, genero string, anio, duracionMin int, tema string) (*Documental, error) {
	base, err := nuevosDatosBase(titulo, genero, anio)
	if err != nil {
		return nil, err
	}
	d := &Documental{datosBase: base}
	if err := d.SetDuracion(duracionMin); err != nil {
		return nil, err
	}
	if err := d.SetTema(tema); err != nil {
		return nil, err
	}
	return d, nil
}

// Duracion devuelve la duración en minutos.
func (d Documental) Duracion() int { return d.duracionMin }

// Tema devuelve el tema del documental.
func (d Documental) Tema() string { return d.tema }

// SetDuracion cambia la duración. Debe ser mayor que cero.
func (d *Documental) SetDuracion(minutos int) error {
	if minutos <= 0 {
		return invalido("duración", "debe ser mayor a 0 minutos")
	}
	d.duracionMin = minutos
	return nil
}

// SetTema cambia el tema. No acepta temas vacíos.
func (d *Documental) SetTema(tema string) error {
	tema = limpiar(tema)
	if tema == "" {
		return invalido("tema", "no puede estar vacío")
	}
	d.tema = tema
	return nil
}

// Tipo identifica el documental dentro de los listados.
func (d Documental) Tipo() string { return "Documental" }

// Ficha resume el documental en una línea.
func (d Documental) Ficha() string {
	return fmt.Sprintf("[%s] %s (%s, %d) · %d min · tema: %s",
		d.Tipo(), d.titulo, d.genero, d.anio, d.duracionMin, d.tema)
}

// Reproducir devuelve el mensaje de reproducción de un documental: avisa
// el tema antes de empezar.
func (d Documental) Reproducir() string {
	return fmt.Sprintf("▶ Reproduciendo el documental %q sobre %s (%d min)", d.titulo, d.tema, d.duracionMin)
}
