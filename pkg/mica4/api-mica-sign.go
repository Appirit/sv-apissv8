package mica4

/*
#include <stdlib.h>

// manuel MICA-MP-001 v3.6, § 4.3.2
struct T_InfosCarte {
	short typeCarte;     // Type de la carte
	char  natureCarte;   // Nature de la carte
	char  atr[33];       // ATR de la carte sur 32 octets cadrée à gauche
	short longueurAtr;   // Longueur de l'Atr
	char  numSerie[21];  // Numéro de série logique de la carte au format décimal
	short numEncarteur;  // Numéro de fabricant uniquement pour les cartes SCOT
	char  cleMereV2[32]; // Clé mère d'une carte Vitale 2 (TAILLE_MAX_CLE_MERE_V2, valeur absente du manuel)
	char  reserve[256];  // marge, si TAILLE_MAX_CLE_MERE_V2 est supérieur à 32
};

*/
import "C"
import (
	"fmt"
	"unsafe"

	"github.com/Appirit/sv-apissv9.git/pkg/apicr"
)

const (
	errTailleDonnees apicr.SsvCR = 0xA10A // MICA_ERR_P_TAILLEDON

	tailleMaxDonnees   = 256 // TAILLE_MAX_DONNEES_SIG_VITALE
	tailleMinSignature = 256 // zone de signature toujours assez grande, même si la carte change entre les 2 appels
)

// *** MICA_SignatureVitale *** Signer de 9 à 256 octets de données avec la carte Vitale
// unsigned short MICA_SignatureVitale(char * pcNomRessourceVitale, unsigned char ucIdSig,unsigned short usTailleDonnees,unsigned char * pucDonnees,unsigned short * pusTailleSignature,unsigned char * pucSignature,T_InfosCarte * pInfosCarte )
func MICA_SignatureVitale(resourceName string, ucIdSig VitaleIdSig, dataToSigned []byte) ([]byte, *T_InfosCarte, apicr.SsvCR) {
	var cr apicr.SsvCR

	c_NomRessourceVitale := C.CString(resourceName)
	defer C.free(unsafe.Pointer(c_NomRessourceVitale))

	traceEnd := ctx.Trace("Mica", "MICA_SignatureVitale", fmt.Sprintf("%s, IdSig=%d", resourceName, ucIdSig), nil)
	var traceOut []byte
	defer func() { traceEnd(crText(cr), traceOut) }()

	// contrôle non fait par MICA : une taille nulle signifie « pas de signature »
	// et une taille supérieure à 65535 serait tronquée
	if len(dataToSigned) == 0 || len(dataToSigned) > tailleMaxDonnees {
		cr = errTailleDonnees
		return nil, nil, cr
	}

	proc, crIni := ctx.GetProc("MICA_SignatureVitale")
	if crIni != 0 {
		cr = crIni
		return nil, nil, cr
	}

	var infoCarteC C.struct_T_InfosCarte
	var tailleSignature uint16

	// 1er appel, sans données : informations de la carte et taille de la signature
	cr = proc.Call7(
		uintptr(unsafe.Pointer(c_NomRessourceVitale)),
		uintptr(ucIdSig),
		uintptr(0), // pas de signature
		uintptr(0), // NULL
		uintptr(unsafe.Pointer(&tailleSignature)),
		uintptr(0), // NULL
		uintptr(unsafe.Pointer(&infoCarteC)),
	)
	if cr != 0 {
		return nil, nil, cr
	}

	// 2ème appel : signature des données
	signature := make([]byte, max(int(tailleSignature), tailleMinSignature))
	cr = proc.Call7(
		uintptr(unsafe.Pointer(c_NomRessourceVitale)),
		uintptr(ucIdSig),
		uintptr(len(dataToSigned)),
		uintptr(unsafe.Pointer(&dataToSigned[0])),
		uintptr(unsafe.Pointer(&tailleSignature)),
		uintptr(unsafe.Pointer(&signature[0])),
		uintptr(unsafe.Pointer(&infoCarteC)),
	)
	if cr != 0 {
		return nil, nil, cr
	}

	signature = signature[:min(int(tailleSignature), len(signature))]
	traceOut = signature
	return signature, newInfosCarte(&infoCarteC), 0
}

// newInfosCarte copie les informations en données GO, sans dépasser la taille des champs
func newInfosCarte(c *C.struct_T_InfosCarte) *T_InfosCarte {
	atr := C.GoBytes(unsafe.Pointer(&c.atr[0]), C.int(len(c.atr)))
	atr = atr[:max(0, min(int(c.longueurAtr), len(atr)))]
	return &T_InfosCarte{
		TypeCarte:    VitaleTypeCarte(c.typeCarte),
		NatureCarte:  VitaleNature(c.natureCarte),
		Atr:          atr,
		LongueurAtr:  len(atr),
		NumSerie:     chaine(C.GoBytes(unsafe.Pointer(&c.numSerie[0]), C.int(len(c.numSerie)))),
		NumEncarteur: int(c.numEncarteur),
		CleMereV2:    chaine(C.GoBytes(unsafe.Pointer(&c.cleMereV2[0]), C.int(len(c.cleMereV2)))),
	}
}
