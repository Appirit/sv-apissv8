package mica4

/*
#include <stdlib.h>
*/
import "C"
import (
	"bytes"
	"errors"
	"fmt"
	"unsafe"

	"github.com/Appirit/sv-apissv9.git/pkg/apicr"
	"github.com/Appirit/sv-apissv9.git/pkg/apissv9"
)

type VitaleEtatCarte uint8

const (
	Present   VitaleEtatCarte = 0x00 // Carte présente avec retour du numéro de série
	Identique VitaleEtatCarte = 0x01 // carte présente identique
	Different VitaleEtatCarte = 0x02 // carte présente différente
	Absent    VitaleEtatCarte = 0x03 // carte absente
	Inconnu   VitaleEtatCarte = 0xFF // carte inconnue
)

type VitaleIdSig uint8 // Type d'objet de sécurité (de type SIG-AMx) :
const (
	IdSig_AMO VitaleIdSig = 0x01 // SIG_AMO
	IdSig_AMC VitaleIdSig = 0x02 // SIG_AMC
)

type VitaleTypeCarte int

const (
	TypeCart_Vitale1_IGEA VitaleTypeCarte = 1   // Vitale 1 IGEA
	TypeCart_Vitale1_SCOT VitaleTypeCarte = 2   // Vitale 1 SCOT
	TypeCart_Vitale2      VitaleTypeCarte = 3   // Vitale 2
	TypeCart_Inconnue     VitaleTypeCarte = 255 // Inconnue
)

type VitaleNature uint8 // Nature carte Vitale
const (
	R VitaleNature = 'R' // Carte Vitale réelle.
	D VitaleNature = 'D' // Carte Vitale de démo.
	T VitaleNature = 'T' // Carte Vitale de test.
)

type T_InfosCarte struct {
	TypeCarte    VitaleTypeCarte // Type de la carte
	NatureCarte  VitaleNature    // Nature de la carte
	Atr          []byte          // ATR de la carte (Answer To Reset, ou réponse à l'initialisation)
	LongueurAtr  int             // Longueur de l'Atr
	NumSerie     string          // Numéro de série logique de la carte au format décimal
	NumEncarteur int             // Numéro de fabricant uniquement pour les cartes SCOT
	CleMereV2    string          // Clé mère d'une carte Vitale 2
}

// particularité des API MICA qui surchargent les CR 0xAnnn, et 0x9nnn (erreurs PC/SC)
func crText(cr apicr.SsvCR) string {
	switch {
	case cr >= 0xA000 && cr <= 0xAFFF:
		return apicr.CrTextND(cr)
	case cr >= 0x9001 && cr <= 0x9FFF:
		return fmt.Sprintf("cr=0x%X: Erreur retournée par le gestionnaire de ressources PC/SC", cr)
	}
	return apicr.CrText(cr)
}

// ToError convertit un code retour MICA en erreur, nil si cr=0.
// À utiliser à la place de apicr.ToError, dont les libellés 0x9nnn et 0xAnnn sont ceux des SSV.
func ToError(cr apicr.SsvCR) error {
	if cr == 0 {
		return nil
	}
	return errors.New(crText(cr))
}

// chaine retourne le texte d'une zone, jusqu'au zéro final s'il existe
func chaine(zone []byte) string {
	if i := bytes.IndexByte(zone, 0); i >= 0 {
		zone = zone[:i]
	}
	return string(zone)
}

// // Cette fonction permet d'initialiser la librairie MICA.
// func MICA_Init() apicr.SsvCR {
// 	var cr uintptr
// 	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
// 		ctx.Logger.TraceStart("Mica", "MICA_Init", "", nil)
// 		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
// 			ctx.Logger.TraceEnd("Mica", "MICA_Init", "", nil, crText(apicr.SsvCR(cr)), nil)
// 		}()
// 	}

// 	// unsigned short MICA_Init(T_Init_Liste * listeEntree)
// 	cr, _, _ = syscall.SyscallN(ctx.procAdr("MICA_Init"), uintptr(0) /*Ce paramètre est réservé à des cas d’usage spécifiques ou futurs.*/)
// 	// if ctx.Logger != nil { // en cas de méthodes de débugage fournies
// 	// 	ctx.Logger.TraceEnd("Mica", "MICA_Init", "", nil, crText(apicr.SsvCR(cr)), nil)
// 	// }
// 	return apicr.SsvCR(cr)
// }

// Cette fonction permet de récupérer la version du MICA au format XX.YY
// unsigned short MICA_LireVersion(char * pcVersionMICA)
func MICA_LireVersion() (string, apicr.SsvCR) {
	pcVersionMICA := make([]byte, 9) // Version du MICA au format XX.YY

	var cr apicr.SsvCR
	traceEnd := ctx.Trace("Mica", "MICA_LireVersion", "", nil)
	defer func() { traceEnd(crText(apicr.SsvCR(cr)), nil) }()

	proc, crIni := ctx.GetProc("MICA_LireVersion")
	if crIni == 0 {
		cr = proc.Call1(
			uintptr(unsafe.Pointer(&pcVersionMICA[0])),
		)

		if cr == 0 {
			// retourne le buffer prêt à être utilisé en GO
			return chaine(pcVersionMICA), 0
		}
		return "", cr
	}
	cr = crIni
	return "", cr
}

// La fonction permet de quitter correctement le module MICA en mettant les cartes hors tension et en effaçant les données mémorisées.
func MICA_Terminer() apicr.SsvCR {
	var cr apicr.SsvCR
	traceEnd := ctx.Trace("Mica", "MICA_Terminer", "", nil)
	defer func() { traceEnd(crText(apicr.SsvCR(cr)), nil) }()

	proc, crIni := ctx.GetProc("MICA_Terminer")
	if crIni == 0 {
		cr = proc.Call0()

		return cr
	}
	cr = crIni
	return cr
}

// *** MICA_ControlePresenceCarteVitale *** Détecter le changement d'une carte Vitale
// Sans numéro à contrôler, retourne celui de la carte présente. En cas d'erreur, l'état vaut Inconnu
// si la librairie ne l'a pas renseigné.
// unsigned short MICA_ControlePresenceCarteVitale(char * pcNomRessourceVitale,unsigned char * pucNumSerie,unsigned char * pucEtatCarte)
func MICA_ControlePresenceCarteVitale(NomRessourceVitale string, numSerieAControler string) (string, int, apicr.SsvCR) {
	if numSerieAControler == "" {
		return MICA_ControlePresenceCarteVitaleGet(NomRessourceVitale)
	} else {
		return MICA_ControlePresenceCarteVitaleTest(NomRessourceVitale, numSerieAControler)
	}
}

func MICA_ControlePresenceCarteVitaleGet(NomRessourceVitale string) (string, int, apicr.SsvCR) {
	var cr apicr.SsvCR
	c_NomRessourceVitale := C.CString(NomRessourceVitale)
	defer C.free(unsafe.Pointer(c_NomRessourceVitale))

	pucNumSerie := make([]byte, 21) //LONGUEUR_NUM_SERIE+1, soit 21 caractères.
	pucEtatCarte := byte(Inconnu)

	if logger := apissv9.GetLogger(); logger != nil { // en cas de méthodes de débugage fournies
		traceEnd := logger.Trace("Mica", "MICA_ControlePresenceCarteVitale", NomRessourceVitale+",", nil)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			traceEnd(crText(apicr.SsvCR(cr)), fmt.Appendf(nil, "%d-%s N/S=%s", pucEtatCarte, EtatCarteText[VitaleEtatCarte(pucEtatCarte)], chaine(pucNumSerie)))
		}()
	}

	proc, crIni := ctx.GetProc("MICA_ControlePresenceCarteVitale")
	if crIni == 0 {
		cr = proc.Call3(
			uintptr(unsafe.Pointer(c_NomRessourceVitale)),
			uintptr(unsafe.Pointer(&pucNumSerie[0])),
			uintptr(unsafe.Pointer(&pucEtatCarte)),
		)

		if cr == 0 {
			// retourne le buffer prêt à être utilisé en GO
			return chaine(pucNumSerie), int(pucEtatCarte), 0
		}
		return "", int(pucEtatCarte), cr
	}
	cr = crIni
	return "", int(pucEtatCarte), cr
}

func MICA_ControlePresenceCarteVitaleTest(NomRessourceVitale string, numSerieAControler string) (string, int, apicr.SsvCR) {
	var cr apicr.SsvCR

	pucEtatCarte := byte(Inconnu)

	c_NomRessourceVitale := C.CString(NomRessourceVitale)
	defer C.free(unsafe.Pointer(c_NomRessourceVitale))

	c_numSerieAControler := C.CString(numSerieAControler)
	defer C.free(unsafe.Pointer(c_numSerieAControler))

	if logger := apissv9.GetLogger(); logger != nil { // en cas de méthodes de débugage fournies
		traceEnd := logger.Trace("Mica", "MICA_ControlePresenceCarteVitale", NomRessourceVitale+","+numSerieAControler, nil)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			traceEnd(crText(apicr.SsvCR(cr)), fmt.Appendf(nil, "%d-%s", pucEtatCarte, EtatCarteText[VitaleEtatCarte(pucEtatCarte)]))
		}()
	}

	proc, crIni := ctx.GetProc("MICA_ControlePresenceCarteVitale")
	if crIni == 0 {
		cr = proc.Call3(
			uintptr(unsafe.Pointer(c_NomRessourceVitale)),
			uintptr(unsafe.Pointer(c_numSerieAControler)),
			uintptr(unsafe.Pointer(&pucEtatCarte)),
		)

		if cr == 0 {
			// retourne le buffer prêt à être utilisé en GO
			return "", int(pucEtatCarte), 0
		}
		return "", int(pucEtatCarte), cr
	}
	cr = crIni
	return "", int(pucEtatCarte), cr
}

var EtatCarteText = map[VitaleEtatCarte]string{
	Present:   "carte présente avec retour du numéro de série",
	Identique: "carte présente identique",
	Different: "carte présente différente",
	Absent:    "carte absente",
	Inconnu:   "carte inconnue",
}
