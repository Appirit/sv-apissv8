package apissv8

/*
#include <stdlib.h>
#include "interop.h"
*/
import "C"
import (
	"unsafe"

	"gitlab.pyxdev.fr/noyau/go-libs/apissv8.git/pkg/apicr"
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

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_AjouterSignatureAssureFacture", "", ZDonneesEntree)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_AjouterSignatureAssureFacture", "", ZDonneesEntree, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("SSV_AjouterSignatureAssureFacture") {

		cr = Call4(
			uintptr(unsafe.Pointer(&ZDonneesEntree[0])),
			uintptr(len(ZDonneesEntree)),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	return nil, ctx.CrIni
}

// SSV_AllouerZoneMem - La fonction Allouer Zone Mémoire a un rôle purement technique : elle permet d’allouer, autrement dit de réserver une zone ou partie de la mémoire du poste de travail pour y écrire les données à passer en entrée d’un Service SESAM-Vitale.
// unsigned short SSV_AllouerZoneMem(void** ZDonneesEntree,size_t TailleDonneesEntree)
func SSV_AllouerZoneMem(length int) ([]byte, apicr.SsvCR) {
	var bufferContent *byte
	var cr apicr.SsvCR

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_AllouerZoneMem", "", nil)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_AllouerZoneMem", "", nil, apicr.CrText(cr), nil)
		}()
	}
	if ctx.GetProc("SSV_AllouerZoneMem") {
		cr = Call2(
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(length),
		)

		if cr == 0 {
			// retourne le buffer prêt à être utilisé en GO
			return unsafe.Slice((*byte)(unsafe.Pointer(bufferContent)), length), 0
		}
		return nil, cr
	}
	return nil, ctx.CrIni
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

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_CalculerHashFactureAssure", "", ZDonneesEntree)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_CalculerHashFactureAssure", "", ZDonneesEntree, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("SSV_CalculerHashFactureAssure") {

		cr = Call5(
			uintptr(unsafe.Pointer(c_NumSerie)),
			uintptr(unsafe.Pointer(&ZDonneesEntree[0])),
			uintptr(len(ZDonneesEntree)),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	return nil, ctx.CrIni
}

// SSV_ChargerAppli - Le progiciel de santé du poste de travail doit permettre au Professionnel de Santé de charger, sur le lecteur, une application ou de mettre à jour l’application déjà implémentée.
// unsigned short SSV_ChargerAppli(const char* NomRessourceLecteur,short NbZDonneesEntree,void** TZDonneesEntree,size_t* TTailleDonneesEntree)
func SSV_ChargerAppli(lecteur *LecteurCartes, ZDonneesEntree []byte) apicr.SsvCR {
	var cr apicr.SsvCR

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_ChargerAppli", "", ZDonneesEntree)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_ChargerAppli", "", ZDonneesEntree, apicr.CrText(cr), nil)
		}()
	}
	if ctx.GetProc("SSV_ChargerAppli") {

		cr = Call4(
			/*lecteur.NomRessourceLecteur*/ uintptr(0),
			uintptr(1),
			uintptr(unsafe.Pointer(&ZDonneesEntree[0])),
			uintptr(len(ZDonneesEntree)),
		)

		return cr
	}
	return ctx.CrIni
}

// SSV_ChargerDonneesTLA - Lors d’actes isolés, le Professionnel de Santé (PS) crée des Feuilles de Soins Electroniques (FSE) directement sur le TLA. Le TLA est alors déconnecté et entièrement autonome.
// unsigned short SSV_ChargerDonneesTLA(const char* NomRessourceLecteur,short NbZDonneesEntree,void** TZDonneesEntree,size_t* TTailleDonneesEntree)
func SSV_ChargerDonneesTLA(lecteur *LecteurCartes, ZDonneesEntree []byte) apicr.SsvCR {
	var cr apicr.SsvCR

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_ChargerDonneesTLA", "", ZDonneesEntree)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_ChargerDonneesTLA", "", ZDonneesEntree, apicr.CrText(cr), nil)
		}()
	}
	if ctx.GetProc("SSV_ChargerDonneesTLA") {

		cr = Call4(
			/*lecteur.NomRessourceLecteur*/ uintptr(0),
			uintptr(1),
			uintptr(unsafe.Pointer(&ZDonneesEntree[0])),
			uintptr(len(ZDonneesEntree)),
		)

		return cr
	}
	return ctx.CrIni
}

// SSV_ChargerFacturesPdT - Dans le cas d’actes en série (séance de kinésithérapie, série de piqûres, etc.), le Professionnel de Santé peut demander le règlement d’une partie ou de la totalité des actes.
// unsigned short SSV_ChargerFacturesPdT(const char* NomRessourceLecteur,const char* NumFact,short NbZDonneesEntree,void** TZDonneesEntree,size_t* TTailleDonneesEntree,short* NbZDonneesSortie,void** TZDonneesSortie,size_t* TTailleDonneesSortie)
func SSV_ChargerFacturesPdT(lecteur *LecteurCartes, NumFact string, ZDonneesEntree []byte) ([]byte, apicr.SsvCR) {
	c_NumFact := C.CString(NumFact)
	defer C.free(unsafe.Pointer(c_NumFact))

	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var bufferCount uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_ChargerFacturesPdT", "", ZDonneesEntree)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_ChargerFacturesPdT", "", ZDonneesEntree, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("SSV_ChargerFacturesPdT") {

		cr = Call8(
			/*lecteur.NomRessourceLecteur*/ uintptr(0),
			uintptr(unsafe.Pointer(c_NumFact)),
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
	return nil, ctx.CrIni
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

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_ChiffrerFacture", "", ZDonneesEntree)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_ChiffrerFacture", "", ZDonneesEntree, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("SSV_ChiffrerFacture") {

		cr = Call4(
			uintptr(unsafe.Pointer(&ZDonneesEntree[0])),
			uintptr(len(ZDonneesEntree)),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	return nil, ctx.CrIni
}

// SSV_DechargerBeneficiaires - Les données bénéficiaires sont mémorisées automatiquement par le TLA lors d’une création d’une Feuille de Soins Electronique (FSE).
// unsigned short SSV_DechargerBeneficiaires(const char* NomRessourcePS,const char* NomRessourceLecteur,const char* CodePorteurPS,const char* NumFact,short* NbZDonneesSortie,void** TZDonneesSortie,size_t* TTailleDonneesSortie)
func SSV_DechargerBeneficiaires(lecteur *LecteurCartes, CodePorteurPS string, NumFact string) ([]byte, apicr.SsvCR) {
	c_NomRessourcePS := C.CString(lecteur.NomRessourcePS)
	defer C.free(unsafe.Pointer(c_NomRessourcePS))

	c_CodePorteurPS := C.CString(CodePorteurPS)
	defer C.free(unsafe.Pointer(c_CodePorteurPS))

	c_NumFact := C.CString(NumFact)
	defer C.free(unsafe.Pointer(c_NumFact))

	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var bufferCount uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_DechargerBeneficiaires", "", nil)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_DechargerBeneficiaires", "", nil, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("SSV_DechargerBeneficiaires") {

		cr = Call7(
			uintptr(unsafe.Pointer(c_NomRessourcePS)),
			/*lecteur.NomRessourceLecteur*/ uintptr(0),
			uintptr(unsafe.Pointer(c_CodePorteurPS)),
			uintptr(unsafe.Pointer(c_NumFact)),
			uintptr(unsafe.Pointer(&bufferCount)),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	return nil, ctx.CrIni

}

// SSV_DechargerFSETLANC - La fonction Décharger FSE TLANC permet, lorsque le TLA est connecté au poste de travail, de récupérer une « image » non chiffrée (B2 non chiffrée) des FSE créées directement sur le TLA lors de visite et sécurisées.
// unsigned short SSV_DechargerFSETLANC(const char* NomRessourcePS,const char* NomRessourceLecteur,const char* CodePorteurPS,const char* NumFact,short* NbZDonneesSortie,void** TZDonneesSortie,size_t* TTailleDonneesSortie)
func SSV_DechargerFSETLANC(lecteur *LecteurCartes, CodePorteurPS string, NumFact string) ([]byte, apicr.SsvCR) {
	c_NomRessourcePS := C.CString(lecteur.NomRessourcePS)
	defer C.free(unsafe.Pointer(c_NomRessourcePS))

	c_CodePorteurPS := C.CString(CodePorteurPS)
	defer C.free(unsafe.Pointer(c_CodePorteurPS))

	c_NumFact := C.CString(NumFact)
	defer C.free(unsafe.Pointer(c_NumFact))

	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var bufferCount uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_DechargerFSETLANC", "", nil)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_DechargerFSETLANC", "", nil, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("SSV_DechargerFSETLANC") {

		cr = Call7(
			uintptr(unsafe.Pointer(c_NomRessourcePS)),
			/*lecteur.NomRessourceLecteur*/ uintptr(0),
			uintptr(unsafe.Pointer(c_CodePorteurPS)),
			uintptr(unsafe.Pointer(c_NumFact)),
			uintptr(unsafe.Pointer(&bufferCount)),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	return nil, ctx.CrIni
}

// SSV_DechargerFacturesPdT - Une FSE ou une DRE créée sur le Poste de Travail (PdT) et chargée dans le TLA, doit être sécurisée au domicile de l’assuré. La sécurisation se fait en présence de la CPS et de la carte Vitale du bénéficiaire
// unsigned short SSV_DechargerFacturesPdT(const char* NomRessourcePS,const char* NomRessourceLecteur,const char* CodePorteurPS,const char* NumFact,short NbZDonneesEntree,void** TZDonneesEntree,size_t* TTailleDonneesEntree,short* NbZDonneesSortie,void** TZDonneesSortie,size_t* TTailleDonneesSortie)
func SSV_DechargerFacturesPdT(lecteur *LecteurCartes, CodePorteurPS string, NumFact string, ZDonneesEntree []byte) ([]byte, apicr.SsvCR) {
	c_NomRessourcePS := C.CString(lecteur.NomRessourcePS)
	defer C.free(unsafe.Pointer(c_NomRessourcePS))

	c_CodePorteurPS := C.CString(CodePorteurPS)
	defer C.free(unsafe.Pointer(c_CodePorteurPS))

	c_NumFact := C.CString(NumFact)
	defer C.free(unsafe.Pointer(c_NumFact))

	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var bufferCount uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_DechargerFacturesPdT", "", ZDonneesEntree)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_DechargerFacturesPdT", "", ZDonneesEntree, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("SSV_DechargerFacturesPdT") {

		cr = Call10(
			uintptr(unsafe.Pointer(c_NomRessourcePS)),
			/*lecteur.NomRessourceLecteur*/ uintptr(0),
			uintptr(unsafe.Pointer(c_CodePorteurPS)),
			uintptr(unsafe.Pointer(c_NumFact)),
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
	return nil, ctx.CrIni
}

// SSV_EffacerTLA - Le progiciel du poste de travail est le seul outil qui gère le chargement et le déchargement de la mémoire du TLA. C’est à lui que revient la gestion de la suppression des données mémorisées dans le TLA.
// unsigned short SSV_EffacerTLA(const char* NomRessourcePS,const char* NomRessourceLecteur,const char* CodePorteurPS,const char* NumFact,const char* TypeDonnee)
func SSV_EffacerTLA(lecteur *LecteurCartes, CodePorteurPS string, NumFact string, TypeDonnee string) apicr.SsvCR {
	c_NomRessourcePS := C.CString(lecteur.NomRessourcePS)
	defer C.free(unsafe.Pointer(c_NomRessourcePS))

	c_CodePorteurPS := C.CString(CodePorteurPS)
	defer C.free(unsafe.Pointer(c_CodePorteurPS))

	c_NumFact := C.CString(NumFact)
	defer C.free(unsafe.Pointer(c_NumFact))

	c_TypeDonnee := C.CString(TypeDonnee)
	defer C.free(unsafe.Pointer(c_TypeDonnee))

	var cr apicr.SsvCR

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_EffacerTLA", "", nil)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_EffacerTLA", "", nil, apicr.CrText(cr), nil)
		}()
	}
	if ctx.GetProc("SSV_EffacerTLA") {

		cr = Call5(
			uintptr(unsafe.Pointer(c_NomRessourcePS)),
			/*lecteur.NomRessourceLecteur*/ uintptr(0),
			uintptr(unsafe.Pointer(c_CodePorteurPS)),
			uintptr(unsafe.Pointer(c_NumFact)),
			uintptr(unsafe.Pointer(c_TypeDonnee)),
		)

		return cr
	}
	return ctx.CrIni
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

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_FormaterFactures", "", ZDonneesEntree)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_FormaterFactures", "", ZDonneesEntree, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("SSV_FormaterFactures") {

		cr = Call7(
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
	return nil, ctx.CrIni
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

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_FormaterFichier", "", ZDonneesEntree)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_FormaterFichier", "", ZDonneesEntree, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("SSV_FormaterFichier") {

		cr = Call4(
			uintptr(unsafe.Pointer(&ZDonneesEntree[0])),
			uintptr(len(ZDonneesEntree)),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	return nil, ctx.CrIni
}

// SSV_FormaterLot - La fonction Formater Lot a pour objet de constituer des lots formatés conformément à la norme d’échange attendue par l’Assurance Maladie Obligatoire, à partir des Feuilles de Soins Electroniques ou de Demande de Remboursement Electroniques fournies par la fonction Signer Facture CPS ou Sécuriser Facture.
// unsigned short SSV_FormaterLot(short NbZDonneesEntree,void** TZDonneesEntree,size_t* TTailleDonneesEntree,short* NbZDonneesSortie,void** TZDonneesSortie,size_t* TTailleDonneesSortie)
func SSV_FormaterLot(content []byte) ([]byte, apicr.SsvCR) {
	// constitution du tableau en entrée, qui se limite à un seul élément donc un simple pointeur
	PtrContentData := uintptr(unsafe.Pointer(&content[0]))
	// il faut un pointeur sur la longueur (tableau de 1)
	PtrContentSize := len(content)

	// binaire en sortie
	var resultC_Content *byte
	var resultC_Size uintptr
	var resultCount uintptr = 1 // on fourni un seul conteneur
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_FormaterLot", "", content)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_FormaterLot", "", content, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("SSV_FormaterLot") {

		cr = Call6(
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
	return nil, ctx.CrIni
}

// SSV_IdentifierTLA - A chaque nouvelle connexion d’un TLA avec le poste de travail, le progiciel de santé doit appeler la fonction Identifier TLA
// unsigned short SSV_IdentifierTLA(const char* NomRessourceLecteur,const char* NumVersionCDC,void** ZDonneesSortie,size_t* TTailleDonneesSortie)
func SSV_IdentifierTLA(lecteur *LecteurCartes, NumVersionCDC string) ([]byte, apicr.SsvCR) {
	c_NumVersionCDC := C.CString(NumVersionCDC)
	defer C.free(unsafe.Pointer(c_NumVersionCDC))

	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_IdentifierTLA", "", nil)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_IdentifierTLA", "", nil, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("SSV_IdentifierTLA") {

		cr = Call4(
			/*lecteur.NomRessourceLecteur*/ uintptr(0),
			uintptr(unsafe.Pointer(c_NumVersionCDC)),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	return nil, ctx.CrIni
}

// SSV_InitLIB2 - La fonction Initialiser Librairie a pour objet de charger et d’initialiser dans la mémoire du système :
// unsigned short SSV_InitLIB2(const char* pcRepSesamIni)
func SSV_InitLIB2(pcRepSesamIni string) apicr.SsvCR {
	c_pcRepSesamIni := C.CString(pcRepSesamIni)
	defer C.free(unsafe.Pointer(c_pcRepSesamIni))

	var cr apicr.SsvCR

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_InitLIB2", "", nil)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_InitLIB2", "", nil, apicr.CrText(cr), nil)
		}()
	}
	if ctx.GetProc("SSV_InitLIB2") {

		cr = Call1(uintptr(unsafe.Pointer(c_pcRepSesamIni)))

		return cr
	}
	return ctx.CrIni
}

// SSV_InitTrace - La fonction Initialiser Trace a pour objet de permettre l’activation du « mode trace ». Ce mode de fonctionnement est prévu pour permettre à l’assistance technique du GIE SESAM-Vitale d’analyser les problèmes de mise en oeuvre des Services SESAM-Vitale, notamment lorsque une fonction retourne un code d’erreur de valeur hexadécimale supérieure à FF00.
// unsigned short SSV_InitTrace(char* NomFichier,char* ModeOuverture,unsigned short Module,unsigned char Niveau)
func SSV_InitTrace(NomFichier string, ModeOuverture string, Module uint16, Niveau byte) apicr.SsvCR {
	c_NomFichier := C.CString(NomFichier)
	defer C.free(unsafe.Pointer(c_NomFichier))

	c_ModeOuverture := C.CString(ModeOuverture)
	defer C.free(unsafe.Pointer(c_ModeOuverture))

	var cr apicr.SsvCR

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_InitTrace", "", nil)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_InitTrace", "", nil, apicr.CrText(cr), nil)
		}()
	}
	if ctx.GetProc("SSV_InitTrace") {

		cr = Call4(
			uintptr(unsafe.Pointer(c_NomFichier)),
			uintptr(unsafe.Pointer(c_ModeOuverture)),
			uintptr(Module),
			uintptr(Niveau),
		)

		return cr
	}
	return ctx.CrIni
}

// SSV_LireCartePS - La fonction Lire Carte PS a pour objet de restituer au progiciel de santé l’ensemble des informations situées sur la Carte du Professionnel de Santé (CPS) et nécessaires à l’élaboration d’une Feuille de Soins Electronique (FSE).
// unsigned short SSV_LireCartePS(const char* NomRessourcePS, const char* NomRessourceLecteur, const char* CodePorteurPS, void** ZDonneesSortie, size_t* TTailleDonneesSortie)
func SSV_LireCartePS(lecteur *LecteurCartes, CodePorteurPS string) ([]byte, apicr.SsvCR) {
	var c_NomRessourcePS *C.char
	if lecteur != nil {
		c_NomRessourcePS := C.CString(lecteur.NomRessourcePS)
		defer C.free(unsafe.Pointer(c_NomRessourcePS))
	}

	c_CodePorteurPS := C.CString(CodePorteurPS)
	defer C.free(unsafe.Pointer(c_CodePorteurPS))

	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_LireCartePS", "", nil)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_LireCartePS", "", nil, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("SSV_LireCartePS") {

		cr = Call5(
			uintptr(unsafe.Pointer(c_NomRessourcePS)),
			/*lecteur.NomRessourceLecteur*/ uintptr(0),
			uintptr(unsafe.Pointer(c_CodePorteurPS)),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	return nil, ctx.CrIni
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

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_LireConfig", "", nil)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_LireConfig", "", nil, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("SSV_LireConfig") {

		cr = Call2(
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	if ctx.CrIni == 0 {
		ctx.CrIni = 1 // erreur au chargement des DLL, Cf LastError()
	}

	return nil, ctx.CrIni
}

// SSV_LireDateLecteur - La fonction Lire Date Lecteur a pour objet de restituer la date courante gérée par le lecteur de cartes à puce : elle permet de vérifier que cette date est bien à jour. En effet, si sa date courante n’est pas à jour, le lecteur risque de refuser la Carte du Professionnel de Santé (CPS) car il se réfère à cette date pour déterminer si la CPS est valide ou non. Dans ce cas, la fonction Mettre à jour Date Lecteur, documentée au paragraphe suivant, permet de rectifier cette date.
// unsigned short SSV_LireDateLecteur(const char* NomRessourceLecteur,char* DateHeure)
func SSV_LireDateLecteur(lecteur *LecteurCartes, DateHeure string) apicr.SsvCR {
	c_DateHeure := C.CString(DateHeure)
	defer C.free(unsafe.Pointer(c_DateHeure))

	var cr apicr.SsvCR

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_LireDateLecteur", "", nil)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_LireDateLecteur", "", nil, apicr.CrText(cr), nil)
		}()
	}
	if ctx.GetProc("SSV_LireDateLecteur") {

		cr = Call2(
			/*lecteur.NomRessourceLecteur*/ uintptr(0),
			uintptr(unsafe.Pointer(c_DateHeure)),
		)

		return cr
	}
	return ctx.CrIni
}

// SSV_LireDroitsVitale - La fonction Lire Droits Vitale restitue au progiciel de santé l’ensemble des informations inscrites dans une carte Vitale et nécessaires à l’élaboration d’une Facture (FSE ou/et DRE), ainsi que les périodes de droits à l’assurance maladie. Cette fonction restitue également le N° de série de la carte Vitale.
// unsigned short SSV_LireDroitsVitale(const char* NomRessourcePS,const char* NomRessourceLecteur,const char* CodePorteurPS,const char* DateConsultation,void** ZDonneesSortie,size_t* TTailleDonneesSortie)
func SSV_LireDroitsVitale(lecteur *LecteurCartes, CodePorteurPS string, DateConsultation string) ([]byte, apicr.SsvCR) {
	var c_NomRessourcePS, c_NomRessourceVitale *C.char
	if lecteur != nil {
		c_NomRessourcePS := C.CString(lecteur.NomRessourcePS)
		defer C.free(unsafe.Pointer(c_NomRessourcePS))
		c_NomRessourceVitale := C.CString(lecteur.NomRessourceVitale)
		defer C.free(unsafe.Pointer(c_NomRessourceVitale))
	}

	c_CodePorteurPS := C.CString(CodePorteurPS)
	defer C.free(unsafe.Pointer(c_CodePorteurPS))

	c_DateConsultation := C.CString(DateConsultation)
	defer C.free(unsafe.Pointer(c_DateConsultation))

	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_LireDroitsVitale", "", nil)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_LireDroitsVitale", "", nil, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("SSV_LireDroitsVitale") {

		cr = Call6(
			uintptr(unsafe.Pointer(c_NomRessourcePS)),
			uintptr(unsafe.Pointer(c_NomRessourceVitale)),
			uintptr(unsafe.Pointer(c_CodePorteurPS)),
			uintptr(unsafe.Pointer(c_DateConsultation)),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	return nil, ctx.CrIni
}

// SSV_MajDateLecteur - La fonction Mettre à jour Date Lecteur a pour objet de mettre à jour la date courante gérée par le lecteur de cartes à puce sans imposer sa saisie sur son clavier11 : elle permet au progiciel de santé de rectifier cette date lorsqu’elle n’est pas à jour. En effet, dans ce cas, le lecteur risque de refuser la Carte du Professionnel de Santé (CPS) car il se réfère à sa date courante pour déterminer si la CPS est valide ou non.
// unsigned short SSV_MajDateLecteur(const char* NomRessourceLecteur,const char* DateHeure)
func SSV_MajDateLecteur(lecteur *LecteurCartes, DateHeure string) apicr.SsvCR {
	c_DateHeure := C.CString(DateHeure)
	defer C.free(unsafe.Pointer(c_DateHeure))

	var cr apicr.SsvCR

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_MajDateLecteur", "", nil)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_MajDateLecteur", "", nil, apicr.CrText(cr), nil)
		}()
	}
	if ctx.GetProc("SSV_MajDateLecteur") {

		cr = Call2(
			/*lecteur.NomRessourceLecteur*/ uintptr(0),
			uintptr(unsafe.Pointer(c_DateHeure)),
		)

		return cr
	}
	return ctx.CrIni
}

// SSV_SecuriserFacture - La fonction Sécuriser Facture permet de sécuriser par une carte CPS une Feuille de Soins Electronique (FSE) ou une Demande de Remboursement Electronique (DRE) préalablement et partiellement sécurisée dans un TLA en visite, en présence d’une carte Vitale.
// unsigned short SSV_SecuriserFacture(const char* NomRessourcePS,const char* NomRessourceLecteur,const char* CodePorteurPS,char NologSituation,const char* NumFact,void* ZDonneesEntree,size_t TailleDonneesEntree,void** ZDonneesSortie,size_t* TTailleDonneesSortie)
func SSV_SecuriserFacture(lecteur *LecteurCartes, CodePorteurPS string, NologSituation byte, NumFact string, ZDonneesEntree []byte) ([]byte, apicr.SsvCR) {
	var c_NomRessourcePS *C.char
	if lecteur != nil {
		c_NomRessourcePS := C.CString(lecteur.NomRessourcePS)
		defer C.free(unsafe.Pointer(c_NomRessourcePS))
	}

	c_CodePorteurPS := C.CString(CodePorteurPS)
	defer C.free(unsafe.Pointer(c_CodePorteurPS))

	c_NumFact := C.CString(NumFact)
	defer C.free(unsafe.Pointer(c_NumFact))

	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_SecuriserFacture", "", ZDonneesEntree)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_SecuriserFacture", "", ZDonneesEntree, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("SSV_SecuriserFacture") {

		cr = Call9(
			uintptr(unsafe.Pointer(c_NomRessourcePS)),
			/*lecteur.NomRessourceLecteur*/ uintptr(0),
			uintptr(unsafe.Pointer(c_CodePorteurPS)),
			uintptr(NologSituation),
			uintptr(unsafe.Pointer(c_NumFact)),
			uintptr(unsafe.Pointer(&ZDonneesEntree[0])),
			uintptr(len(ZDonneesEntree)),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	return nil, ctx.CrIni
}

// SSV_SignerFactureCPS - Une fois chiffrée, la Facture doit être signée via la carte CPS : la signature d’une Facture sollicite alors la fonction Signer Facture CPS des Services SESAMVitale décrite ci-dessous.
// unsigned short SSV_SignerFactureCPS(const char* NomRessourcePS,const char* NomRessourceLecteur,const char* CodePorteurPS,const char* NologSituation,(void* ZDonneesEntree,size_t TailleDonneesEntree,void** ZDonneesSortie,size_t* TTailleDonneesSortie)
func SSV_SignerFactureCPS(lecteur *LecteurCartes, CodePorteurPS string, NologSituation byte, ZDonneesEntree []byte) ([]byte, apicr.SsvCR) {
	var c_NomRessourcePS *C.char
	if lecteur != nil {
		c_NomRessourcePS := C.CString(lecteur.NomRessourcePS)
		defer C.free(unsafe.Pointer(c_NomRessourcePS))
	}

	c_CodePorteurPS := C.CString(CodePorteurPS)
	defer C.free(unsafe.Pointer(c_CodePorteurPS))

	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_SignerFactureCPS", "", ZDonneesEntree)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_SignerFactureCPS", "", ZDonneesEntree, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("SSV_SignerFactureCPS") {

		cr = Call8(
			uintptr(unsafe.Pointer(c_NomRessourcePS)),
			/*lecteur.NomRessourceLecteur*/ uintptr(0),
			uintptr(unsafe.Pointer(c_CodePorteurPS)),
			uintptr(NologSituation),
			uintptr(unsafe.Pointer(&ZDonneesEntree[0])),
			uintptr(len(ZDonneesEntree)),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	return nil, ctx.CrIni
}

// SSV_SignerFactureVitale - Une fois chiffrée, la Facture doit être signée
// unsigned short SSV_SignerFactureVitale(const char* NomRessourceVitale,void* ZDonneesEntree,size_t TailleDonneesEntree,void** ZDonneesSortie,size_t* TTailleDonneesSortie)
func SSV_SignerFactureVitale(lecteur *LecteurCartes, ZDonneesEntree []byte) ([]byte, apicr.SsvCR) {
	var c_NomRessourceVitale *C.char
	if lecteur != nil {
		c_NomRessourceVitale := C.CString(lecteur.NomRessourceVitale)
		defer C.free(unsafe.Pointer(c_NomRessourceVitale))
	}

	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_SignerFactureVitale", "", ZDonneesEntree)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_SignerFactureVitale", "", ZDonneesEntree, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("SSV_SignerFactureVitale") {

		cr = Call5(
			uintptr(unsafe.Pointer(c_NomRessourceVitale)),
			uintptr(unsafe.Pointer(&ZDonneesEntree[0])),
			uintptr(len(ZDonneesEntree)),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	return nil, ctx.CrIni
}

// SSV_SignerLotCPS - Une fois formaté, le lot de Factures doit être signé via la carte CPS : la signature d’un lot de Factures sollicite alors la fonction Signer Lot CPS des Services SESAM-Vitale décrite ci-dessous.
// unsigned short SSV_SignerLotCPS(const char* NomRessourcePS,const char* NomRessourceLecteur,const char* CodePorteurPS,char NologSituation,(short NbZDonneesEntree,void* TZDonneesEntree,size_t TTailleDonneesEntree,short* NbZDonneesSortie,void** TZDonneesSortie,size_t* TTailleDonneesSortie)
func SSV_SignerLotCPS(lecteur *LecteurCartes, CodePorteurPS string, NologSituation byte, ZDonneesEntree []byte) ([]byte, apicr.SsvCR) {
	var c_NomRessourcePS *C.char
	if lecteur != nil {
		c_NomRessourcePS := C.CString(lecteur.NomRessourcePS)
		defer C.free(unsafe.Pointer(c_NomRessourcePS))
	}

	c_CodePorteurPS := C.CString(CodePorteurPS)
	defer C.free(unsafe.Pointer(c_CodePorteurPS))

	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var bufferCount uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_SignerLotCPS", "", ZDonneesEntree)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_SignerLotCPS", "", ZDonneesEntree, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("SSV_SignerLotCPS") {

		cr = Call10(
			uintptr(unsafe.Pointer(c_NomRessourcePS)),
			/*lecteur.NomRessourceLecteur*/ uintptr(0),
			uintptr(unsafe.Pointer(c_CodePorteurPS)),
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
	return nil, ctx.CrIni
}

// SSV_TermLIB - La fonction Terminer a pour objet de décharger de la mémoire du système les éléments chargés par la fonction Initialiser Librairie, qui ne sont plus utiles.
// unsigned short SSV_TermLIB(void)
func SSV_TermLIB() apicr.SsvCR {
	var cr apicr.SsvCR

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_TermLIB", "", nil)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_TermLIB", "", nil, apicr.CrText(cr), nil)
		}()
	}
	if ctx.GetProc("SSV_TermLIB") {

		cr = Call0()

		return cr
	}
	return ctx.CrIni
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

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_TraduireARL", "", ZDonneesEntree)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_TraduireARL", "", ZDonneesEntree, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("SSV_TraduireARL") {
		cr = Call5(
			uintptr(1),
			uintptr(unsafe.Pointer(&ZDonneesEntree[0])),
			uintptr(len(ZDonneesEntree)),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	return nil, ctx.CrIni
}

// SSV_TraduireFSE - La fonction Traduire FSE s’applique à une FSE créée sur le TLA, et déchargée sur le poste de travail par la fonction Décharger FSE créées sur TLA
// unsigned short SSV_TraduireFSE(void* ZDonneesEntree,size_t TailleDonneesEntree,void** ZDonneesSortie,size_t* TTailleDonneesSortie)
func SSV_TraduireFSE(ZDonneesEntree []byte) ([]byte, apicr.SsvCR) {
	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SSV_TraduireFSE", "", ZDonneesEntree)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SSV_TraduireFSE", "", ZDonneesEntree, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("SSV_TraduireFSE") {
		cr = Call4(
			uintptr(unsafe.Pointer(&ZDonneesEntree[0])),
			uintptr(len(ZDonneesEntree)),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	return nil, ctx.CrIni
}

// SSV_LibererZoneMem - La fonction Libérer Zone Mémoire a un rôle purement technique : elle permet de libérer une zone de mémoire du poste de travail précédemment allouée après exploitation des données qu’elle contient.
// void SSV_LibererZoneMem(void* ZDonneesEntree)
func SSV_LibererZoneMem(ptr *byte) {
	if ctx.GetProc("SSV_LibererZoneMem") {
		Call1((uintptr(unsafe.Pointer(ptr))))
	}
}
