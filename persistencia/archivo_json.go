package persistencia

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// ArchivoJSON implementa Almacen guardando los datos en un archivo JSON.
type ArchivoJSON struct {
	ruta string
}

// Comprobación en tiempo de compilación de que cumple la interfaz.
var _ Almacen = (*ArchivoJSON)(nil)

// NuevoArchivoJSON crea un almacén que usa el archivo indicado. No crea
// el archivo todavía: eso pasa en el primer Guardar.
func NuevoArchivoJSON(ruta string) (*ArchivoJSON, error) {
	if ruta == "" {
		return nil, errors.New("la ruta del archivo de datos está vacía")
	}
	return &ArchivoJSON{ruta: ruta}, nil
}

// Ruta devuelve la ruta del archivo.
func (a *ArchivoJSON) Ruta() string { return a.ruta }

// Guardar escribe la instantánea en el archivo.
//
// Se escribe primero en un archivo temporal y después se renombra. Si el
// programa se corta a mitad de la escritura, el archivo bueno anterior
// sigue intacto; renombrar es una operación que ocurre completa o no
// ocurre. Así nunca queda un archivo a medio escribir.
func (a *ArchivoJSON) Guardar(inst Instantanea) error {
	inst.Version = VersionFormato
	datos, err := json.MarshalIndent(inst, "", "  ")
	if err != nil {
		return fmt.Errorf("no se pudo convertir los datos a JSON: %w", err)
	}

	temporal := a.ruta + ".tmp"
	if err := os.WriteFile(temporal, datos, 0o600); err != nil {
		return fmt.Errorf("no se pudo escribir %s: %w", filepath.Base(temporal), err)
	}
	if err := os.Rename(temporal, a.ruta); err != nil {
		errRenombrar := fmt.Errorf("no se pudo reemplazar %s: %w", filepath.Base(a.ruta), err)
		// Si el renombrado falla, se borra el temporal para no dejar basura.
		// Si también falla el borrado, se informan los dos errores juntos
		// con errors.Join en lugar de ignorar el segundo.
		if errBorrar := os.Remove(temporal); errBorrar != nil {
			return errors.Join(errRenombrar, errBorrar)
		}
		return errRenombrar
	}
	return nil
}

// Cargar lee el archivo y devuelve su contenido.
//
// Distingue tres situaciones, porque cada una se maneja distinto:
//   - el archivo no existe     → ErrSinDatos (normal la primera vez)
//   - existe pero está dañado  → ErrArchivoInvalido (hay que avisar)
//   - otro problema del disco  → el error original con contexto
func (a *ArchivoJSON) Cargar() (Instantanea, error) {
	datos, err := os.ReadFile(a.ruta)
	if errors.Is(err, fs.ErrNotExist) {
		return Instantanea{}, ErrSinDatos
	}
	if err != nil {
		return Instantanea{}, fmt.Errorf("no se pudo leer %s: %w", filepath.Base(a.ruta), err)
	}

	var inst Instantanea
	if err := json.Unmarshal(datos, &inst); err != nil {
		// Se envuelven los dos errores (%w dos veces, Go 1.20+): errors.Is
		// reconoce ErrArchivoInvalido y el mensaje conserva el detalle
		// técnico (en qué posición está el error de JSON).
		return Instantanea{}, fmt.Errorf("%w (%s): %w", ErrArchivoInvalido, filepath.Base(a.ruta), err)
	}
	if inst.Version != VersionFormato {
		return Instantanea{}, fmt.Errorf("%w: versión %d, se esperaba %d",
			ErrArchivoInvalido, inst.Version, VersionFormato)
	}
	return inst, nil
}
