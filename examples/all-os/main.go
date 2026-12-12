package main

import (
	"log"
	"os"
	"path/filepath"
	"runtime"

	"gitlab.pyxdev.fr/noyau/go-libs/apissv8.git/pkg/apissv8"
	"gitlab.pyxdev.fr/noyau/go-libs/ssvutils.git"
)

func main() {
	println("****************************************")
	println("*** Démo autour des API Sesam-Vitale ***")
	println("****************************************")

	os.Chdir(must(filepath.Abs(`../../../testdata`))) // tous les outils nécessaires sont dans ce dossier

	if runtime.GOOS == "windows" {
		must1(apissv8.NewSsv(nil, nil))
	} else {
		must1(apissv8.NewSsv(&apissv8.SsvOptions{SesamIniFilename: "./sesamx.ini", NoLazyInit: true}, nil))
	}

	defer apissv8.Finalize()

	// lire config
	ver, cr := apissv8.SSV_LireConfig()
	if cr != 0 {
		log.Println("***********************************************************")
		log.Println(apissv8.LastError())
		// log.Fatal()
	}
	groups, _ := ssvutils.Unmarshal(ver)
	groups.PrintDebug()

}

// must retourne la première valeur si l'erreur est nil, sinon elle termine le programme.
func must[T any](val T, err error) T {
	if err != nil {
		log.Println("***********************************************************")
		log.Fatal(err)
	}
	return val
}

// retourne un SvBlocset (ensemble de blocs) depuis un fichier (carte virtuelle)
func UnmarshalFromBinaryFile(filepath string) (*ssvutils.SvGroupsList, error) {
	// On lit le fichier
	data := must(os.ReadFile(filepath))

	// On appelle la methode de base
	return ssvutils.Unmarshal(data)
}

// must retourne la première valeur si l'erreur est nil, sinon elle termine le programme.
func must1(err error) {
	if err != nil {
		log.Println("***********************************************************")
		log.Fatal(err)
	}
}
