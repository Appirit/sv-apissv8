package apisrt3

/*
#include <stdlib.h>
*/
import "C"
import (
	"unsafe"

	"gitlab.pyxdev.fr/noyau/go-libs/apissv8.git/pkg/apicr"
	"gitlab.pyxdev.fr/noyau/go-libs/apissv8.git/pkg/apissv8"
)

// // SRT_InitLIB2 - La fonction STS_InitLIB2 a pour objet d’initialiser en mémoire toutes les données utiles au fonctionnement des STS, en particulier de charger le contenu des fichiers de tables externes.
// // unsigned short SRT_InitLIB2 (const char * pcRepSesamIni);
// func SRT_InitLIB2(pcRepSesamIni string) apicr.SsvCR {
// 	c_pcRepSesamIni := C.CString(pcRepSesamIni)
// 	defer C.free(unsafe.Pointer(c_pcRepSesamIni))

// 	var cr apicr.SsvCR

// 	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
// 		ctx.Logger.TraceStart("Srt", "SRT_InitLIB2", "", nil)
// 		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
// 			ctx.Logger.TraceEnd("Srt", "SRT_InitLIB2", "", nil, apicr.CrText(apicr.SsvCR(cr)), nil)
// 		}()
// 	}
// 	if ctx.GetProc("SRT_InitLIB2") {
// 	cr = apissv8.Call(uintptr(unsafe.Pointer(c_pcRepSesamIni)))

// 	return apicr.SsvCR(cr)
// }

// SRT_TermLIB - La fonction STS_TermLIB a pour objet de décharger la mémoire du système des éléments chargés par la fonction STS_InitLIB2.
// unsigned short SRT_TermLIB ( );
func SRT_TermLIB() apicr.SsvCR {
	var cr apicr.SsvCR

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Srt", "SRT_TermLIB", "", nil)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Srt", "SRT_TermLIB", "", nil, apicr.CrText(apicr.SsvCR(cr)), nil)
		}()
	}
	if ctx.GetProc("SRT_TermLIB") {
		cr = apissv8.Call0()
		return cr
	}
	return ctx.CrIni
}

// SRT_AllouerZoneMem - La fonction SRT_AllouerZoneMem permet de réserver une zone en mémoire vive pour l’alimenter avec des groupes de données attendus en entrée par une fonction de donnée ou de contrôle.
// unsigned short SRT_AllouerZoneMem ( void ** ZDonneesEntree,size_t TailleDonneesEntree );
func SRT_AllouerZoneMem(length int) ([]byte, apicr.SsvCR) {
	var bufferContent *byte
	var cr apicr.SsvCR

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "SRT_AllouerZoneMem", "", nil)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "SRT_AllouerZoneMem", "", nil, apicr.CrText(cr), nil)
		}()
	}
	if ctx.GetProc("SRT_AllouerZoneMem") {
		cr = apissv8.Call2(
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

// SRT_LibererZoneMem - La fonction SRT_LibererZoneMem permet de libérer toutes les zones de mémoire vive réservées par l’intermédiaire des SRT
// void SRT_LibererZoneMem ( void * ZDonneesEntree );
func SRT_LibererZoneMem(ptr *byte) {
	if ctx.GetProc("SRT_LibererZoneMem") {
		apissv8.Call1(uintptr(unsafe.Pointer(ptr)))
	}
}

// SRT_LireVersion - La fonction SRT_LireVersion permet de lire la version du référentiel électronique. Elle restitue cette information dans une zone de mémoire.fterm
// unsigned short SRT_LireVersion ( void ** ZDonneesSortie,size_t* TTailleDonneesSortie);
func SRT_LireVersion() ([]byte, apicr.SsvCR) {
	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Srt", "SRT_LireVersion", "", nil)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Srt", "SRT_LireVersion", "", nil, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("SRT_LireVersion") {
		cr = apissv8.Call2(
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)

		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	return nil, ctx.CrIni
}

// SRT_InitTrace - La fonction SRT_InitTrace permet d’activer le mode de fonctionnement «trace» prévu pour l’analyse des problèmes de mise en oeuvre des SRT par le support technique du GIE SESAM-Vitale.
// unsigned short SRT_InitTrace ( const char * NomFichier,const char * ModeOuverture,unsigned short Module,unsigned char Niveau );
func SRT_InitTrace(NomFichier string, ModeOuverture string, Module uint16, Niveau byte) apicr.SsvCR {
	c_NomFichier := C.CString(NomFichier)
	defer C.free(unsafe.Pointer(c_NomFichier))

	c_ModeOuverture := C.CString(ModeOuverture)
	defer C.free(unsafe.Pointer(c_ModeOuverture))

	var cr apicr.SsvCR

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Srt", "SRT_InitTrace", "", nil)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Srt", "SRT_InitTrace", "", nil, apicr.CrText(apicr.SsvCR(cr)), nil)
		}()
	}
	if ctx.GetProc("SRT_InitTrace") {
		cr = apissv8.Call4(
			uintptr(unsafe.Pointer(c_NomFichier)),
			uintptr(unsafe.Pointer(c_ModeOuverture)),
			uintptr(Module),
			uintptr(Niveau),
		)

		return cr
	}
	return ctx.CrIni
}

// SRT_SauvegarderReferentiel - La fonction SRT_SauvegarderReferentiel permet d’enregistrer dans le fichier modrefv2.srt les modifications apportées par le PS au référentiel électronique.
// unsigned short SRT_SauvegarderReferentiel ( const char * Commentaire );
func SRT_SauvegarderReferentiel(Commentaire string) apicr.SsvCR {
	c_Commentaire := C.CString(Commentaire)
	defer C.free(unsafe.Pointer(c_Commentaire))

	var cr apicr.SsvCR

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Srt", "SRT_SauvegarderReferentiel", "", nil)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Srt", "SRT_SauvegarderReferentiel", "", nil, apicr.CrText(apicr.SsvCR(cr)), nil)
		}()
	}
	if ctx.GetProc("SRT_SauvegarderReferentiel") {
		cr = apissv8.Call1(uintptr(unsafe.Pointer(c_Commentaire)))
		return cr
	}
	return apicr.SsvCR(cr)
}

// SRT_RechercherParMotCle - La fonction SRT_RechercherParMotCle permet de rechercher, dans l’image du référentiel électronique en mémoire vive, le code d’un ou plusieurs actes. Le critère de recherche de cette fonction est l’apparition d’un mot dans l’un des champs textuels rattachés à l’acte dans le référentiel électronique. Ce mot est appelé mot clé.
// unsigned short SRT_RechercherParMotCle ( const char * MotCle,unsigned long CadreRecherche,void ** ZDonneesSortie,size_t* TTailleDonneesSortie);
func SRT_RechercherParMotCle(MotCle string, CadreRecherche uint32) ([]byte, apicr.SsvCR) {
	c_MotCle := C.CString(MotCle)
	defer C.free(unsafe.Pointer(c_MotCle))

	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Srt", "SRT_RechercherParMotCle", "", nil)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Srt", "SRT_RechercherParMotCle", "", nil, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("SRT_RechercherParMotCle") {
		cr = apissv8.Call4(
			uintptr(unsafe.Pointer(c_MotCle)),
			uintptr(CadreRecherche),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)

		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	return nil, ctx.CrIni
}

// SRT_RechercherParFiltre - La fonction SRT_RechercherParFiltre permet de rechercher, dans l’image du référentiel électronique en mémoire vive, les codes des actes commençant par les mêmes caractères. Ces caractères sont appelés filtre.
// unsigned short SRT_RechercherParFiltre ( const char * Filtre,void ** ZDonneesSortie,size_t* TTailleDonneesSortie);
func SRT_RechercherParFiltre(Filtre string) ([]byte, apicr.SsvCR) {
	c_Filtre := C.CString(Filtre)
	defer C.free(unsafe.Pointer(c_Filtre))

	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Srt", "SRT_RechercherParFiltre", "", nil)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Srt", "SRT_RechercherParFiltre", "", nil, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("SRT_RechercherParFiltre") {
		cr = apissv8.Call3(
			uintptr(unsafe.Pointer(c_Filtre)),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)

		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	return nil, ctx.CrIni
}

// SRT_ConsulterDonnee - La fonction SRT_ConsulterDonnee permet de rechercher une information relative au code d’un acte ou à une donnée connexe du référentiel électronique.
// unsigned short SRT_ConsulterDonnee ( const char * Identifiant,const char * DateReference,void * ZDonneesEntree,size_t TailleDonneesEntree,void ** ZDonneesSortie,size_t* TTailleDonneesSortie);
func SRT_ConsulterDonnee(Identifiant string, DateReference string, ZDonneesEntree []byte) ([]byte, apicr.SsvCR) {
	c_Identifiant := C.CString(Identifiant)
	defer C.free(unsafe.Pointer(c_Identifiant))

	c_DateReference := C.CString(DateReference)
	defer C.free(unsafe.Pointer(c_DateReference))

	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Srt", "SRT_ConsulterDonnee", "", ZDonneesEntree)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Srt", "SRT_ConsulterDonnee", "", ZDonneesEntree, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("SRT_ConsulterDonnee") {
		cr = apissv8.Call6(
			uintptr(unsafe.Pointer(c_Identifiant)),
			uintptr(unsafe.Pointer(c_DateReference)),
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

// SRT_ModifierDonnee - La fonction SRT_ModifierDonnee permet de modifier voire d’ajouter une donnée dans le référentiel électronique. Seul le retour de la fonction permet de vérifier que la modification a été effectivement prise en compte :
// unsigned short SRT_ModifierDonnee ( const char * Identifiant,const char * DateEffet,void * ZDonneesEntree,size_t TailleDonneesEntree );
func SRT_ModifierDonnee(Identifiant string, DateEffet string, ZDonneesEntree []byte) apicr.SsvCR {
	c_Identifiant := C.CString(Identifiant)
	defer C.free(unsafe.Pointer(c_Identifiant))

	c_DateEffet := C.CString(DateEffet)
	defer C.free(unsafe.Pointer(c_DateEffet))

	var cr apicr.SsvCR

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Srt", "SRT_ModifierDonnee", "", ZDonneesEntree)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Srt", "SRT_ModifierDonnee", "", ZDonneesEntree, apicr.CrText(apicr.SsvCR(cr)), nil)
		}()
	}
	if ctx.GetProc("SRT_ModifierDonnee") {
		cr = apissv8.Call4(
			uintptr(unsafe.Pointer(c_Identifiant)),
			uintptr(unsafe.Pointer(c_DateEffet)),
			uintptr(unsafe.Pointer(&ZDonneesEntree[0])),
			uintptr(len(ZDonneesEntree)),
		)

		return cr
	}
	return ctx.CrIni
}

// SRT_AnnulerModification - La fonction SRT_AnnulerModification permet d’annuler une modification préalablement effectuée dans le référentiel électronique. Seul le retour de la fonction permet de vérifier que l’annulation a été effectivement prise en compte :
// unsigned short SRT_AnnulerModification ( const char * Identifiant,void * ZDonneesEntree,size_t TailleDonneesEntree );
func SRT_AnnulerModification(Identifiant string, ZDonneesEntree []byte) apicr.SsvCR {
	c_Identifiant := C.CString(Identifiant)
	defer C.free(unsafe.Pointer(c_Identifiant))

	var cr apicr.SsvCR

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Srt", "SRT_AnnulerModification", "", ZDonneesEntree)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Srt", "SRT_AnnulerModification", "", ZDonneesEntree, apicr.CrText(apicr.SsvCR(cr)), nil)
		}()
	}
	if ctx.GetProc("SRT_AnnulerModification") {
		cr = apissv8.Call3(
			uintptr(unsafe.Pointer(c_Identifiant)),
			uintptr(unsafe.Pointer(&ZDonneesEntree[0])),
			uintptr(len(ZDonneesEntree)),
		)
		return cr
	}
	return ctx.CrIni
}

// SRT_ControlerDonnees - La fonction SRT_ControlerDonnees permet de vérifier d’après la réglementation en vigueur :
// unsigned short SRT_ControlerDonnees ( const char * Identifiant,const char * DateReference,void * ZDonneesEntree,size_t TailleDonneesEntree,unsigned char * Resultat );
func SRT_ControlerDonnees(Identifiant string, DateReference string, ZDonneesEntree []byte) (byte, apicr.SsvCR) {
	c_Identifiant := C.CString(Identifiant)
	defer C.free(unsafe.Pointer(c_Identifiant))

	c_DateReference := C.CString(DateReference)
	defer C.free(unsafe.Pointer(c_DateReference))

	var cr apicr.SsvCR

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Srt", "SRT_ControlerDonnees", "", ZDonneesEntree)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Srt", "SRT_ControlerDonnees", "", ZDonneesEntree, apicr.CrText(apicr.SsvCR(cr)), nil)
		}()
	}
	if ctx.GetProc("SRT_ControlerDonnees") {
		resultat := byte(0)
		cr = apissv8.Call5(
			uintptr(unsafe.Pointer(c_Identifiant)),
			uintptr(unsafe.Pointer(c_DateReference)),
			uintptr(unsafe.Pointer(&ZDonneesEntree[0])),
			uintptr(len(ZDonneesEntree)),
			uintptr(unsafe.Pointer(&resultat)),
		)
		return resultat, cr
	}
	return 0, ctx.CrIni
}

// SRT_AppliquerRegle - La fonction SRT_AppliquerRegle permet d’appliquer des algorithmes (règles) déterminant la valeur d’informations entrant dans la constitution de la Facture, dans le respect de la réglementation et de la tarification définie par l’AMO.
// unsigned short SRT_AppliquerRegle ( const char * Identifiant,void * ZDonneesEntree,size_t TailleDonneesEntree,void ** ZDonneesSortie,size_t* TTailleDonneesSortie);
func SRT_AppliquerRegle(Identifiant string, ZDonneesEntree []byte) ([]byte, apicr.SsvCR) {
	c_Identifiant := C.CString(Identifiant)
	defer C.free(unsafe.Pointer(c_Identifiant))

	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Srt", "SRT_AppliquerRegle", "", ZDonneesEntree)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Srt", "SRT_AppliquerRegle", "", ZDonneesEntree, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("SRT_AppliquerRegle") {
		cr = apissv8.Call5(
			uintptr(unsafe.Pointer(c_Identifiant)),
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

// SRT_ControleComplet - La fonction SRT_ControleComplet permet de contrôler le respect de la réglementation et de la tarification définie par l’AMO sur la partie des données d’une Facture codée selon la CCAM (actes et déplacements associés), avant de mettre en forme cette dernière à l’aide des SSV.
// unsigned short SRT_ControleComplet ( void * ZDonneesEntree,size_t TailleDonneesEntree,void ** ZDonneesSortie,size_t* TTailleDonneesSortie);
func SRT_ControleComplet(ZDonneesEntree []byte) ([]byte, apicr.SsvCR) {
	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Srt", "SRT_ControleComplet", "", ZDonneesEntree)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Srt", "SRT_ControleComplet", "", ZDonneesEntree, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("SRT_ControleComplet") {
		cr = apissv8.Call4(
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
