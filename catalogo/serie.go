package catalogo

import "fmt"

// Serie es un contenido dividido en temporadas y episodios. Igual que
// Pelicula, embebe datosBase y cumple la interfaz Contenido, pero se
// reproduce de otra forma (empieza por el primer episodio).
type Serie struct {
	datosBase
	temporadas int
	episodios  int // total de episodios de la serie
}

// NuevaSerie crea una serie validando sus datos. Una serie debe tener al
// menos una temporada y al menos tantos episodios como temporadas.
func NuevaSerie(titulo, genero string, anio, temporadas, episodios int) (*Serie, error) {
	base, err := nuevosDatosBase(titulo, genero, anio)
	if err != nil {
		return nil, err
	}
	s := &Serie{datosBase: base}
	if err := s.SetTemporadas(temporadas, episodios); err != nil {
		return nil, err
	}
	return s, nil
}

// Temporadas devuelve el número de temporadas.
func (s Serie) Temporadas() int { return s.temporadas }

// Episodios devuelve el total de episodios.
func (s Serie) Episodios() int { return s.episodios }

// SetTemporadas cambia temporadas y episodios a la vez. Se validan
// juntos porque dependen uno del otro: no puede haber más temporadas
// que episodios.
func (s *Serie) SetTemporadas(temporadas, episodios int) error {
	if temporadas < 1 {
		return fmt.Errorf("%w: la serie debe tener al menos 1 temporada", ErrDatoInvalido)
	}
	if episodios < temporadas {
		return fmt.Errorf("%w: cada temporada necesita al menos 1 episodio", ErrDatoInvalido)
	}
	s.temporadas = temporadas
	s.episodios = episodios
	return nil
}

// Tipo identifica la serie dentro de los listados.
func (s Serie) Tipo() string { return "Serie" }

// Ficha resume la serie en una línea.
func (s Serie) Ficha() string {
	return fmt.Sprintf("[%s] %s (%s, %d) · %d temporada(s), %d episodios",
		s.Tipo(), s.titulo, s.genero, s.anio, s.temporadas, s.episodios)
}

// Reproducir devuelve el mensaje de reproducción de una serie: empieza
// por el episodio 1 de la temporada 1.
func (s Serie) Reproducir() string {
	return fmt.Sprintf("▶ Reproduciendo la serie %q — T1:E1 (de %d episodios)", s.titulo, s.episodios)
}
