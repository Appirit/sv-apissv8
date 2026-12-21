package apissv9

/*
#include <stdlib.h>
#include "interop.h"
*/
import "C"
import (
	"runtime"
	"unsafe"

	"github.com/Appirit/sv-apissv9.git/pkg/apicr"
)

// SSV_AjouterSignatureAssureFacture - La fonction Ajouter Signature Assure Facture permet d’ajouter dans une FSE (et/ou une DRE) la signature du hash de la FSE (et/ou la signature du hash de la DRE) calculée(s) en dehors des SSV.
// unsigned short SSV_AjouterSignatureAssureFacture(void* ZDonneesEntree,size_t TailleDonneesEntree,void** ZDonneesSortie,size_t* TTailleDonneesSortie)
func SSV_AjouterSignatureAssureFacture(ZDonneesEntree []byte) ([]byte, apicr.SsvCR) {
	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	traceEnd := ctx.Trace("Ssv", "SSV_AjouterSignatureAssureFacture", "", ZDonneesEntree)
	defer func() { traceEnd(apicr.CrText(crOut), binaireOut) }()
	proc, crIni := ctx.GetProc("SSV_AjouterSignatureAssureFacture")
	if crIni == 0 {

		cr = proc.Call4(
			uintptr(unsafe.Pointer(&ZDonneesEntree[0])),
			uintptr(len(ZDonneesEntree)),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	crOut = crIni
	return nil, crOut
}

// SSV_AllouerZoneMem - La fonction Allouer Zone Mémoire a un rôle purement technique : elle permet d’allouer, autrement dit de réserver une zone ou partie de la mémoire du poste de travail pour y écrire les données à passer en entrée d’un Service SESAM-Vitale.
// unsigned short SSV_AllouerZoneMem(void** ZDonneesEntree,size_t TailleDonneesEntree)
func SSV_AllouerZoneMem(length int) ([]byte, apicr.SsvCR) {
	var bufferContent *byte
	var cr apicr.SsvCR

	traceEnd := ctx.Trace("Ssv", "SSV_AllouerZoneMem", "", nil)
	defer func() { traceEnd(apicr.CrText(cr), nil) }()
	proc, crIni := ctx.GetProc("SSV_AllouerZoneMem")
	if crIni == 0 {
		cr = proc.Call2(
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(length),
		)

		if cr == 0 {
			// retourne le buffer prêt à être utilisé en GO
			return unsafe.Slice((*byte)(unsafe.Pointer(bufferContent)), length), 0
		}
		return nil, cr
	}
	cr = crIni
	return nil, cr
}

// SSV_CalculerHashFactureAssure - La signature d’une Facture via l’application carte Vitale sollicite les fonctions Calculer Hash Facture Assure et Ajouter Signature Assure Facture des Services SESAM-Vitale.
// unsigned short SSV_CalculerHashFactureAssure (const char* NumSerie,void* ZDonneesEntree,size_t TailleDonneesEntree,void** ZDonneesSortie,size_t* TTailleDonneesSortie);
func SSV_CalculerHashFactureAssure(NumSerie string, ZDonneesEntree []byte) ([]byte, apicr.SsvCR) {
	c_NumSerie := C.CString(NumSerie)
	defer C.free(unsafe.Pointer(c_NumSerie))

	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	traceEnd := ctx.Trace("Ssv", "SSV_CalculerHashFactureAssure", "", ZDonneesEntree)
	defer func() { traceEnd(apicr.CrText(crOut), binaireOut) }()
	proc, crIni := ctx.GetProc("SSV_CalculerHashFactureAssure")
	if crIni == 0 {

		cr = proc.Call5(
			uintptr(unsafe.Pointer(c_NumSerie)),
			uintptr(unsafe.Pointer(&ZDonneesEntree[0])),
			uintptr(len(ZDonneesEntree)),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	crOut = crIni
	return nil, crOut
}

// SSV_ChiffrerFacture - La fonction Chiffrer Facture permet de chiffrer les données sensibles d’une FSE seule, d’une DRE seule, ou d’un couple FSE/DRE.
// unsigned short SSV_ChiffrerFacture(void* ZDonneesEntree,size_t TailleDonneesEntree,void** ZDonneesSortie,size_t* TTailleDonneesSortie)
func SSV_ChiffrerFacture(ZDonneesEntree []byte) ([]byte, apicr.SsvCR) {
	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	traceEnd := ctx.Trace("Ssv", "SSV_ChiffrerFacture", "", ZDonneesEntree)
	defer func() { traceEnd(apicr.CrText(crOut), binaireOut) }()
	proc, crIni := ctx.GetProc("SSV_ChiffrerFacture")
	if crIni == 0 {

		cr = proc.Call4(
			uintptr(unsafe.Pointer(&ZDonneesEntree[0])),
			uintptr(len(ZDonneesEntree)),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	crOut = crIni
	return nil, crOut
}

// SSV_FormaterFactures - La fonction Formater Factures a pour objet de constituer une Feuille de Soins Electronique (FSE) et/ou une Demande de Remboursement Electronique (DRE) formatée, conformément aux normes d’échange attendue par l’Assurance Maladie Obligatoire, à partir des données fournies par le progiciel de santé.
// unsigned short SSV_FormaterFactures(char FactureACreer,char ModeSecur,char TypeFlux,void* ZDonneesEntree,size_t TailleDonneesEntree,void** ZDonneesSortie,size_t* TTailleDonneesSortie)
func SSV_FormaterFactures(FactureACreer byte, ModeSecur byte, TypeFlux byte, ZDonneesEntree []byte) ([]byte, apicr.SsvCR) {
	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	traceEnd := ctx.Trace("Ssv", "SSV_FormaterFactures", "", ZDonneesEntree)
	defer func() { traceEnd(apicr.CrText(crOut), binaireOut) }()
	proc, crIni := ctx.GetProc("SSV_FormaterFactures")
	if crIni == 0 {

		cr = proc.Call7(
			uintptr(FactureACreer),
			uintptr(ModeSecur),
			uintptr(TypeFlux),
			uintptr(unsafe.Pointer(&ZDonneesEntree[0])),
			uintptr(len(ZDonneesEntree)),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	crOut = crIni
	return nil, crOut
}

// SSV_FormaterFichier - La fonction Formater Fichier a pour objet de restituer au progiciel de santé les enregistrements d’en-tête et de fin de fichier destinés à encadrer les lots de Factures Electroniques ayant les mêmes critères de regroupement en fichier (CRF), afin de constituer un fichier conforme à la norme d’échange retenue par l’Assurance Maladie Obligatoire pour le système SESAM-Vitale.
// unsigned short SSV_FormaterFichier(void* ZDonneesEntree,size_t TailleDonneesEntree,void** ZDonneesSortie,size_t* TTailleDonneesSortie)
func SSV_FormaterFichier(ZDonneesEntree []byte) ([]byte, apicr.SsvCR) {
	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	traceEnd := ctx.Trace("Ssv", "SSV_FormaterFichier", "", ZDonneesEntree)
	defer func() { traceEnd(apicr.CrText(crOut), binaireOut) }()
	proc, crIni := ctx.GetProc("SSV_FormaterFichier")
	if crIni == 0 {

		cr = proc.Call4(
			uintptr(unsafe.Pointer(&ZDonneesEntree[0])),
			uintptr(len(ZDonneesEntree)),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	crOut = crIni
	return nil, crOut
}

// SSV_FormaterLot - La fonction Formater Lot a pour objet de constituer des lots formatés conformément à la norme d’échange attendue par l’Assurance Maladie Obligatoire, à partir des Feuilles de Soins Electroniques ou de Demande de Remboursement Electroniques fournies par la fonction Signer Facture CPS ou Sécuriser Facture.
// unsigned short SSV_FormaterLot(short NbZDonneesEntree,void** TZDonneesEntree,size_t* TTailleDonneesEntree,short* NbZDonneesSortie,void** TZDonneesSortie,size_t* TTailleDonneesSortie)
func SSV_FormaterLot(content []byte) ([]byte, apicr.SsvCR) {
	// constitution du tableau en entrée, qui se limite à un seul élément donc un simple pointeur
	PtrContentData := &content[0]
	var pinner runtime.Pinner
	pinner.Pin(PtrContentData)
	defer pinner.Unpin()
	// il faut un pointeur sur la longueur (tableau de 1)
	PtrContentSize := uintptr(len(content))

	// binaire en sortie
	var resultC_Content *byte
	var resultC_Size uintptr
	var resultCount uintptr = 1 // on fourni un seul conteneur
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	traceEnd := ctx.Trace("Ssv", "SSV_FormaterLot", "", content)
	defer func() { traceEnd(apicr.CrText(crOut), binaireOut) }()
	proc, crIni := ctx.GetProc("SSV_FormaterLot")
	if crIni == 0 {

		cr = proc.Call6(
			uintptr(1),
			uintptr(unsafe.Pointer(&PtrContentData)), // tableau de 1 pointeur
			uintptr(unsafe.Pointer(&PtrContentSize)), // tableau de 1 longueur
			uintptr(unsafe.Pointer(&resultCount)),
			uintptr(unsafe.Pointer(&resultC_Content)),
			uintptr(unsafe.Pointer(&resultC_Size)),
		)
		binaireOut, crOut = extractResult(cr, resultC_Content, resultC_Size)
		return binaireOut, crOut
	}
	crOut = crIni
	return nil, crOut
}

// SSV_InitLIB2 - La fonction Initialiser Librairie a pour objet de charger et d’initialiser dans la mémoire du système :
// unsigned short SSV_InitLIB2(const char* pcRepSesamIni)
func SSV_InitLIB2(pcRepSesamIni string) apicr.SsvCR {
	c_pcRepSesamIni := C.CString(pcRepSesamIni)
	defer C.free(unsafe.Pointer(c_pcRepSesamIni))

	var cr apicr.SsvCR

	traceEnd := ctx.Trace("Ssv", "SSV_InitLIB2", "", nil)
	defer func() { traceEnd(apicr.CrText(cr), nil) }()
	proc, crIni := ctx.GetProc("SSV_InitLIB2")
	if crIni == 0 {

		cr = proc.Call1(uintptr(unsafe.Pointer(c_pcRepSesamIni)))

		return cr
	}
	cr = crIni
	return cr
}

// SSV_InitTrace - La fonction Initialiser Trace a pour objet de permettre l’activation du « mode trace ». Ce mode de fonctionnement est prévu pour permettre à l’assistance technique du GIE SESAM-Vitale d’analyser les problèmes de mise en oeuvre des Services SESAM-Vitale, notamment lorsque une fonction retourne un code d’erreur de valeur hexadécimale supérieure à FF00.
// unsigned short SSV_InitTrace(char* NomFichier,char* ModeOuverture,unsigned short Module,unsigned char Niveau)
func SSV_InitTrace(NomFichier string, ModeOuverture string, Module uint16, Niveau byte) apicr.SsvCR {
	c_NomFichier := C.CString(NomFichier)
	defer C.free(unsafe.Pointer(c_NomFichier))

	c_ModeOuverture := C.CString(ModeOuverture)
	defer C.free(unsafe.Pointer(c_ModeOuverture))

	var cr apicr.SsvCR

	traceEnd := ctx.Trace("Ssv", "SSV_InitTrace", "", nil)
	defer func() { traceEnd(apicr.CrText(cr), nil) }()
	proc, crIni := ctx.GetProc("SSV_InitTrace")
	if crIni == 0 {

		cr = proc.Call4(
			uintptr(unsafe.Pointer(c_NomFichier)),
			uintptr(unsafe.Pointer(c_ModeOuverture)),
			uintptr(Module),
			uintptr(Niveau),
		)

		return cr
	}
	cr = crIni
	return cr
}

// SSV_LireCartePS - La fonction Lire Carte PS a pour objet de restituer au progiciel de santé l’ensemble des informations situées sur la Carte du Professionnel de Santé (CPS) et nécessaires à l’élaboration d’une Feuille de Soins Electronique (FSE).
// unsigned short SSV_LireCartePS(const char* NomRessourcePS, const char* NomRessourceLecteur, const char* CodePorteurPS, void** ZDonneesSortie, size_t* TTailleDonneesSortie)
func SSV_LireCartePS(lecteur *LecteurCartes, CodePorteurPS []byte) ([]byte, apicr.SsvCR) {
	var c_NomRessourcePS *C.char
	if lecteur != nil {
		c_NomRessourcePS = C.CString(lecteur.NomRessourcePS)
		defer C.free(unsafe.Pointer(c_NomRessourcePS))
	}

	c_CodePorteurPS := newCPin(CodePorteurPS)
	defer c_CodePorteurPS.free()

	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	traceEnd := ctx.Trace("Ssv", "SSV_LireCartePS", "", nil)
	defer func() { traceEnd(apicr.CrText(crOut), binaireOut) }()
	proc, crIni := ctx.GetProc("SSV_LireCartePS")
	if crIni == 0 {

		cr = proc.Call5(
			uintptr(unsafe.Pointer(c_NomRessourcePS)),
			/*lecteur.NomRessourceLecteur*/ uintptr(0),
			c_CodePorteurPS.ptr(),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	crOut = crIni
	return nil, crOut
}

// SSV_LireConfig - La fonction Lire Configuration collecte les informations caractérisant les composants matériels et logiciels des fournitures SESAM-Vitale, installés sur le poste de travail du Professionnel de Santé.
// unsigned short SSV_LireConfig(void** ZDonneesSortie,size_t* TTailleDonneesSortie)
func SSV_LireConfig() ([]byte, apicr.SsvCR) {
	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	traceEnd := ctx.Trace("Ssv", "SSV_LireConfig", "", nil)
	defer func() { traceEnd(apicr.CrText(crOut), binaireOut) }()
	proc, crIni := ctx.GetProc("SSV_LireConfig")
	if crIni == 0 {

		cr = proc.Call2(
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	crOut = crIni
	return nil, crOut
}

// SSV_LireDroitsVitale - La fonction Lire Droits Vitale restitue au progiciel de santé l’ensemble des informations inscrites dans une carte Vitale et nécessaires à l’élaboration d’une Facture (FSE ou/et DRE), ainsi que les périodes de droits à l’assurance maladie. Cette fonction restitue également le N° de série de la carte Vitale.
// unsigned short SSV_LireDroitsVitale(const char* NomRessourcePS,const char* NomRessourceLecteur,const char* CodePorteurPS,const char* DateConsultation,void** ZDonneesSortie,size_t* TTailleDonneesSortie)
func SSV_LireDroitsVitale(lecteur *LecteurCartes, CodePorteurPS []byte, DateConsultation string) ([]byte, apicr.SsvCR) {
	var c_NomRessourcePS, c_NomRessourceVitale *C.char
	if lecteur != nil {
		c_NomRessourcePS = C.CString(lecteur.NomRessourcePS)
		defer C.free(unsafe.Pointer(c_NomRessourcePS))
		c_NomRessourceVitale = C.CString(lecteur.NomRessourceVitale)
		defer C.free(unsafe.Pointer(c_NomRessourceVitale))
	}

	c_CodePorteurPS := newCPin(CodePorteurPS)
	defer c_CodePorteurPS.free()

	c_DateConsultation := C.CString(DateConsultation)
	defer C.free(unsafe.Pointer(c_DateConsultation))

	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	traceEnd := ctx.Trace("Ssv", "SSV_LireDroitsVitale", "", nil)
	defer func() { traceEnd(apicr.CrText(crOut), binaireOut) }()
	proc, crIni := ctx.GetProc("SSV_LireDroitsVitale")
	if crIni == 0 {

		cr = proc.Call6(
			uintptr(unsafe.Pointer(c_NomRessourcePS)),
			uintptr(unsafe.Pointer(c_NomRessourceVitale)),
			c_CodePorteurPS.ptr(),
			uintptr(unsafe.Pointer(c_DateConsultation)),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	crOut = crIni
	return nil, crOut
}

// SSV_SignerFactureCPS - Une fois chiffrée, la Facture doit être signée via la carte CPS : la signature d’une Facture sollicite alors la fonction Signer Facture CPS des Services SESAMVitale décrite ci-dessous.
// unsigned short SSV_SignerFactureCPS(const char* NomRessourcePS,const char* NomRessourceLecteur,const char* CodePorteurPS,const char* NologSituation,(void* ZDonneesEntree,size_t TailleDonneesEntree,void** ZDonneesSortie,size_t* TTailleDonneesSortie)
func SSV_SignerFactureCPS(lecteur *LecteurCartes, CodePorteurPS []byte, NologSituation byte, ZDonneesEntree []byte) ([]byte, apicr.SsvCR) {
	var c_NomRessourcePS *C.char
	if lecteur != nil {
		c_NomRessourcePS = C.CString(lecteur.NomRessourcePS)
		defer C.free(unsafe.Pointer(c_NomRessourcePS))
	}

	c_CodePorteurPS := newCPin(CodePorteurPS)
	defer c_CodePorteurPS.free()

	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	traceEnd := ctx.Trace("Ssv", "SSV_SignerFactureCPS", "", ZDonneesEntree)
	defer func() { traceEnd(apicr.CrText(crOut), binaireOut) }()
	proc, crIni := ctx.GetProc("SSV_SignerFactureCPS")
	if crIni == 0 {

		cr = proc.Call8(
			uintptr(unsafe.Pointer(c_NomRessourcePS)),
			/*lecteur.NomRessourceLecteur*/ uintptr(0),
			c_CodePorteurPS.ptr(),
			uintptr(NologSituation),
			uintptr(unsafe.Pointer(&ZDonneesEntree[0])),
			uintptr(len(ZDonneesEntree)),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	crOut = crIni
	return nil, crOut
}

// SSV_SignerFactureVitale - Une fois chiffrée, la Facture doit être signée
// unsigned short SSV_SignerFactureVitale(const char* NomRessourceVitale,void* ZDonneesEntree,size_t TailleDonneesEntree,void** ZDonneesSortie,size_t* TTailleDonneesSortie)
func SSV_SignerFactureVitale(lecteur *LecteurCartes, ZDonneesEntree []byte) ([]byte, apicr.SsvCR) {
	var c_NomRessourceVitale *C.char
	if lecteur != nil {
		c_NomRessourceVitale = C.CString(lecteur.NomRessourceVitale)
		defer C.free(unsafe.Pointer(c_NomRessourceVitale))
	}

	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	traceEnd := ctx.Trace("Ssv", "SSV_SignerFactureVitale", "", ZDonneesEntree)
	defer func() { traceEnd(apicr.CrText(crOut), binaireOut) }()
	proc, crIni := ctx.GetProc("SSV_SignerFactureVitale")
	if crIni == 0 {

		cr = proc.Call5(
			uintptr(unsafe.Pointer(c_NomRessourceVitale)),
			uintptr(unsafe.Pointer(&ZDonneesEntree[0])),
			uintptr(len(ZDonneesEntree)),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	crOut = crIni
	return nil, crOut
}

// SSV_SignerLotCPS - Une fois formaté, le lot de Factures doit être signé via la carte CPS : la signature d’un lot de Factures sollicite alors la fonction Signer Lot CPS des Services SESAM-Vitale décrite ci-dessous.
// unsigned short SSV_SignerLotCPS(const char* NomRessourcePS,const char* NomRessourceLecteur,const char* CodePorteurPS,char NologSituation,(short NbZDonneesEntree,void* TZDonneesEntree,size_t TTailleDonneesEntree,short* NbZDonneesSortie,void** TZDonneesSortie,size_t* TTailleDonneesSortie)
func SSV_SignerLotCPS(lecteur *LecteurCartes, CodePorteurPS []byte, NologSituation byte, ZDonneesEntree []byte) ([]byte, apicr.SsvCR) {
	var c_NomRessourcePS *C.char
	if lecteur != nil {
		c_NomRessourcePS = C.CString(lecteur.NomRessourcePS)
		defer C.free(unsafe.Pointer(c_NomRessourcePS))
	}

	c_CodePorteurPS := newCPin(CodePorteurPS)
	defer c_CodePorteurPS.free()

	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var bufferCount uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	traceEnd := ctx.Trace("Ssv", "SSV_SignerLotCPS", "", ZDonneesEntree)
	defer func() { traceEnd(apicr.CrText(crOut), binaireOut) }()
	proc, crIni := ctx.GetProc("SSV_SignerLotCPS")
	if crIni == 0 {

		cr = proc.Call10(
			uintptr(unsafe.Pointer(c_NomRessourcePS)),
			/*lecteur.NomRessourceLecteur*/ uintptr(0),
			c_CodePorteurPS.ptr(),
			uintptr(NologSituation),
			uintptr(1),
			uintptr(unsafe.Pointer(&ZDonneesEntree[0])),
			uintptr(len(ZDonneesEntree)),
			uintptr(unsafe.Pointer(&bufferCount)),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	crOut = crIni
	return nil, crOut
}

// SSV_TermLIB - La fonction Terminer a pour objet de décharger de la mémoire du système les éléments chargés par la fonction Initialiser Librairie, qui ne sont plus utiles.
// unsigned short SSV_TermLIB(void)
func SSV_TermLIB() apicr.SsvCR {
	var cr apicr.SsvCR

	traceEnd := ctx.Trace("Ssv", "SSV_TermLIB", "", nil)
	defer func() { traceEnd(apicr.CrText(cr), nil) }()
	proc, crIni := ctx.GetProc("SSV_TermLIB")
	if crIni == 0 {

		cr = proc.Call0()

		return cr
	}
	cr = crIni
	return cr
}

// SSV_TraduireARL - La fonction Traduire ARL a pour objet d’interpréter tous les Accusés de Réception Logiques (ARL) contenus dans un fichier « retour » conforme à la norme NOEMIE.
// unsigned short SSV_TraduireARL(short NbZDonneesEntree,void** TZDonneesEntree,size_t* TTailleDonneesEntree,void** ZDonneesSortie,size_t* TTailleDonneesSortie)
func SSV_TraduireARL(ZDonneesEntree []byte) ([]byte, apicr.SsvCR) {
	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	traceEnd := ctx.Trace("Ssv", "SSV_TraduireARL", "", ZDonneesEntree)
	defer func() { traceEnd(apicr.CrText(crOut), binaireOut) }()
	proc, crIni := ctx.GetProc("SSV_TraduireARL")
	if crIni == 0 {
		// tableaux de 1 élément en entrée : un pointeur et une longueur
		ptrEntree := &ZDonneesEntree[0]
		tailleEntree := uintptr(len(ZDonneesEntree))
		var pinner runtime.Pinner
		pinner.Pin(ptrEntree)
		defer pinner.Unpin()

		cr = proc.Call5(
			uintptr(1),
			uintptr(unsafe.Pointer(&ptrEntree)),
			uintptr(unsafe.Pointer(&tailleEntree)),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	crOut = crIni
	return nil, crOut
}

// SSV_LibererZoneMem - La fonction Libérer Zone Mémoire a un rôle purement technique : elle permet de libérer une zone de mémoire du poste de travail précédemment allouée après exploitation des données qu’elle contient.
// void SSV_LibererZoneMem(void* ZDonneesEntree)
func SSV_LibererZoneMem(ptr *byte) {
	proc, crIni := ctx.GetProc("SSV_LibererZoneMem")
	if crIni == 0 {
		proc.Call1((uintptr(unsafe.Pointer(ptr))))
	}
}
