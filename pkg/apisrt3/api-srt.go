package apisrt3

/*
#include <stdlib.h>
*/
import "C"
import (
	"unsafe"

	"github.com/Appirit/sv-apissv9.git/pkg/apicr"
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
// 	cr = apissv9.Call(uintptr(unsafe.Pointer(c_pcRepSesamIni)))

// 	return apicr.SsvCR(cr)
// }

// SRT_TermLIB - La fonction STS_TermLIB a pour objet de décharger la mémoire du système des éléments chargés par la fonction STS_InitLIB2.
// unsigned short SRT_TermLIB ( );
func SRT_TermLIB() apicr.SsvCR {
	var cr apicr.SsvCR

	traceEnd := ctx.Trace("Srt", "SRT_TermLIB", "", nil)
	defer func() { traceEnd(apicr.CrText(apicr.SsvCR(cr)), nil) }()
	proc, crIni := ctx.GetProc("SRT_TermLIB")
	if crIni == 0 {
		cr = proc.Call0()
		return cr
	}
	cr = crIni
	return cr
}

// SRT_AllouerZoneMem - La fonction SRT_AllouerZoneMem permet de réserver une zone en mémoire vive pour l’alimenter avec des groupes de données attendus en entrée par une fonction de donnée ou de contrôle.
// unsigned short SRT_AllouerZoneMem ( void ** ZDonneesEntree,size_t TailleDonneesEntree );
func SRT_AllouerZoneMem(length int) ([]byte, apicr.SsvCR) {
	var bufferContent *byte
	var cr apicr.SsvCR

	traceEnd := ctx.Trace("Ssv", "SRT_AllouerZoneMem", "", nil)
	defer func() { traceEnd(apicr.CrText(cr), nil) }()
	proc, crIni := ctx.GetProc("SRT_AllouerZoneMem")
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

// SRT_LibererZoneMem - La fonction SRT_LibererZoneMem permet de libérer toutes les zones de mémoire vive réservées par l’intermédiaire des SRT
// void SRT_LibererZoneMem ( void * ZDonneesEntree );
func SRT_LibererZoneMem(ptr *byte) {
	proc, crIni := ctx.GetProc("SRT_LibererZoneMem")
	if crIni == 0 {
		proc.Call1(uintptr(unsafe.Pointer(ptr)))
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

	traceEnd := ctx.Trace("Srt", "SRT_LireVersion", "", nil)
	defer func() { traceEnd(apicr.CrText(crOut), binaireOut) }()
	proc, crIni := ctx.GetProc("SRT_LireVersion")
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

// SRT_InitTrace - La fonction SRT_InitTrace permet d’activer le mode de fonctionnement «trace» prévu pour l’analyse des problèmes de mise en oeuvre des SRT par le support technique du GIE SESAM-Vitale.
// unsigned short SRT_InitTrace ( const char * NomFichier,const char * ModeOuverture,unsigned short Module,unsigned char Niveau );
func SRT_InitTrace(NomFichier string, ModeOuverture string, Module uint16, Niveau byte) apicr.SsvCR {
	c_NomFichier := C.CString(NomFichier)
	defer C.free(unsafe.Pointer(c_NomFichier))

	c_ModeOuverture := C.CString(ModeOuverture)
	defer C.free(unsafe.Pointer(c_ModeOuverture))

	var cr apicr.SsvCR

	traceEnd := ctx.Trace("Srt", "SRT_InitTrace", "", nil)
	defer func() { traceEnd(apicr.CrText(apicr.SsvCR(cr)), nil) }()
	proc, crIni := ctx.GetProc("SRT_InitTrace")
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

// SRT_SauvegarderReferentiel - La fonction SRT_SauvegarderReferentiel permet d’enregistrer dans le fichier modrefv2.srt les modifications apportées par le PS au référentiel électronique.
// unsigned short SRT_SauvegarderReferentiel ( const char * Commentaire );
func SRT_SauvegarderReferentiel(Commentaire string) apicr.SsvCR {
	c_Commentaire := C.CString(Commentaire)
	defer C.free(unsafe.Pointer(c_Commentaire))

	var cr apicr.SsvCR

	traceEnd := ctx.Trace("Srt", "SRT_SauvegarderReferentiel", "", nil)
	defer func() { traceEnd(apicr.CrText(apicr.SsvCR(cr)), nil) }()
	proc, crIni := ctx.GetProc("SRT_SauvegarderReferentiel")
	if crIni == 0 {
		cr = proc.Call1(uintptr(unsafe.Pointer(c_Commentaire)))
		return cr
	}
	cr = crIni
	return cr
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

	traceEnd := ctx.Trace("Srt", "SRT_RechercherParMotCle", "", nil)
	defer func() { traceEnd(apicr.CrText(crOut), binaireOut) }()
	proc, crIni := ctx.GetProc("SRT_RechercherParMotCle")
	if crIni == 0 {
		cr = proc.Call4(
			uintptr(unsafe.Pointer(c_MotCle)),
			uintptr(CadreRecherche),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)

		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	crOut = crIni
	return nil, crOut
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

	traceEnd := ctx.Trace("Srt", "SRT_RechercherParFiltre", "", nil)
	defer func() { traceEnd(apicr.CrText(crOut), binaireOut) }()
	proc, crIni := ctx.GetProc("SRT_RechercherParFiltre")
	if crIni == 0 {
		cr = proc.Call3(
			uintptr(unsafe.Pointer(c_Filtre)),
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)

		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	crOut = crIni
	return nil, crOut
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

	traceEnd := ctx.Trace("Srt", "SRT_ConsulterDonnee", "", ZDonneesEntree)
	defer func() { traceEnd(apicr.CrText(crOut), binaireOut) }()
	proc, crIni := ctx.GetProc("SRT_ConsulterDonnee")
	if crIni == 0 {
		cr = proc.Call6(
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
	crOut = crIni
	return nil, crOut
}

// SRT_ModifierDonnee - La fonction SRT_ModifierDonnee permet de modifier voire d’ajouter une donnée dans le référentiel électronique. Seul le retour de la fonction permet de vérifier que la modification a été effectivement prise en compte :
// unsigned short SRT_ModifierDonnee ( const char * Identifiant,const char * DateEffet,void * ZDonneesEntree,size_t TailleDonneesEntree );
func SRT_ModifierDonnee(Identifiant string, DateEffet string, ZDonneesEntree []byte) apicr.SsvCR {
	c_Identifiant := C.CString(Identifiant)
	defer C.free(unsafe.Pointer(c_Identifiant))

	c_DateEffet := C.CString(DateEffet)
	defer C.free(unsafe.Pointer(c_DateEffet))

	var cr apicr.SsvCR

	traceEnd := ctx.Trace("Srt", "SRT_ModifierDonnee", "", ZDonneesEntree)
	defer func() { traceEnd(apicr.CrText(apicr.SsvCR(cr)), nil) }()
	proc, crIni := ctx.GetProc("SRT_ModifierDonnee")
	if crIni == 0 {
		cr = proc.Call4(
			uintptr(unsafe.Pointer(c_Identifiant)),
			uintptr(unsafe.Pointer(c_DateEffet)),
			uintptr(unsafe.Pointer(&ZDonneesEntree[0])),
			uintptr(len(ZDonneesEntree)),
		)

		return cr
	}
	cr = crIni
	return cr
}

// SRT_AnnulerModification - La fonction SRT_AnnulerModification permet d’annuler une modification préalablement effectuée dans le référentiel électronique. Seul le retour de la fonction permet de vérifier que l’annulation a été effectivement prise en compte :
// unsigned short SRT_AnnulerModification ( const char * Identifiant,void * ZDonneesEntree,size_t TailleDonneesEntree );
func SRT_AnnulerModification(Identifiant string, ZDonneesEntree []byte) apicr.SsvCR {
	c_Identifiant := C.CString(Identifiant)
	defer C.free(unsafe.Pointer(c_Identifiant))

	var cr apicr.SsvCR

	traceEnd := ctx.Trace("Srt", "SRT_AnnulerModification", "", ZDonneesEntree)
	defer func() { traceEnd(apicr.CrText(apicr.SsvCR(cr)), nil) }()
	proc, crIni := ctx.GetProc("SRT_AnnulerModification")
	if crIni == 0 {
		cr = proc.Call3(
			uintptr(unsafe.Pointer(c_Identifiant)),
			uintptr(unsafe.Pointer(&ZDonneesEntree[0])),
			uintptr(len(ZDonneesEntree)),
		)
		return cr
	}
	cr = crIni
	return cr
}

// SRT_ControlerDonnees - La fonction SRT_ControlerDonnees permet de vérifier d’après la réglementation en vigueur :
// unsigned short SRT_ControlerDonnees ( const char * Identifiant,const char * DateReference,void * ZDonneesEntree,size_t TailleDonneesEntree,unsigned char * Resultat );
func SRT_ControlerDonnees(Identifiant string, DateReference string, ZDonneesEntree []byte) (byte, apicr.SsvCR) {
	c_Identifiant := C.CString(Identifiant)
	defer C.free(unsafe.Pointer(c_Identifiant))

	c_DateReference := C.CString(DateReference)
	defer C.free(unsafe.Pointer(c_DateReference))

	var cr apicr.SsvCR

	traceEnd := ctx.Trace("Srt", "SRT_ControlerDonnees", "", ZDonneesEntree)
	defer func() { traceEnd(apicr.CrText(apicr.SsvCR(cr)), nil) }()
	proc, crIni := ctx.GetProc("SRT_ControlerDonnees")
	if crIni == 0 {
		resultat := byte(0)
		cr = proc.Call5(
			uintptr(unsafe.Pointer(c_Identifiant)),
			uintptr(unsafe.Pointer(c_DateReference)),
			uintptr(unsafe.Pointer(&ZDonneesEntree[0])),
			uintptr(len(ZDonneesEntree)),
			uintptr(unsafe.Pointer(&resultat)),
		)
		return resultat, cr
	}
	cr = crIni
	return 0, cr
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

	traceEnd := ctx.Trace("Srt", "SRT_AppliquerRegle", "", ZDonneesEntree)
	defer func() { traceEnd(apicr.CrText(crOut), binaireOut) }()
	proc, crIni := ctx.GetProc("SRT_AppliquerRegle")
	if crIni == 0 {
		cr = proc.Call5(
			uintptr(unsafe.Pointer(c_Identifiant)),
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

// SRT_ControleComplet - La fonction SRT_ControleComplet permet de contrôler le respect de la réglementation et de la tarification définie par l’AMO sur la partie des données d’une Facture codée selon la CCAM (actes et déplacements associés), avant de mettre en forme cette dernière à l’aide des SSV.
// unsigned short SRT_ControleComplet ( void * ZDonneesEntree,size_t TailleDonneesEntree,void ** ZDonneesSortie,size_t* TTailleDonneesSortie);
func SRT_ControleComplet(ZDonneesEntree []byte) ([]byte, apicr.SsvCR) {
	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	traceEnd := ctx.Trace("Srt", "SRT_ControleComplet", "", ZDonneesEntree)
	defer func() { traceEnd(apicr.CrText(crOut), binaireOut) }()
	proc, crIni := ctx.GetProc("SRT_ControleComplet")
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
