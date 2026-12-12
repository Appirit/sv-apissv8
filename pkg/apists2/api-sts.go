package apists2

/*
#include <stdlib.h>
*/
import "C"
import (
	"unsafe"

	"gitlab.pyxdev.fr/noyau/go-libs/apissv8.git/pkg/apicr"
	"gitlab.pyxdev.fr/noyau/go-libs/apissv8.git/pkg/apissv8"
)

// // STS_InitLIB2 - Initialiser en mémoire toutes les données utiles au fonctionnement des STS
// // unsigned short STS_InitLIB2 (const char * pcRepSesamIni);
// func STS_InitLIB2(pcRepSesamIni string) apicr.SsvCR {
// 	c_pcRepSesamIni := C.CString(pcRepSesamIni)
// 	defer C.free(unsafe.Pointer(c_pcRepSesamIni))

// 	var cr apicr.SsvCR

// 	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
// 		ctx.Logger.TraceStart("Sts", "STS_InitLIB2", "", nil)
// 		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
// 			ctx.Logger.TraceEnd("Sts", "STS_InitLIB2", "", nil, apicr.CrText(apicr.SsvCR(cr)), nil)
// 		}()
// 	}
// 	if ctx.GetProc("STS_InitLIB2") {
// 	cr=Call(uintptr(unsafe.Pointer(c_pcRepSesamIni)))

// 	return apicr.SsvCR(cr)
// }

// STS_TermLIB - Décharger la mémoire du système des éléments chargés par la fonction STS_InitLIB2.
// unsigned short STS_TermLIB ( );
func STS_TermLIB() apicr.SsvCR {
	var cr apicr.SsvCR

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Sts", "STS_TermLIB", "", nil)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Sts", "STS_TermLIB", "", nil, apicr.CrText(apicr.SsvCR(cr)), nil)
		}()
	}
	if ctx.GetProc("SSV_TermLIB") {
		cr = apissv8.Call0()
		return cr
	}
	return ctx.CrIni
}

// STS_AllouerZoneMem - Réserver une zone en mémoire
// unsigned short STS_AllouerZoneMem ( void ** ZDonneesEntree,size_t TailleDonneesEntree );
func STS_AllouerZoneMem(length int) ([]byte, apicr.SsvCR) {
	var bufferContent *byte
	var cr apicr.SsvCR

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Ssv", "STS_AllouerZoneMem", "", nil)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Ssv", "STS_AllouerZoneMem", "", nil, apicr.CrText(cr), nil)
		}()
	}
	if ctx.GetProc("STS_AllouerZoneMem") {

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

// STS_LibererZoneMem - Libérer toutes les zones de mémoire vive réservées par l’intermédiaire des STS
// void STS_LibererZoneMem ( void * ZDonneesEntree );
func STS_LibererZoneMem(ptr *byte) {

	if ctx.GetProc("STS_LibererZoneMem") {
		apissv8.Call1(uintptr(unsafe.Pointer(ptr)))
	}
}

// STS_LireVersion - Connaître la version de chacun des modules STS (Interface, CMU, FFSA, CTIP, FNMF+FMF et A8), ainsi que des tables externes associées.
// unsigned short STS_LireVersion ( void ** ZDonneesSortie,size_t * TTailleDonneesSortie );
func STS_LireVersion() ([]byte, apicr.SsvCR) {
	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Sts", "STS_LireVersion", "", nil)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Sts", "STS_LireVersion", "", nil, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("STS_LireVersion") {
		cr = apissv8.Call2(
			uintptr(unsafe.Pointer(&bufferContent)),
			uintptr(unsafe.Pointer(&bufferSize)),
		)
		binaireOut, crOut = extractResult(cr, bufferContent, bufferSize)
		return binaireOut, crOut
	}
	return nil, ctx.CrIni
}

// STS_InitTrace - Activer le mode de fonctionnement «trace» prévu pour l’analyse des problèmes de mise en oeuvre des STS par le support technique du GIE SESAM-Vitale.
// unsigned short STS_InitTrace (const char * NomFichier,const char * ModeOuverture,unsigned short Module,unsigned char Niveau );
func STS_InitTrace(NomFichier string, ModeOuverture string, Module uint16, Niveau byte) apicr.SsvCR {
	c_NomFichier := C.CString(NomFichier)
	defer C.free(unsafe.Pointer(c_NomFichier))

	c_ModeOuverture := C.CString(ModeOuverture)
	defer C.free(unsafe.Pointer(c_ModeOuverture))

	var cr apicr.SsvCR

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Sts", "STS_InitTrace", "", nil)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Sts", "STS_InitTrace", "", nil, apicr.CrText(apicr.SsvCR(cr)), nil)
		}()
	}
	if ctx.GetProc("STS_InitTrace") {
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

// STS_Assistance - Aide à la tarification complémentaire. Elle peut être appelée dès que les données complémentaires du bénéficiaire sont connues.
// unsigned short STS_Assistance (char MotifAppel,unsigned short PorteeAppel,void * ZDonneesEntree,size_t TailleDonneesEntree,void ** ZDonneesSortie,size_t * TTailleDonneesSortie );
func STS_Assistance(MotifAppel byte, PorteeAppel uint16, ZDonneesEntree []byte) ([]byte, apicr.SsvCR) {
	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Sts", "STS_Assistance", "", ZDonneesEntree)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Sts", "STS_Assistance", "", ZDonneesEntree, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("STS_Assistance") {
		cr = apissv8.Call6(
			uintptr(MotifAppel),
			uintptr(PorteeAppel),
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

// STS_Tarification - Calculer les montants remboursables par la complémentaire pour chaque acte de la facture ainsi que pour son total.
// unsigned short STS_Tarification (char MotifAppel,void * ZDonneesEntree,size_t TailleDonneesEntree,void ** ZDonneesSortie,size_t * TTailleDonneesSortie );
func STS_Tarification(MotifAppel byte, ZDonneesEntree []byte) ([]byte, apicr.SsvCR) {
	var cr apicr.SsvCR

	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var crOut apicr.SsvCR
	var binaireOut []byte

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Sts", "STS_Tarification", "", ZDonneesEntree)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Sts", "STS_Tarification", "", ZDonneesEntree, apicr.CrText(crOut), binaireOut)
		}()
	}
	if ctx.GetProc("STS_Tarification") {
		cr = apissv8.Call5(
			uintptr(MotifAppel),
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
