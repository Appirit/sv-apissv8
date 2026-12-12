package mica4

/*
#include <stdlib.h>

#define TAILLE_MAX_CLE_MERE_V2  32

struct T_InfosCarte {
short	typeCarte; 		// Type de la carte
char	natureCarte;	// Nature de la carte
char	dummy;			// Nature de la carte
char	atr[32];		// ATR de la carte sur 32 octets cadrée à gauche
short	longueurAtr;	// Longueur de l'Atr
char	numSerie[22];	// Numéro de série logique de la carte au format décimal
short	numEncarteur;	// Numéro de fabricant uniquement pour les cartes SCOT
char	cleMereV2[TAILLE_MAX_CLE_MERE_V2]; // Clé mère d'une carte Vitale 2
};

*/
import "C"
import (
	"fmt"
	"unsafe"

	"gitlab.pyxdev.fr/noyau/go-libs/apissv8.git/pkg/apicr"
	"gitlab.pyxdev.fr/noyau/go-libs/apissv8.git/pkg/apissv8"
)

// *** MICA_SignatureVitale ***
// unsigned short MICA_SignatureVitale(char * pcNomRessourceVitale, unsigned char ucIdSig,unsigned short usTailleDonnees,unsigned char * pucDonnees,unsigned short * pusTailleSignature,unsigned char * pucSignature,T_InfosCarte * pInfosCarte )
func MICA_SignatureVitale(resourceName string, ucIdSig VitaleIdSig, dataToSigned []byte) ([]byte, *T_InfosCarte, apicr.SsvCR) {
	var cr apicr.SsvCR

	c_NomRessourceVitale := C.CString(resourceName)
	defer C.free(unsafe.Pointer(c_NomRessourceVitale))

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceStart("Mica", "MICA_SignatureVitale", fmt.Sprintf("%s, IdSig=%d", resourceName, ucIdSig), nil)
		defer func() { // fonction déférée avec interprétation des résultats lors de l'appel uniquement
			ctx.Logger.TraceEnd("Mica", "MICA_SignatureVitale", "", nil, crText(apicr.SsvCR(cr)), nil)
		}()
	}

	var infoCarteC C.struct_T_InfosCarte
	pusTailleSignature := 0

	if !ctx.GetProc("MICA_SignatureVitale") {
		return nil, nil, ctx.CrIni
	}

	// Cette fonction est appelée en 2 temps :
	// • D’abord pour récupérer les informations de la carte (informations de clé de signature),
	cr = apissv8.Call7(
		uintptr(unsafe.Pointer(c_NomRessourceVitale)),
		uintptr(ucIdSig), // (0 = pas de signature)
		uintptr(0),       // (NULL = Pas de signature)
		uintptr(unsafe.Pointer(nil)),
		uintptr(unsafe.Pointer(&pusTailleSignature)),
		uintptr(0), // (NULL = Pas de signature)
		uintptr(unsafe.Pointer(&infoCarteC)),
	)

	if cr != 0 {
		if ctx.Logger != nil { // en cas de méthodes de débugage fournies
			ctx.Logger.TraceEnd("Mica", "MICA_SignatureVitale", "phase#1", nil, crText(apicr.SsvCR(cr)), nil)
		}
		return nil, nil, apicr.SsvCR(cr)
	}

	infoCarte := T_InfosCarte{
		TypeCarte:    VitaleTypeCarte(infoCarteC.typeCarte),
		NatureCarte:  VitaleNature(infoCarteC.natureCarte),
		LongueurAtr:  int(infoCarteC.longueurAtr),
		NumSerie:     C.GoString(&infoCarteC.numSerie[0]),
		NumEncarteur: int(infoCarteC.numEncarteur),
		CleMereV2:    C.GoString(&infoCarteC.cleMereV2[0]),
	}

	src := (*[1 << 30]byte)(unsafe.Pointer(&infoCarteC.atr[0])) // pointeur []byte en Go (pas d'allocation)
	infoCarte.Atr = make([]byte, infoCarte.LongueurAtr)
	copy(infoCarte.Atr, src[:infoCarte.LongueurAtr])

	// Cette fonction est appelée en 2 temps :
	// • Ensuite pour le processus de signature (buffer de données).
	signature := make([]byte, pusTailleSignature) // Signature de la carte (sur 8 octets). 	L’application cliente de MICA doit 	obligatoirement allouer en entrée le buffer pucDonnees avec 8 octets minimum pour 	permettre à la fonction de recopier la signature

	if !ctx.GetProc("MICA_SignatureVitale") {
		return nil, nil, ctx.CrIni
	}
	cr = apissv8.Call7(
		uintptr(unsafe.Pointer(c_NomRessourceVitale)),
		uintptr(ucIdSig),           // Type d'objet de sécurité (de type SIG-AMx) : 0x01 = SIG_AMO 0x02 = SIG_AMC
		uintptr(len(dataToSigned)), // (NULL = Pas de signature)
		uintptr(unsafe.Pointer(&dataToSigned[0])),
		uintptr(unsafe.Pointer(&pusTailleSignature)),
		uintptr(unsafe.Pointer(&signature[0])),
		uintptr(unsafe.Pointer(&infoCarteC)),
	)

	if cr != 0 {
		if ctx.Logger != nil { // en cas de méthodes de débugage fournies
			ctx.Logger.TraceEnd("Mica", "MICA_SignatureVitale", "phase#2", nil, crText(apicr.SsvCR(cr)), src[:infoCarte.LongueurAtr])
		}
		return nil, nil, apicr.SsvCR(cr)
	}

	if ctx.Logger != nil { // en cas de méthodes de débugage fournies
		ctx.Logger.TraceEnd("Mica", "MICA_SignatureVitale", "", nil, crText(apicr.SsvCR(cr)), signature)
	}

	return signature, &infoCarte, 0
}
