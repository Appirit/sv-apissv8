package main

import (
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/Appirit/sv-apissv9.git/pkg/apicr"
	"github.com/Appirit/sv-apissv9.git/pkg/apissv9"
	ssvutils "github.com/Appirit/sv-ssvutils.git"
	testdata "github.com/Appirit/sv-testdata"
)

func main() {
	println("******************************************")
	println("*** ADRi avec CPS, Vitale et assertion ***")
	println("******************************************")

	os.Chdir(must(filepath.Abs(`../../../testdata`))) // tous les outils nécessaires sont dans ce dossier

	// debuger : vidage et log
	loggerAgent := testdata.SimpleDebugApi{Path: "logs"}
	apissv9.SetLogger(&loggerAgent) // logger statique, indépendant de NewSsv

	traceEnd := loggerAgent.Trace("example", "main", "Début", nil)

	// chargement des API SSV V8
	if runtime.GOOS == "windows" {
		must1(apissv9.NewSsv(nil))
	} else {
		must1(apissv9.NewSsv(&apissv9.SsvOptions{SesamIniFilename: "./sesamx.ini", NoLazyInit: true}))
	}
	defer apissv9.Finalize()
	traceEnd("instancié", nil)

	// lire config
	ver := MustCr(apissv9.SSV_LireConfig())
	groups := must(ssvutils.Unmarshal(ver))
	groups.PrintDebug()

	// CPS
	cps := MustCr(apissv9.SSV_LireCartePS(nil /*lecteur auto*/, []byte("1234")))
	groupsCps := must(ssvutils.Unmarshal(cps))
	groupsCps.PrintDebug()

	// Vitale
	vitale := MustCr(apissv9.SSV_LireDroitsVitale(nil, []byte("1234"), "20120601"))
	groupsVitale := must(ssvutils.Unmarshal(vitale))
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
