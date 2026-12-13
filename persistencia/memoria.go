package persistencia

// Memoria implementa Almacen guardando los datos en una variable, sin
// tocar el disco. La usan las pruebas automáticas: como la Plataforma
// recibe un Almacen (la interfaz), en las pruebas se le pasa una Memoria
// y en el programa real un ArchivoJSON, sin cambiar la Plataforma.
type Memoria struct {
	datos   *Instantanea // nil = nunca se guardó nada
	guardas int          // cuántas veces se llamó a Guardar
}

// Comprobación en tiempo de compilación de que cumple la interfaz.
var _ Almacen = (*Memoria)(nil)

// NuevaMemoria crea un almacén en memoria vacío.
func NuevaMemoria() *Memoria { return &Memoria{} }

// Guardar reemplaza los datos guardados.
func (m *Memoria) Guardar(inst Instantanea) error {
	inst.Version = VersionFormato
	m.datos = &inst
	m.guardas++
	return nil
}

// Cargar devuelve lo último guardado, o ErrSinDatos si no hay nada.
func (m *Memoria) Cargar() (Instantanea, error) {
	if m.datos == nil {
		return Instantanea{}, ErrSinDatos
	}
	return *m.datos, nil
}

// Guardas devuelve cuántas veces se llamó a Guardar. Las pruebas lo usan
// para comprobar que el menú guarda al salir.
func (m *Memoria) Guardas() int { return m.guardas }
