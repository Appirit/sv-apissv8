package main

import (
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/Appirit/sv-apissv9.git/pkg/apicr"
	"github.com/Appirit/sv-apissv9.git/pkg/apisrt3"
	"github.com/Appirit/sv-apissv9.git/pkg/apissv9"
	"github.com/Appirit/sv-apissv9.git/pkg/apists2"

	cryptolibcps "github.com/Appirit/sv-cryptolibcps.git"
	ssvutils "github.com/Appirit/sv-ssvutils.git"
	testdata "github.com/Appirit/sv-testdata"
)

func main() {
	println("****************************************")
	println("*** Démo autour des API Sesam-Vitale ***")
	println("****************************************")

	os.Chdir(must(filepath.Abs(`../../../testdata`))) // tous les outils nécessaires sont dans ce dossier

	// debuger : vidage et log
	debugDump := testdata.SimpleDebugApi{Path: "logs"}
	apissv9.SetLogger(&debugDump) // logger statique, indépendant de NewSsv

	// chargement des crypto qui ont déjà été initialisées par les API SSV
	options := cryptolibcps.CryptoOptions{}
	crypto := must(cryptolibcps.NewCrypto(&options, debugDump))
	defer crypto.Finalize()

	// chargement des API SSV V8
	must1(apissv9.NewSsv(nil))
	defer apissv9.Finalize()

	// chargement des API SSV V8
	must1(apists2.NewSts(nil))
	defer apists2.Finalize()

	var group60 *ssvutils.SvGroup
	ver := MustCr(apissv9.SSV_LireConfig())
	groups, _ := ssvutils.Unmarshal(ver)
	group60 = groups.GetGroup(60)

	// chargement des API SRT
	must1(apisrt3.NewSrt(nil))
	defer apisrt3.Finalize()

	// code PIN de la CPS par crypto
	slot := must(crypto.NewFromFirstTokenRessource())

	log.Printf("is pin=%t\n", slot.IsPinLogged())
	slot.Login([]byte("1234"))

	cps := MustCr(apissv9.SSV_LireCartePS(nil, []byte("1234")))
	groupsCps, _ := ssvutils.Unmarshal(cps)
	group1 := groupsCps.GetGroup(1)
	groups2 := groupsCps.GetGroups(2)
	group2 := groups2[len(groups2)-1]                                                                    // dernier
	groupsVitale := must(ssvutils.Unmarshal(MustCr(apissv9.SSV_LireDroitsVitale(nil, nil, "20120601")))) //	DateConsultation : Cette date est fixe et doit respecter le format suivant : 20120601
	group101 := groupsVitale.GetGroup(101)
	groupsBenefs := groupsVitale.GroupByDelimiter(104)
	iBenef := len(groupsBenefs) - 1
	group104 := groupsBenefs[iBenef][0]
	group105 := groupsBenefs[iBenef].GetGroup(105)   // les 105 du bénéf. sélectionné
	groups106 := groupsBenefs[iBenef].GetGroups(106) // les 106 du bénéf. sélectionné
	group106 := groups106[len(groups106)-1]          // dernier

	fse := ssvutils.SvGroupsList([]*ssvutils.SvGroup{
		// Groupe 1110 : Identification Facture
		ssvutils.NewGroup(1110, "000000001", "1", ssvutils.ToSvDate(time.Now()), byte(0), "", ""),
		// Groupe 1120 : Identification Professionnel de Santé
		ssvutils.NewGroup(1120,
			group2.GetBytes(9),
			group2.GetBytes(10),
			group1.GetBytes(6),
			group1.GetBytes(7),
			group2.GetBytes(13),
			group2.GetBytes(14),
			group2.GetBytes(15),
			group2.GetBytes(16),
			group2.GetBytes(17),
			group2.GetBytes(18),
			group2.GetBytes(19),
			"L",
			group1.GetBytes(3)[0:len(group1.GetBytes(3))-1],
			group1.GetBytes(4),
			"PR",
			"N",
			"ER"),
		// Groupe 1130 : Identification du bénéficiaire
		ssvutils.NewGroup(1130,
			group101.GetBytes(7),
			group101.GetBytes(8),
			group101.GetBytes(9),
			group104.GetBytes(12),
			group104.GetBytes(13),
			group104.GetBytes(14),
			group106.GetString(3)[0:1],
			group106.GetString(3)[1:],
			""),
		// Groupe 1140 : Identification Structure
		ssvutils.NewGroup(1140,
			group2.GetBytes(5),
			group2.GetBytes(6),
			group2.GetBytes(8),
		),
		// Groupe 1180 : Dispositif Médecin Traitant
		ssvutils.NewGroup(1180, "T", "O", "", "", "", "", "O"),
		// Groupe 1310 : Organisme AMO
		ssvutils.NewGroup(1310,
			group101.GetBytes(10),
			group101.GetBytes(11),
			group101.GetBytes(12),
			"349", "000"),
		// Groupe 1410 : Cadre de remboursement
		ssvutils.NewGroup(1410, "2", ""),
		// Groupe 1420 : Identification de pièce justificative pour l’AMO
		ssvutils.NewGroup(1420, "4", "", ""),
		// Groupe 1440 : Forçage niveau facture
		// ssvutils.NewGroup(1440, "", "", ""),
		// Groupe 1511 : Nature d’assurance Maladie
		ssvutils.NewGroup(1511, "", "N"),
		// Groupe 1610 : Prestation
		ssvutils.NewGroup(1610,
			"1",
			ssvutils.ToSvDate(time.Now()),
			"0",
			"C",
			"",
			"2300",
			"",
			"100",
			"1",
			"1",
			"2300",
			"2300",
			"70",
			"1610",
			"",
			"0",
		),
		// Groupe 1820 : Complément de prestation Exonération du Ticket Modérateur
		ssvutils.NewGroup(1820, "1", "0"),
		// Groupe 2020 : Base de remboursement
		ssvutils.NewGroup(2020, "1", "2300"),
		// Groupe 1910 : Total Facture
		ssvutils.NewGroup(1910, "1", "2300", "1610", "690", "", ""),
	})
	fseBin := fse.ToBinary()
	fse.PrintDebug()

	// spécial STS
	fseSts := ssvutils.SvGroupsList(append(append([]*ssvutils.SvGroup{
		group1, group2, group101 /*group102,*/, group104, group105,
	},
		fse...),
		group60,
		ssvutils.NewGroup(3500, "349"),
		ssvutils.NewGroup(3700, "1", "N"),
		ssvutils.NewGroup(3730, "350000"),
		ssvutils.NewGroup(3740, "1000", "0", "2300", "200", "500", "327", "200", "500", "327"),
	))
	// ######################################################
	fseStsBin := fseSts.ToBinary()
	MustCr(apists2.STS_Tarification('P', fseStsBin))

	// spécial SRT
	fseSrt := ssvutils.SvGroupsList(append(append([]*ssvutils.SvGroup{
		group1, group2, group101 /*group102,*/, group104, group105,
	},
		fse...),
		ssvutils.NewGroup(3500, "349"),
	))
	fseSrtBin := fseSrt.ToBinary()
	MustCr(apisrt3.SRT_ControleComplet(fseSrtBin))

	fseFrm := MustCr(apissv9.SSV_FormaterFactures('1', '3', 'T', fseBin))
	// os.WriteFile(`logs\SSV_FormaterFacturesOut.in`, bin, 0644)
	fseChif := MustCr(apissv9.SSV_ChiffrerFacture(fseFrm))
	fseVit := MustCr(apissv9.SSV_SignerFactureVitale(nil, fseChif))
	NologSituation := group2.GetBytes(1)[0]

	fseCpsBytes := MustCr(apissv9.SSV_SignerFactureCPS(nil, nil, NologSituation, fseVit))
	fseCps := must(ssvutils.Unmarshal(fseCpsBytes))
	fseCps.PrintDebug()
	os.WriteFile("SSV_SignerFactureCPS.in", fseCpsBytes, 0644)

	println("Fin facturation")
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

// must retourne la première valeur si le cr!=0 (code retour), sinon elle termine le programme.
func MustCr[T any](val T, cr apicr.SsvCR) T {
	if cr != 0 {
		log.Println("***********************************************************")
		log.Fatal(apicr.ToError(cr).Error())
	}
	return val
}
