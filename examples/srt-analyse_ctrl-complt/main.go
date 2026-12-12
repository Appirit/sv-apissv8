package main

import (
	"log"
	"os"
	"path/filepath"
	"runtime"

	"gitlab.pyxdev.fr/noyau/go-libs/apissv8.git/pkg/apicr"
	"gitlab.pyxdev.fr/noyau/go-libs/apissv8.git/pkg/apisrt3"
	"gitlab.pyxdev.fr/noyau/go-libs/apissv8.git/pkg/apissv8"
	"gitlab.pyxdev.fr/noyau/go-libs/ssvutils.git"
	"gitlab.pyxdev.fr/noyau/go-libs/testdata"
)

func main() {
	println("********************************")
	println("*** Analyse Controle Complet ***")
	println("********************************")

	os.Chdir(must(filepath.Abs(`../../../testdata`))) // tous les outils nécessaires sont dans ce dossier

	// activation des traces
	ssvutils.DicoSetGlobalFilepath(`tables\dicoFact4.json`)
	// debuger : vidage et log
	loggerAgent := testdata.SimpleDebugApi{Path: "logs"}

	// chargement des API SRT
	if runtime.GOOS == "windows" {
		must1(apisrt3.NewSrt(nil, &loggerAgent))
	} else {
		must1(apisrt3.NewSrt(&apissv8.SsvOptions{SesamIniFilename: "./sesamx.ini", NoLazyInit: true}, &loggerAgent))
	}
	defer apisrt3.Finalize()

	versionBin := MustCr(apisrt3.SRT_LireVersion())
	version := must(ssvutils.Unmarshal(versionBin))
	version.PrintDebug()

	ccam1 := "LBLD015"
	g3100 := ssvutils.SvGroupsList([]*ssvutils.SvGroup{ssvutils.NewGroup(3100, ccam1)})
	resBin := MustCr(apisrt3.SRT_ConsulterDonnee("CCAM-1", "20241212", g3100.ToBinary()))
	c1 := must(ssvutils.Unmarshal(resBin))
	c1.PrintDebug()

	ccam2 := "GBBA002"
	g3100 = ssvutils.SvGroupsList([]*ssvutils.SvGroup{ssvutils.NewGroup(3100, ccam2)})
	resBin = MustCr(apisrt3.SRT_ConsulterDonnee("CCAM-1", "20241212", g3100.ToBinary()))
	c1 = must(ssvutils.Unmarshal(resBin))
	c1.PrintDebug()

	ccam3 := "HBLD012"
	g3100 = ssvutils.SvGroupsList([]*ssvutils.SvGroup{ssvutils.NewGroup(3100, ccam3)})
	resBin = MustCr(apisrt3.SRT_ConsulterDonnee("CCAM-1", "20241212", g3100.ToBinary()))
	c1 = must(ssvutils.Unmarshal(resBin))
	c1.PrintDebug()

	log.Println("------------------------------------------------------------------")
	ctrcplIn := ssvutils.SvGroupsList(
		[]*ssvutils.SvGroup{
			// Groupe 1110 : Identification de la Facture
			ssvutils.NewGroup(1110,
				"000000125",    // N° de Facture
				"1",            // Nature d'opération
				"202410230000", // Date d'élaboration de la Facture
				"",             // Non utilisé
				"",             // N° de Facture rectifiée
				"",             // Date élaboration de la Facture rectifiée
			),
			// Groupe 1120 : Identification du Professionnel de Santé
			ssvutils.NewGroup(1120,
				"00102023",           // N° d’identification de facturation du PS titulaire
				"9",                  // Clé du n° d'identification de facturation du PS titulaire
				"SPECIALISTE0052023", // Nom du PS titulaire
				"ROBERT",             // Prénom du PS titulaire
				"1",                  // Code conventionnel
				"19",                 // Code spécialité
				"24",                 // Code zone tarifaire
				"01",                 // Code zone IK
				"0",                  // Code agrément 1
				"0",                  // Code agrément 2
				"0",                  // Code agrément 3
				"L",                  // Condition d'exercice
				"9970052023",         // N° RPPS du PS
				"4",                  // Clé du n° RPPS du PS
				"PR",                 // Famille du PS 2 2 CA O
				"N",                  // Top centre de santé 1 1 CA O
				"ER",                 // Code Norme d’échange 2 2 CA O
			),
			// Groupe 1130 : Identification du bénéficiaire
			ssvutils.NewGroup(1130,
				"A",             // Type d'identification bénéficiaire
				"1750163220748", // N° national d'immatriculation : NIR
				"46",            // Clé du NIR
				"197501010000",  // Date de naissance du bénéficiaire
				"1",             // Rang de naissance
				"00",            // Qualité
				"0",             // Code ALD
				"0000",          // Code situation
				"",              // Code de présentation du carnet médical (non utilisé dans cette version)
			),
			// Groupe 1140 : Identification de la structure
			ssvutils.NewGroup(1140,
				"4",                            // Type d'identification structure
				"99700520234003",               // N° d’identification structure
				"CABINET M SPECIALISTE0052023", // Clé du n° d’identification structure
			),
			// Groupe 1180 : Groupe Identification Médecin Traitant
			ssvutils.NewGroup(1180,
				"", // Indicateur du Parcours de Soins
				"", // Top médecin traitant
				"", // N° d’identification du médecin ayant orienté
				"", // Clé du n° d’identification du médecin ayant orienté
				"", // Nom du médecin ayant orienté
				"", // Prénom du médecin ayant orienté
				"", // Option de coordination
			),
			// Groupe 1212 : Prescription dentiste
			ssvutils.NewGroup(1212,
				"202410230000", // Date début (dentaire)
			),
			// Groupe 1310 : Organisme d’Assurance Maladie Obligatoire
			ssvutils.NewGroup(1310,
				"01",   // Code régime
				"349",  // Caisse gestionnaire
				"9881", // Centre gestionnaire
				"349",  // Code organisme destinataire
				"000",  // Code centre informatique
			),
			// Groupe 1410 : Cadre de remboursement
			ssvutils.NewGroup(1410,
				"1", // Cadre de remboursement
				"",  // Décision avance de frais
			),
			// Groupe 1420 : Pièce justificative pour l’AMO
			ssvutils.NewGroup(1420,
				"0", // Nature de la pièce justificative pour l’AMO
				"",  // Date de validité de la pièce justificative pour l’AMO
				"",  // Origine de la pièce justificative pour l’AMO
			),
			// Groupe 1440 : Forçage niveau Facture
			ssvutils.NewGroup(1440,
				"", // Indicateur de forçage AMO niveau facture
				"", // Indicateur de forçage AMC niveau facture
				"", // N° version du référentiel électronique SRT
			),
			// Groupe 1511 : Nature d'assurance Maladie
			ssvutils.NewGroup(1511,
				"",  // Date d’accident de droit commun
				"N", // Indicateur Régime Alsace - Moselle
			),
			// Groupe 1610 : Prestation
			ssvutils.NewGroup(1610,
				"1",            // N° de la prestation
				"202410230000", // Date d'exécution
				"0",            // Lieu d'exécution
				"IMP",          // Code prestation
				"",             // Code complément prestation
				"50000",        // Montant des honoraires (dépassement compris)
				"N",            // Qualificatif de la dépense
				"100",          // Coefficient
				"1",            // Quantité
				"1",            // Dénombrement
				"42218",        // Prix unitaire
				"0",            // Base de remboursement
				"0",            // Taux applicable à la prestation
				"0",            // Montant remboursable par l'AMO
				"",             // Montant théorique remboursable par l'AMC
				"0",            // Montant de la majoration du Ticket Modérateur restant à la charge de l’assuré
			),
			// Groupe 1820 : Complément de prestation - Exonération du ticket modérateur
			ssvutils.NewGroup(1820,
				"1", // N° de la prestation (de rattachement)
				"0", // Code justification d'exonération du ticket modérateur
			),
			// Groupe 2020 : Base de remboursement conventionnée AMO
			ssvutils.NewGroup(2020,
				"1",     // N° de la prestation (de rattachement)
				"42218", // Base de remboursement théorique AMO
			),
			// Groupe 2100 : Code Acte CCAM
			ssvutils.NewGroup(2100,
				"1",   // N° de la prestation (de rattachement)
				ccam1, // Code de l’acte CCAM
				"",    // Code extension documentaire
				"1",   // Code activité
				"0",   // Code phase de traitement
				"",    // Code modificateur 1
				"",    // Code modificateur 2
				"",    // Code modificateur 3
				"",    // Code modificateur 4
				"1",   // Code association
				"O",   // Code remboursement exceptionnel
				"",    // Supplément de charge
				"",    // Données CCAM complémentaires
			),
			// Groupe 2200 : Liste de dents traitées (CCAM)
			ssvutils.NewGroup(2200,
				"1",  // N° de la prestation (de rattachement)
				"16", // N° de la dent 1
				"",   // N° de la dent 2
				"",   // N° de la dent 3
				"",   // N° de la dent 4
				"",   // N° de la dent 5
				"",   // N° de la dent 6
				"",   // N° de la dent 7
				"",   // N° de la dent 8
				"",   // N° de la dent 9
				"",   // N° de la dent 10
				"",   // N° de la dent 11
				"",   // N° de la dent 12
				"",   // N° de la dent 13
				"",   // N° de la dent 14
				"",   // N° de la dent 15
				"",   // N° de la dent 16
			),
			// Groupe 3470 : Ligne d’acte Contexte tarifaire
			ssvutils.NewGroup(3470,
				"1",  // N° de la prestation
				"10", // Contexte PS
				"3",  // Contexte Bénéficiaire
			),
			// Groupe 3530 : Règle outrepassée
			ssvutils.NewGroup(3530,
				"1",   // N° de la prestation (de rattachement)
				"CC8", // Référence de la règle outrepassée
			),
			// Groupe 3530 : Règle outrepassée
			ssvutils.NewGroup(3530,
				"1",   // N° de la prestation (de rattachement)
				"TC3", // Référence de la règle outrepassée
			),
			// Groupe 1610 : Prestation
			ssvutils.NewGroup(1610,
				"2",            // N° de la prestation
				"202410230000", // Date d'exécution
				"0",            // Lieu d'exécution
				"ADC",          // Code prestation
				"",             // Code complément prestation
				"30000",        // Montant des honoraires (dépassement compris)
				"N",            // Qualificatif de la dépense
				"100",          // Coefficient
				"1",            // Quantité
				"1",            // Dénombrement
				"24035",        // Prix unitaire
				"0",            // Base de remboursement
				"0",            // Taux applicable à la prestation
				"0",            // Montant remboursable par l'AMO
				"",             // Montant théorique remboursable par l'AMC
				"0",            // Montant de la majoration du Ticket Modérateur restant à la charge de l’assuré
			),
			// Groupe 1820 : Complément de prestation - Exonération du ticket modérateur
			ssvutils.NewGroup(1820,
				"2", // N° de la prestation (de rattachement)
				"0", // Code justification d'exonération du ticket modérateur
			),
			// Groupe 2020 : Base de remboursement conventionnée AMO
			ssvutils.NewGroup(2020,
				"2",     // N° de la prestation (de rattachement)
				"24035", // Base de remboursement théorique AMO
			),
			// Groupe 2100 : Code Acte CCAM
			ssvutils.NewGroup(2100,
				"2",   // N° de la prestation (de rattachement)
				ccam2, // Code de l’acte CCAM
				"",    // Code extension documentaire
				"1",   // Code activité
				"0",   // Code phase de traitement
				"",    // Code modificateur 1
				"",    // Code modificateur 2
				"",    // Code modificateur 3
				"",    // Code modificateur 4
				"1",   // Code association
				"",    // Code remboursement exceptionnel
				"",    // Supplément de charge
				"",    // Données CCAM complémentaires
			),
			// Groupe 3470 : Ligne d’acte Contexte tarifaire
			ssvutils.NewGroup(3470,
				"2",  // N° de la prestation
				"10", // Contexte PS
				"3",  // Contexte Bénéficiaire
			),
			// Groupe 3530 : Règle outrepassée
			ssvutils.NewGroup(3530,
				"2",   // N° de la prestation (de rattachement)
				"CC8", // Référence de la règle outrepassée
			),
			// Groupe 3530 : Règle outrepassée
			ssvutils.NewGroup(3530,
				"2",   // N° de la prestation (de rattachement)
				"TC3", // Référence de la règle outrepassée
			),
			// Groupe 1610 : Prestation
			ssvutils.NewGroup(1610,
				"3",            // N° de la prestation
				"202410230000", // Date d'exécution
				"0",            // Lieu d'exécution
				"IMP",          // Code prestation
				"",             // Code complément prestation
				"10000",        // Montant des honoraires (dépassement compris)
				"N",            // Qualificatif de la dépense
				"100",          // Coefficient
				"1",            // Quantité
				"1",            // Dénombrement
				"0",            // Prix unitaire
				"0",            // Base de remboursement
				"0",            // Taux applicable à la prestation
				"0",            // Montant remboursable par l'AMO
				"",             // Montant théorique remboursable par l'AMC
				"0",            // Montant de la majoration du Ticket Modérateur restant à la charge de l’assuré
			),
			// Groupe 1820 : Complément de prestation - Exonération du ticket modérateur
			ssvutils.NewGroup(1820,
				"3", // N° de la prestation (de rattachement)
				"0", // Code justification d'exonération du ticket modérateur
			),
			// Groupe 2020 : Base de remboursement conventionnée AMO
			ssvutils.NewGroup(2020,
				"3", // N° de la prestation (de rattachement)
				"0", // Base de remboursement théorique AMO
			),
			// Groupe 2100 : Code Acte CCAM
			ssvutils.NewGroup(2100,
				"3",   // N° de la prestation (de rattachement)
				ccam3, // Code de l’acte CCAM
				"",    // Code extension documentaire
				"1",   // Code activité
				"0",   // Code phase de traitement
				"",    // Code modificateur 1
				"",    // Code modificateur 2
				"",    // Code modificateur 3
				"",    // Code modificateur 4
				"1",   // Code association
				"",    // Code remboursement exceptionnel
				"",    // Supplément de charge
				"",    // Données CCAM complémentaires
			),
			// Groupe 3470 : Ligne d’acte Contexte tarifaire
			ssvutils.NewGroup(3470,
				"3",  // N° de la prestation
				"10", // Contexte PS
				"3",  // Contexte Bénéficiaire
			),
			// Groupe 3500 : Données complémentaires
			ssvutils.NewGroup(3500,
				"991", // N° de caisse de l’exécutant
			),
		})

	controle, cr := apisrt3.SRT_ControleComplet(ctrcplIn.ToBinary())
	if cr != 0 {
		log.Println("***********************************************************")
		log.Println(apicr.ToError(cr).Error())
	}

	x := must(ssvutils.Unmarshal(controle))
	x.PrintDebug()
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
