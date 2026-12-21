package apists2

/*
#include <stdlib.h>
*/
import "C"
import (
	"unsafe"

	"github.com/Appirit/sv-apissv9.git/pkg/apicr"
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

	traceEnd := ctx.Trace("Sts", "STS_TermLIB", "", nil)
	defer func() { traceEnd(apicr.CrText(apicr.SsvCR(cr)), nil) }()
	proc, crIni := ctx.GetProc("STS_TermLIB")
	if crIni == 0 {
		cr = proc.Call0()
		return cr
	}
	cr = crIni
	return cr
}

// STS_AllouerZoneMem - Réserver une zone en mémoire
// unsigned short STS_AllouerZoneMem ( void ** ZDonneesEntree,size_t TailleDonneesEntree );
func STS_AllouerZoneMem(length int) ([]byte, apicr.SsvCR) {
	var bufferContent *byte
	var cr apicr.SsvCR

	traceEnd := ctx.Trace("Ssv", "STS_AllouerZoneMem", "", nil)
	defer func() { traceEnd(apicr.CrText(cr), nil) }()
	proc, crIni := ctx.GetProc("STS_AllouerZoneMem")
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

// STS_LibererZoneMem - Libérer toutes les zones de mémoire vive réservées par l’intermédiaire des STS
// void STS_LibererZoneMem ( void * ZDonneesEntree );
func STS_LibererZoneMem(ptr *byte) {

	proc, crIni := ctx.GetProc("STS_LibererZoneMem")
	if crIni == 0 {
		proc.Call1(uintptr(unsafe.Pointer(ptr)))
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

	traceEnd := ctx.Trace("Sts", "STS_LireVersion", "", nil)
	defer func() { traceEnd(apicr.CrText(crOut), binaireOut) }()
	proc, crIni := ctx.GetProc("STS_LireVersion")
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

// STS_InitTrace - Activer le mode de fonctionnement «trace» prévu pour l’analyse des problèmes de mise en oeuvre des STS par le support technique du GIE SESAM-Vitale.
// unsigned short STS_InitTrace (const char * NomFichier,const char * ModeOuverture,unsigned short Module,unsigned char Niveau );
func STS_InitTrace(NomFichier string, ModeOuverture string, Module uint16, Niveau byte) apicr.SsvCR {
	c_NomFichier := C.CString(NomFichier)
	defer C.free(unsafe.Pointer(c_NomFichier))

	c_ModeOuverture := C.CString(ModeOuverture)
	defer C.free(unsafe.Pointer(c_ModeOuverture))

	var cr apicr.SsvCR

	traceEnd := ctx.Trace("Sts", "STS_InitTrace", "", nil)
	defer func() { traceEnd(apicr.CrText(apicr.SsvCR(cr)), nil) }()
	proc, crIni := ctx.GetProc("STS_InitTrace")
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

// STS_Assistance - Aide à la tarification complémentaire. Elle peut être appelée dès que les données complémentaires du bénéficiaire sont connues.
// unsigned short STS_Assistance (char MotifAppel,unsigned short PorteeAppel,void * ZDonneesEntree,size_t TailleDonneesEntree,void ** ZDonneesSortie,size_t * TTailleDonneesSortie );
func STS_Assistance(MotifAppel byte, PorteeAppel uint16, ZDonneesEntree []byte) ([]byte, apicr.SsvCR) {
	// binaire en sortie
	var bufferContent *byte
	var bufferSize uintptr
	var cr apicr.SsvCR
	var crOut apicr.SsvCR
	var binaireOut []byte

	traceEnd := ctx.Trace("Sts", "STS_Assistance", "", ZDonneesEntree)
	defer func() { traceEnd(apicr.CrText(crOut), binaireOut) }()
	proc, crIni := ctx.GetProc("STS_Assistance")
	if crIni == 0 {
		cr = proc.Call6(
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
	crOut = crIni
	return nil, crOut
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

	traceEnd := ctx.Trace("Sts", "STS_Tarification", "", ZDonneesEntree)
	defer func() { traceEnd(apicr.CrText(crOut), binaireOut) }()
	proc, crIni := ctx.GetProc("STS_Tarification")
	if crIni == 0 {
		cr = proc.Call5(
			uintptr(MotifAppel),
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
