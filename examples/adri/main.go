package main

import (
	"log"
	"os"
	"path/filepath"
	"runtime"

	"gitlab.pyxdev.fr/noyau/go-libs/apissv8.git/pkg/apicr"
	"gitlab.pyxdev.fr/noyau/go-libs/apissv8.git/pkg/apissv8"
	"gitlab.pyxdev.fr/noyau/go-libs/ssvutils.git"
	"gitlab.pyxdev.fr/noyau/go-libs/testdata"
)

func main() {
	println("******************************************")
	println("*** ADRi avec CPS, Vitale et assertion ***")
	println("******************************************")

	os.Chdir(must(filepath.Abs(`../../../testdata`))) // tous les outils nécessaires sont dans ce dossier

	// activation des traces
	ssvutils.DicoSetGlobalFilepath(`tables\dicoFact4.json`)
	// debuger : vidage et log
	loggerAgent := testdata.SimpleDebugApi{Path: "logs"}

	loggerAgent.TraceStart("example", "main", "Début", nil)

	// chargement des API SSV V8
	if runtime.GOOS == "windows" {
		must1(apissv8.NewSsv(nil, &loggerAgent))
	} else {
		must1(apissv8.NewSsv(&apissv8.SsvOptions{SesamIniFilename: "./sesamx.ini", NoLazyInit: true}, &loggerAgent))
	}
	defer apissv8.Finalize()
	loggerAgent.TraceEnd("example", "main", "instancié", nil, "", nil)

	// lire config
	ver := MustCr(apissv8.SSV_LireConfig())
	groups := must(ssvutils.Unmarshal(ver))
	groups.PrintDebug()

	// CPS
	cps := MustCr(apissv8.SSV_LireCartePS(nil /*lecteur auto*/, "1234"))
	groupsCps := must(ssvutils.Unmarshal(cps))
	groupsCps.PrintDebug()

	// Vitale
	vitale := MustCr(apissv8.SSV_LireDroitsVitale(nil, "1234", "20120601"))
	groupsVitale := must(ssvutils.Unmarshal(vitale))
	groupsVitale.PrintDebug()
	loggerAgent.TraceEnd("example", "main", "final", nil, "", nil)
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
