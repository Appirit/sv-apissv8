package main

import (
	"log"
	"os"
	"path/filepath"

	"gitlab.pyxdev.fr/noyau/go-libs/apissv8.git/pkg/apicr"
	"gitlab.pyxdev.fr/noyau/go-libs/apissv8.git/pkg/apissv8"
	"gitlab.pyxdev.fr/noyau/go-libs/ssvutils.git"
	"gitlab.pyxdev.fr/noyau/go-libs/testdata"
)

func main() {
	println("************************")
	println("*** TNR des méthodes ***")
	println("************************")

	os.Chdir(must(filepath.Abs(`../../../testdata`))) // tous les outils nécessaires sont dans ce dossier

	// activation des traces
	ssvutils.DicoSetGlobalFilepath(`tables\dicoFact4.json`)

	// logger : vidage et log
	loggerAgent := testdata.SimpleDebugApi{Path: "logs"}

	// chargement des API SSV V8 : pas de DLL
	err := apissv8.NewSsv(&apissv8.SsvOptions{NoLazyInit: true, LibPathname: "toto"}, &loggerAgent)
	if err != nil {
		log.Println("***********************************************************")
		log.Println(err)
	}

	// chargement des API SSV V8
	must1(apissv8.NewSsv(nil, &loggerAgent))
	defer apissv8.Finalize()

	bin := MustCr(apissv8.SSV_AllouerZoneMem(1024))
	copy(bin, []byte{1, 2, 3, 4})
	apissv8.SSV_LibererZoneMem(&bin[0])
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
