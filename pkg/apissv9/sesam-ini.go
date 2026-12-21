package apissv9

import (
	"bytes"
	"fmt"
	"os"
	"runtime"
)

// baliseLocal désigne le dossier courant dans le sesam.ini, ex. RepertoireTable=<local>\data
const baliseLocal = "<local>"

// localiserSesamIni remplace, dans le fichier, baliseLocal par le chemin absolu du dossier courant.
// Le fichier n'est réécrit que s'il contient la balise.
// Un fichier illisible n'est pas une erreur ici : la librairie retourne son propre code (ex. 0xD680).
func localiserSesamIni(filename string) error {
	// pas de lecture du fichier par une librairie pendant sa réécriture
	verrou.Lock()
	defer verrou.Unlock()

	content, err := os.ReadFile(filename)
	if err != nil || !bytes.Contains(content, []byte(baliseLocal)) {
		return nil
	}
	dossier, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("sesam.ini : dossier courant inconnu : %w", err)
	}
	local, err := encoderChemin(dossier)
	if err != nil {
		return err
	}
	content = bytes.ReplaceAll(content, []byte(baliseLocal), local)
	if err := os.WriteFile(filename, content, 0o644); err != nil {
		return fmt.Errorf("sesam.ini : remplacement de %s impossible : %w", baliseLocal, err)
	}
	return nil
}

// encoderChemin encode un chemin pour le sesam.ini : sous Windows, les librairies le lisent
// en ANSI (Windows-1252) et non en UTF-8 ; ailleurs, il est inchangé.
func encoderChemin(chemin string) ([]byte, error) {
	if runtime.GOOS != "windows" {
		return []byte(chemin), nil
	}
	ansi := make([]byte, 0, len(chemin))
	for _, r := range chemin {
		// Windows-1252 et Unicode coïncident hors de 0x80-0x9F
		if r > 0xFF || (r >= 0x80 && r < 0xA0) {
			return nil, fmt.Errorf("sesam.ini : caractère %q non supporté dans le dossier %s", r, chemin)
		}
		ansi = append(ansi, byte(r))
	}
	return ansi, nil
}
