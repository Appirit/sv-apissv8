package main

import (
	"log"
	"os"
	"path/filepath"
	"time"

	"gitlab.pyxdev.fr/noyau/go-libs/apissv8.git/pkg/apicr"
	"gitlab.pyxdev.fr/noyau/go-libs/apissv8.git/pkg/apissv8"
	"gitlab.pyxdev.fr/noyau/go-libs/ssvutils.git"
	"gitlab.pyxdev.fr/noyau/go-libs/testdata"
)

func main() {
	println("****************************************")
	println("*** Démo autour des API Sesam-Vitale ***")
	println("****************************************")

	os.Chdir(must(filepath.Abs(`../../../testdata`))) // tous les outils nécessaires sont dans ce dossier

	// activation des traces
	ssvutils.DicoSetGlobalFilepath(`tables\dicoFact4.json`)

	// logger : vidage et log
	loggerAgent := testdata.SimpleDebugApi{Path: "logs"}

	// chargement des API SSV V8
	must1(apissv8.NewSsv(nil, &loggerAgent))
	defer apissv8.Finalize()

	groupsCps, cr := BinaryToGroupList(apissv8.SSV_LireCartePS(nil, "1234"))
	if cr == 0 {
		// group1 := groupsCps.GetGroup(1)
		groups2 := groupsCps.GetGroups(2)
		group2 := groups2[len(groups2)-1] // dernier

		// une FSE en sortie de signature
		fseSigneeBytes, _ := os.ReadFile("SSV_SignerFactureCPS.in")
		fseSignee, _ := ssvutils.Unmarshal(fseSigneeBytes)
		group150 := fseSignee.GetGroup(150)

		// constituer la zone en entrée :
		lotGroup := ssvutils.SvGroupsList([]*ssvutils.SvGroup{
			// Le groupe 7 identifie le PS signataire du lot de FSE. Ce bloc est composé de
			// 2 champs de données détaillés ci-après.
			ssvutils.NewGroup(7, group2.GetBytes(9), group2.GetBytes(10)),
			// 2. Le groupe 8 fournit toutes les caractéristiques du lot à constituer. Ce bloc
			// contient 10 champs de données détaillés ci-après.
			ssvutils.NewGroup(8, "TESTCNDA1418", group2.GetBytes(9), group2.GetBytes(10), group2.GetBytes(8), group2.GetBytes(1),
				"TP", "00000"+group2.GetString(9)+group2.GetString(10), ssvutils.ToSvDate(time.Now()), "001", "1"),
			// 3. Le groupe 6 indique les critères de regroupement en lot communs à toutes les
			// Feuilles de Soins Electroniques à traiter.
			ssvutils.NewGroup(6, group150.GetBytes(1)),
			// 4. Le groupe 9 contient toutes les Feuilles de Soins Electroniques qui ont les
			// mêmes critères de regroupement que ceux indiqués dans le groupe 6
			ssvutils.NewGroup(9, group150.GetBytes(2)),
		})
		lotGroup.PrintDebug()
		bin := lotGroup.ToBinary()
		os.WriteFile("SSV_FormaterLot.in", bin, 0644)
		lotFormate, cr2 := apissv8.SSV_FormaterLot(bin)
		cr = cr2
		os.WriteFile("SSV_FormaterLotOut.in", lotFormate, 0644)
	}
	if cr != 0 {
		log.Print(apicr.ToError(cr).Error())
		return
	} else {
		println("Fin facturation")
	}
}

// Transforme un binaire en un SvGroupSet et traite le Code Retour
// retourne un CR à 0 si Ok (0xffff sur un pb de décodage improbable)
func BinaryToGroupList(source []byte, cr apicr.SsvCR) (*ssvutils.SvGroupsList, apicr.SsvCR) {
	if cr == 0 {
		group, err := ssvutils.Unmarshal(source)
		if err != nil {
			cr = 0xffff
		} else {
			return group, cr
		}
	}
	return nil, cr
}

// must retourne la première valeur si l'erreur est nil, sinon elle termine le programme.
func must[T any](val T, err error) T {
	if err != nil {
		log.Println("***********************************************************")
		log.Fatal(err)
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
