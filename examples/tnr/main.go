package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/Appirit/sv-apissv9.git/pkg/apicr"
	"github.com/Appirit/sv-apissv9.git/pkg/apissv9"
	testdata "github.com/Appirit/sv-testdata"
)

func main() {
	println("************************")
	println("*** TNR des méthodes ***")
	println("************************")

	// chargement des API SSV V8 : pas de DLL (dossier courant sans "lib")
	err := apissv9.NewSsv(&apissv9.SsvOptions{NoLazyInit: true})
	if err != nil {
		log.Println("***********************************************************")
		log.Println(err)
	}

	os.Chdir(must(filepath.Abs(`../../../testdata`))) // tous les outils nécessaires sont dans ce dossier

	// logger : vidage et log
	loggerAgent := testdata.SimpleDebugApi{Path: "logs"}
	apissv9.SetLogger(&loggerAgent) // logger statique, indépendant de NewSsv

	// chargement des API SSV V8
	must1(apissv9.NewSsv(nil))
	defer apissv9.Finalize()

	bin := MustCr(apissv9.SSV_AllouerZoneMem(1024))
	copy(bin, []byte{1, 2, 3, 4})
	apissv9.SSV_LibererZoneMem(&bin[0])
	// version := must(ssvutils.Unmarshal(versionBin))
	// version.PrintDebug()
	log.Println("---fin---")
}

// must retourne la première valeur si l'erreur est nil, sinon elle termine le programme.
func must[T any](val T, err error) T {
	if err != nil {
		log.Println("***********************************************************")
		log.Fatal(err)
	}
	return val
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
