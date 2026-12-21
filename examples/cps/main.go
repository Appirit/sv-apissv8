package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/Appirit/sv-apissv9.git/pkg/apicr"
	"github.com/Appirit/sv-apissv9.git/pkg/apissv9"
	ssvutils "github.com/Appirit/sv-ssvutils.git"
	testdata "github.com/Appirit/sv-testdata"
	"golang.org/x/term"
)

func main() {
	println("****************************************")
	println("*** Démo autour des API Sesam-Vitale ***")
	println("****************************************")

	os.Chdir(must(filepath.Abs(`../../../testdata`))) // tous les outils nécessaires sont dans ce dossier

	// var data *ssvutils.SvGroupsList
	// data = must(UnmarshalFromBinaryFile(`C:\Pyxistem\Atelier\Pyxvital-C\before.in`))
	// data.PrintDebug()
	// data = must(UnmarshalFromBinaryFile(`C:\Pyxistem\Atelier\Pyxvital-C\after.in`))
	// data.PrintDebug()
	// data = must(UnmarshalFromBinaryFile(`C:\Pyxistem\Atelier\Pyxvital-C\afterIdb.in`))
	// data.PrintDebug()
	// return
	// debuger : vidage et log
	loggerAgent := testdata.SimpleDebugApi{Path: "logs"}
	apissv9.SetLogger(&loggerAgent) // logger statique, indépendant de NewSsv

	traceEnd := loggerAgent.Trace("example", "main", "Début", nil)
	// chargement des API SSV V8
	must1(apissv9.NewSsv(nil))
	defer apissv9.Finalize()
	traceEnd("instancié", nil)

	// lire config
	ver := MustCr(apissv9.SSV_LireConfig())
	groups, _ := ssvutils.Unmarshal(ver)
	groups.PrintDebug()

	// saisie du code porteur CPS (masquée), effacé de la mémoire en fin de programme
	codePorteur := []byte("1234")
	defer clear(codePorteur)

	// CPS
	cps := MustCr(apissv9.SSV_LireCartePS(nil, codePorteur))
	os.WriteFile("cps.in", cps, 0644)

	groupsCps, _ := ssvutils.Unmarshal(cps)
	groupsCps.PrintDebug()

	// Vitale
	vitale := MustCr(apissv9.SSV_LireDroitsVitale(nil, codePorteur, "20120601"))
	groupsVitale, _ := ssvutils.Unmarshal(vitale)
	groupsVitale.PrintDebug()
	traceEnd("final", nil)
}

// must retourne la première valeur si l'erreur est nil, sinon elle termine le programme.
func must[T any](val T, err error) T {
	if err != nil {
		log.Println("***********************************************************")
		log.Fatal(err)
	}
	return val
}

// SaisirCodePorteur demande le code porteur de la CPS sur la console, sans l'afficher.
// Le code est retourné en []byte pour pouvoir être effacé après usage.
func SaisirCodePorteur() ([]byte, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return nil, fmt.Errorf("saisie du code porteur impossible : l'entrée standard n'est pas un terminal")
	}
	fmt.Print("Code porteur CPS : ")
	code, err := term.ReadPassword(fd)
	fmt.Println()
	if err != nil {
		return nil, fmt.Errorf("saisie du code porteur : %w", err)
	}
	if len(code) != 4 {
		clear(code)
		return nil, fmt.Errorf("code porteur invalide : 4 caractères attendus")
	}
	return code, nil
}

// retourne un SvBlocset (ensemble de blocs) depuis un fichier (carte virtuelle)
func UnmarshalFromBinaryFile(filepath string) (*ssvutils.SvGroupsList, error) {
	// On lit le fichier
	data := must(os.ReadFile(filepath))

	// On appelle la methode de base
	return ssvutils.Unmarshal(data)
}

// must retourne la première valeur si le cr!=0 (code retour), sinon elle termine le programme.
func MustCr[T any](val T, cr apicr.SsvCR) T {
	if cr != 0 {
		log.Println("***********************************************************")
		log.Fatal(apicr.ToError(cr).Error())
	}
	return val
}

// must retourne la première valeur si l'erreur est nil, sinon elle termine le programme.
func must1(err error) {
	if err != nil {
		log.Println("***********************************************************")
		log.Fatal(err)
	}
}
