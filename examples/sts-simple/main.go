package main

import (
	"log"
	"os"
	"path/filepath"
	"runtime"

	"gitlab.pyxdev.fr/noyau/go-libs/apissv8.git/pkg/apicr"
	"gitlab.pyxdev.fr/noyau/go-libs/apissv8.git/pkg/apissv8"
	"gitlab.pyxdev.fr/noyau/go-libs/apissv8.git/pkg/apists2"
	"gitlab.pyxdev.fr/noyau/go-libs/ssvutils.git"
	"gitlab.pyxdev.fr/noyau/go-libs/testdata"
)

func main() {
	println("********************************")
	println("*** appel simple des API STS ***")
	println("********************************")

	os.Chdir(must(filepath.Abs(`../../../testdata`))) // tous les outils nécessaires sont dans ce dossier

	// activation des traces
	ssvutils.DicoSetGlobalFilepath(`tables\dicoFact4.json`)
	// debuger : vidage et log
	loggerAgent := testdata.SimpleDebugApi{Path: "logs"}

	// chargement des API STS
	if runtime.GOOS == "windows" {
		must1(apists2.NewSts(nil, &loggerAgent))
	} else {
		must1(apists2.NewSts(&apissv8.SsvOptions{SesamIniFilename: "./sesamx.ini", NoLazyInit: true}, &loggerAgent))
	}
	defer apists2.Finalize()

	versionBin := MustCr(apists2.STS_LireVersion())
	version, _ := ssvutils.Unmarshal(versionBin)
	version.PrintDebug()

	b := MustCr(apists2.STS_Tarification('P', must(os.ReadFile(`C:\Pyxistem\Atelier\Pyxvital-C\sts.in`))))
	groupsCps, _ := ssvutils.Unmarshal(b)
	groupsCps.PrintDebug()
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
