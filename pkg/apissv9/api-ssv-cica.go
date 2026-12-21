package apissv9

// Fonctions PC/SC des SSV intégrant CICA (manuel CICA-MP-001 v1.06).
// Avec une librairie SSV antérieure, elles retournent une erreur (cf. LastError).
//
// Pour toutes ces fonctions, un nom de ressource vide demande la détection automatique,
// possible uniquement si une seule carte du type recherché est présente.

/*
#include <stdint.h>
#include <stdlib.h>

typedef struct {
	const char* slot;           // [IN]  nom du slot
	uint32_t    etat_pcsc_in;   // [IN]  état du slot en entrée
	uint32_t    etat_pcsc_out;  // [OUT] état du slot en sortie
	int         type_carte;     // [OUT] enum CICA_T_TypeCarte
} CICA_T_EvenementCarte;
*/
import "C"
import (
	"strings"
	"unsafe"

	"github.com/Appirit/sv-apissv9.git/pkg/apicr"
)

const (
	tailleNumSerie   = 21  // 20 caractères + zéro final
	tailleNomLecteur = 256 // 255 caractères + zéro final
)

// TimeoutInfini : attente sans limite pour SSV_AttendreEvenementCarte (INFINITE en PC/SC)
const TimeoutInfini uint32 = 0xFFFFFFFF

// EtatSlot : état PC/SC d'un slot, combinaison de bits.
// Les bits de poids plus fort dépendent du système d'exploitation.
type EtatSlot uint32

const (
	SCARD_STATE_UNAWARE     EtatSlot = 0x0000
	SCARD_STATE_IGNORE      EtatSlot = 0x0001
	SCARD_STATE_CHANGED     EtatSlot = 0x0002
	SCARD_STATE_UNKNOWN     EtatSlot = 0x0004
	SCARD_STATE_UNAVAILABLE EtatSlot = 0x0008
	SCARD_STATE_EMPTY       EtatSlot = 0x0010
	SCARD_STATE_PRESENT     EtatSlot = 0x0020
	SCARD_STATE_ATRMATCH    EtatSlot = 0x0040
	SCARD_STATE_EXCLUSIVE   EtatSlot = 0x0080
	SCARD_STATE_INUSE       EtatSlot = 0x0100
	SCARD_STATE_MUTE        EtatSlot = 0x0200
	SCARD_STATE_UNPOWERED   EtatSlot = 0x0400
)

// TypeCarte : type de la carte détectée dans un slot
type TypeCarte int

const (
	AucuneCarte   TypeCarte = 0
	CarteVitale   TypeCarte = 1
	CarteCPS      TypeCarte = 2
	CarteInconnue TypeCarte = 255
)

// EvenementCarte : slot surveillé par SSV_AttendreEvenementCarte
type EvenementCarte struct {
	Slot      string    // [entrée] nom du slot
	EtatIn    EtatSlot  // [entrée] dernier état connu, SCARD_STATE_UNAWARE pour obtenir l'état courant
	EtatOut   EtatSlot  // [sortie] état du slot, à recopier dans EtatIn pour l'appel suivant
	TypeCarte TypeCarte // [sortie] type de la carte présente
}

// SSV_ListerSlotsCPS - Liste les noms des slots PC/SC contenant une carte CPS.
// unsigned short SSV_ListerSlotsCPS(char** pcListeSlots,unsigned short* pusNombreSlots)
func SSV_ListerSlotsCPS() ([]string, apicr.SsvCR) {
	return listerSlots("SSV_ListerSlotsCPS")
}

// SSV_ListerSlotsVitale - Liste les noms des slots PC/SC contenant une carte Vitale.
// unsigned short SSV_ListerSlotsVitale(char** pcListeSlots,unsigned short* pusNombreSlots)
func SSV_ListerSlotsVitale() ([]string, apicr.SsvCR) {
	return listerSlots("SSV_ListerSlotsVitale")
}

// SSV_IdentifierPorteurCarteCPS - Identifie le porteur d'une carte CPS (groupe 3 en sortie).
// unsigned short SSV_IdentifierPorteurCarteCPS(const char* pcNomRessourcePS,void** pZDataOut,size_t* pszTailleZone)
func SSV_IdentifierPorteurCarteCPS(NomRessourcePS string) ([]byte, apicr.SsvCR) {
	return identifierPorteur("SSV_IdentifierPorteurCarteCPS", NomRessourcePS)
}

// SSV_IdentifierPorteurCarteVitale - Identifie le porteur d'une carte Vitale (groupe 112 en sortie).
// unsigned short SSV_IdentifierPorteurCarteVitale(const char* pcNomRessource,void** pZDataOut,size_t* pszTailleZone)
func SSV_IdentifierPorteurCarteVitale(NomRessourceVitale string) ([]byte, apicr.SsvCR) {
	return identifierPorteur("SSV_IdentifierPorteurCarteVitale", NomRessourceVitale)
}

// SSV_LireNumSerieCarteCPS - Lit le numéro de série d'une carte CPS (20 chiffres, complété à gauche par des zéros).
// unsigned short SSV_LireNumSerieCarteCPS(const char* pcNomRessourcePS,char* pcNumeroSerie)
func SSV_LireNumSerieCarteCPS(NomRessourcePS string) (string, apicr.SsvCR) {
	return appelChaine("SSV_LireNumSerieCarteCPS", NomRessourcePS, tailleNumSerie)
}

// SSV_LireNumSerieCarteVitale - Lit le numéro de série d'une carte Vitale (20 chiffres, complété à gauche par des zéros).
// unsigned short SSV_LireNumSerieCarteVitale(const char* pcNomRessourceVitale,char* pcNumeroSerie)
func SSV_LireNumSerieCarteVitale(NomRessourceVitale string) (string, apicr.SsvCR) {
	return appelChaine("SSV_LireNumSerieCarteVitale", NomRessourceVitale, tailleNumSerie)
}

// SSV_ControlePresenceCarteCPS - Retourne le nom du slot contenant la carte CPS de ce numéro de série (0xF001 si absente).
// unsigned short SSV_ControlePresenceCarteCPS(const char* pcNumeroSerie,char* pcNomLecteur)
func SSV_ControlePresenceCarteCPS(NumeroSerie string) (string, apicr.SsvCR) {
	return appelChaine("SSV_ControlePresenceCarteCPS", NumeroSerie, tailleNomLecteur)
}

// SSV_ControlePresenceCarteVitale - Retourne le nom du slot contenant la carte Vitale de ce numéro de série (0xF011 si absente).
// unsigned short SSV_ControlePresenceCarteVitale(const char* pcNumeroSerie,char* pcNomLecteur)
func SSV_ControlePresenceCarteVitale(NumeroSerie string) (string, apicr.SsvCR) {
	return appelChaine("SSV_ControlePresenceCarteVitale", NumeroSerie, tailleNomLecteur)
}

// SSV_AttendreEvenementCarte - Attend l'insertion ou le retrait d'une carte dans un des slots fournis.
// L'appel est bloquant, au plus timeoutMs millisecondes (ou TimeoutInfini) ; il peut être lancé
// dans une goroutine, les autres API restent utilisables pendant l'attente.
// EtatOut et TypeCarte sont mis à jour dans evenements.
// Délai expiré : cr=0xF010 et EtatOut=0 (constaté, absent du manuel) ; ne recopier EtatOut dans EtatIn que si cr=0.
// unsigned short SSV_AttendreEvenementCarte(unsigned int timeout,CICA_T_EvenementCarte* evenements,unsigned int nombre_evenements)
func SSV_AttendreEvenementCarte(timeoutMs uint32, evenements []EvenementCarte) apicr.SsvCR {
	var cr apicr.SsvCR

	traceEnd := ctx.Trace("Ssv", "SSV_AttendreEvenementCarte", "", nil)
	defer func() { traceEnd(apicr.CrText(cr), nil) }()
	proc, crIni := ctx.GetProc("SSV_AttendreEvenementCarte")
	if crIni == 0 {

		// tableau en mémoire C, car il contient lui-même des pointeurs
		var c_evenements *C.CICA_T_EvenementCarte
		if len(evenements) > 0 {
			c_evenements = (*C.CICA_T_EvenementCarte)(C.malloc(C.size_t(len(evenements)) * C.sizeof_CICA_T_EvenementCarte))
			defer C.free(unsafe.Pointer(c_evenements))
		}
		tab := unsafe.Slice(c_evenements, len(evenements))
		for i, e := range evenements {
			c_slot := C.CString(e.Slot)
			defer C.free(unsafe.Pointer(c_slot))
			tab[i] = C.CICA_T_EvenementCarte{slot: c_slot, etat_pcsc_in: C.uint32_t(e.EtatIn)}
		}

		cr = proc.SansVerrou().Call3(
			uintptr(timeoutMs),
			uintptr(unsafe.Pointer(c_evenements)),
			uintptr(len(evenements)),
		)
		for i := range tab {
			evenements[i].EtatOut = EtatSlot(tab[i].etat_pcsc_out)
			evenements[i].TypeCarte = TypeCarte(tab[i].type_carte)
		}
		return cr
	}
	cr = crIni
	return cr
}

// SSV_VerifierSiAtrVitale - Indique si un ATR (33 octets au maximum) est celui d'une carte Vitale.
// unsigned short SSV_VerifierSiAtrVitale(const unsigned char* atr,uint32_t taille_atr,unsigned char* est_vitale)
func SSV_VerifierSiAtrVitale(atr []byte) (bool, apicr.SsvCR) {
	var estVitale byte
	var cr apicr.SsvCR

	traceEnd := ctx.Trace("Ssv", "SSV_VerifierSiAtrVitale", "", atr)
	defer func() { traceEnd(apicr.CrText(cr), nil) }()
	proc, crIni := ctx.GetProc("SSV_VerifierSiAtrVitale")
	if crIni == 0 {

		cr = proc.Call3(
			uintptr(unsafe.Pointer(unsafe.SliceData(atr))),
			uintptr(len(atr)),
			uintptr(unsafe.Pointer(&estVitale)),
		)
		return cr == 0 && estVitale != 0, cr
	}
	cr = crIni
	return false, cr
}

// listerSlots appelle une fonction (char** liste, unsigned short* nombre).
// La liste, allouée par les SSV, contient les noms terminés chacun par un zéro.
func listerSlots(procName string) ([]string, apicr.SsvCR) {
	var liste *byte
	var nombre uint16
	var slots []string
	var cr apicr.SsvCR

	traceEnd := ctx.Trace("Ssv", procName, "", nil)
	defer func() { traceEnd(apicr.CrText(cr), []byte(strings.Join(slots, "\n"))) }()
	proc, crIni := ctx.GetProc(procName)
	if crIni == 0 {

		cr = proc.Call2(
			uintptr(unsafe.Pointer(&liste)),
			uintptr(unsafe.Pointer(&nombre)),
		)
		if liste == nil {
			return nil, cr
		}
		defer SSV_LibererZoneMem(liste)
		if cr == 0 {
			p := unsafe.Pointer(liste)
			for range nombre {
				slot := C.GoString((*C.char)(p))
				slots = append(slots, slot)
				p = unsafe.Add(p, len(slot)+1)
			}
		}
		return slots, cr
	}
	cr = crIni
	return nil, cr
}

// identifierPorteur appelle une fonction (const char* ressource, void** zone, size_t* taille)
func identifierPorteur(procName, ressource string) ([]byte, apicr.SsvCR) {
	c_ressource := C.CString(ressource)
	defer C.free(unsafe.Pointer(c_ressource))

	var bufferContent *byte
	var bufferSize uintptr
	var binaireOut []byte
	var cr apicr.SsvCR

	traceEnd := ctx.Trace("Ssv", procName, ressource, nil)
	defer func() { traceEnd(apicr.CrText(cr), binaireOut) }()
	proc, crIni := ctx.GetProc(procName)
	if crIni == 0 {

		cr = proc.Call3(
			uintptr(unsafe.Pointer(c_ressource)),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, cr = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, cr
	}
	cr = crIni
	return nil, cr
}

// appelChaine appelle une fonction (const char* entree, char* sortie),
// où sortie est une zone de taille octets allouée par l'appelant.
func appelChaine(procName, entree string, taille int) (string, apicr.SsvCR) {
	c_entree := C.CString(entree)
	defer C.free(unsafe.Pointer(c_entree))

	sortie := make([]byte, taille)
	var resultat string
	var cr apicr.SsvCR

	traceEnd := ctx.Trace("Ssv", procName, entree, nil)
	defer func() { traceEnd(apicr.CrText(cr), []byte(resultat)) }()
	proc, crIni := ctx.GetProc(procName)
	if crIni == 0 {

		cr = proc.Call2(
			uintptr(unsafe.Pointer(c_entree)),
			uintptr(unsafe.Pointer(&sortie[0])),
		)
		if cr == 0 {
			resultat = C.GoString((*C.char)(unsafe.Pointer(&sortie[0])))
		}
		return resultat, cr
	}
	cr = crIni
	return "", cr
}
