package reproduccion

import (
	"sort"

	"github.com/pinky96/sistema-streaming/catalogo"
)

// Puntaje es el resultado de un contenido en el ranking: el promedio de
// estrellas y cuántas personas lo calificaron.
type Puntaje struct {
	Contenido catalogo.Contenido
	Promedio  float64
	Votos     int
}

// Ranking junta las calificaciones de todos los reproductores y devuelve
// los contenidos ordenados del mejor al peor calificado.
//
// Cómo funciona (dos pasos):
//  1. Acumular: un map con el título como clave suma las estrellas y
//     cuenta los votos de cada contenido. Se usa un map porque el mismo
//     contenido aparece en varios usuarios y hay que sumar en el mismo
//     lugar cada vez.
//  2. Ordenar: el map no tiene orden, así que se pasa a un slice y se
//     ordena por promedio (mayor primero); si empatan, gana el que tiene
//     más votos, y si siguen empatados, el orden alfabético.
func Ranking(reproductores []*Reproductor) []Puntaje {
	type acumulado struct {
		contenido catalogo.Contenido
		suma      int
		votos     int
	}
	totales := make(map[string]*acumulado)

	// Paso 1: acumular.
	for _, r := range reproductores {
		if r == nil {
			continue
		}
		for k, cal := range r.calificaciones {
			a, existe := totales[k]
			if !existe {
				a = &acumulado{contenido: cal.Contenido}
				totales[k] = a
			}
			a.suma += cal.Estrellas
			a.votos++
		}
	}

	// Paso 2: pasar a slice y ordenar.
	ranking := make([]Puntaje, 0, len(totales))
	for _, a := range totales {
		ranking = append(ranking, Puntaje{
			Contenido: a.contenido,
			Promedio:  float64(a.suma) / float64(a.votos),
			Votos:     a.votos,
		})
	}
	sort.Slice(ranking, func(i, j int) bool {
		if ranking[i].Promedio != ranking[j].Promedio {
			return ranking[i].Promedio > ranking[j].Promedio
		}
		if ranking[i].Votos != ranking[j].Votos {
			return ranking[i].Votos > ranking[j].Votos
		}
		return ranking[i].Contenido.Titulo() < ranking[j].Contenido.Titulo()
	})
	return ranking
}
