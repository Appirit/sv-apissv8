package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/Appirit/sv-apissv9.git/pkg/apicr"
	"github.com/Appirit/sv-apissv9.git/pkg/apissv9"
	"github.com/Appirit/sv-apissv9.git/pkg/mica4"
	testdata "github.com/Appirit/sv-testdata"
)

func main() {
	println("************************")
	println("*** Démo autour Mica4 ***")
	println("************************")

	os.Chdir(must(filepath.Abs(`../../../testdata`))) // tous les outils nécessaires sont dans ce dossier

	// debuger : vidage et log
	loggerAgent := testdata.SimpleDebugApi{Path: "logs"}
	apissv9.SetLogger(&loggerAgent) // logger statique, indépendant de NewSsv

	// chargement des API SSV
	must1(mica4.NewMica(&apissv9.SsvOptions{SesamIniFilename: apissv9.SentinelNone /*param null à l'init*/, NoLazyInit: true}))
	defer mica4.Finalize()

	version := MustCr(mica4.MICA_LireVersion())
	log.Println("Mica version : " + version)

	// ctx.MICA_ControlePresenceCarteVitale2("SCM Microsystems Inc. SCR35xx v2.0 USB SC Reader 0", "")
	nserie, etat, cr := mica4.MICA_ControlePresenceCarteVitale("", "00000000000467131755")
	if cr == 0 {
		log.Printf("N/S vitale : %s, etat: %s", nserie, mica4.EtatCarteText[mica4.VitaleEtatCarte(etat)])
	} else {
		log.Print(apicr.ToError(cr).Error())
		return
	}

	nserie, etat, cr = mica4.MICA_ControlePresenceCarteVitale("SCM Microsystems Inc. SCR35xx v2.0 USB SC Reader 0", "")
	if cr == 0 {
		log.Printf("N/S vitale : %s, etat: %s", nserie, mica4.EtatCarteText[mica4.VitaleEtatCarte(etat)])
	} else {
		log.Print(apicr.ToError(cr).Error())
		return
	}

	signature, infoCarte, cr := mica4.MICA_SignatureVitale("", mica4.IdSig_AMO, []byte("youpi tralala"))

	if cr == 0 {
		log.Printf("typeCarte: %d", infoCarte.TypeCarte)
		log.Printf("natureCarte: %c", infoCarte.NatureCarte)
		log.Printf("ATR: %v", infoCarte.Atr)
		log.Printf("longueurAtr: %d", infoCarte.LongueurAtr)
		log.Printf("numSerie: %s", infoCarte.NumSerie)
		log.Printf("numEncarteur: %d", infoCarte.NumEncarteur)
		log.Printf("cleMereV2: %s", infoCarte.CleMereV2)
		log.Printf("signature: %v", signature)
	}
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
