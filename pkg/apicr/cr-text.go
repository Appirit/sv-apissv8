package apicr

import (
	"errors"
	"fmt"
)

type SsvCR uint16

var CrLoadInitLib = SsvCR(1) // erreur avant le 1er appel de Initlib2() / Cf. ctx.err

// retourne si une décomposition de CR a été trouvée.
// par exemple le code 0xF612 indique un code générique 0xF610 + la 2ième table (origine 0)
func decomposeCR(cr SsvCR) (crOrigine SsvCR, nth SsvCR, isComposed bool) {
	crOrigine = cr
	isComposed = false
	nth = 0
	for _, couple := range encadrementCr {

		if couple[0] <= cr && cr <= couple[1] {
			isComposed = true
			crOrigine = couple[0]
			nth = cr - crOrigine
			return
		}
	}
	return
}

// func (dll Library) SSV_InitTrace(char* NomFichier,ModeOuverture string,unsigned short Module,unsigned char Niveau)
// retourne la traduction du CR des API SV
func CrText(cr SsvCR) string {
	cr, nth, isComposed := decomposeCR(cr)
	if isComposed {
		return fmt.Sprintf("cr=0x%X-%dieme: %s", cr, nth, strerror[cr])
	} else {
		return CrTextND(cr)
	}
}

// retourne la traduction du CR des API SV sans décomposition du CR (cas du 0xAnnn qui a 2 signif. en SSV et en MICA)
func CrTextND(cr SsvCR) string {
	return fmt.Sprintf("cr=0x%X: %s", cr, strerror[cr])
}

func ToError(cr SsvCR) error {
	if cr == 0 {
		return nil
	}
	return errors.New(CrText(cr))
}

// liste des encadrements des codes erreurs dont le libellé est défini uniquement sur la borne basse
// Ex F61[0-9] est défini en F610
var encadrementCr = [][]SsvCR{
	{0x9000, 0x9FFF}, // Le format du ième champ
	{0xA001, 0xA7FF}, // L'identifiant du ième groupe
	{0xA800, 0xAFFF}, // Nombre de champs incorrect dans le ième
	{0xB000, 0xBFFF},
	{0xC300, 0xCFFF},
	{0xDFE0, 0xDFEF},
	{0xE001, 0xE0FF},
	{0xF610, 0xF61F},
	{0xF620, 0xF62F},
	{0xF630, 0xF63F},
	{0xF640, 0xF64F},
	{0xF650, 0xF65F},
	{0xF660, 0xF66F},
	{0xF901, 0xFAFF},
}

var strerror = map[SsvCR]string{
	0:      "Ok",
	0x0001: "Librairie ou fonction indisponible (cf. LastError), ou erreur interne CICA.",
	0x9000: "Le format du ième champ de l'ensemble des groupes mémoire fournis en entrée est invalide",
	0xA000: "Taille de zone de mémoire en entrée inattendue (SRT_ConsulterDonnee) : aucune donnée n'est attendue en entrée.",
	0xA001: "L'identifiant du ième groupe dans la zone de mémoire présentée en entrée n'est pas géré par la fonction",

	// Mica
	0xA007: "Carte Vitale absente",
	0xA008: "Carte Vitale invalide",
	0xA009: "Carte Vitale non authentique",
	0xA00A: "La carte insérée n'est pas une carte Vitale",
	0xA00B: "Carte Vitale arrachée en cours d'authentification",
	0xA00C: "Message incorrect envoyé au terminal lecteur",
	0xA00D: "Erreur lecteur",
	0xA00E: "Erreur interne MICA",
	0xA00F: "Ressource déjà prise en exclusivité",
	0xA010: "Session sur la ressource déjà ouverte",
	0xA011: "Erreur carte absente",
	0xA012: "Erreur carte invalide",
	0xA014: "Trop de cartes sont détectées",
	0xA015: "Erreur lors de l'initialisation de log4C",
	0xA017: "Système d'exploitation non supporté",
	0xA018: "Erreur lors de la récupération de la version d'un fichier",
	0xA019: "Erreur lors de la récupération des informations de la native SCARDSRV",
	0xA01A: "Erreur de paramètre d'initialisation",
	0xA020: "Erreur lors de la récupération des informations de la native SMCLIB",
	0xA021: "Aucun lecteur PC/SC détecté",
	0xA022: "Erreur MICA non initialisé",
	0xA023: "Erreur lors de la récupération des informations de la native PCSCD",
	0xA024: "Erreur recherche ASN",
	0xA101: "Paramètre «Nom de ressource Vitale» incorrect",
	0xA102: "Paramètre «Format des données de sortie» incorrect",
	0xA103: "Paramètre «Type d'ordre» incorrect",
	0xA104: "Paramètre «Taille allouée» incorrect",
	0xA105: "Paramètre «Pointeur sur les données» incorrect",
	0xA106: "Paramètre «Flag d'activation de l'authentification off-line Vitale 2» incorrect",
	0xA107: "Mémoire allouée insuffisante pour recopier les données de sortie",
	0xA108: "Paramètre «Forcer authentification off-line» incorrect",
	0xA109: "Paramètre «Identifiant objet de signature» incorrect",
	0xA10A: "Paramètre «Taille des données» incorrect (de 9 à 256 octets)",
	0xA10B: "Paramètre «Informations carte» incorrect",
	0xA10C: "Paramètre «Compteur changement d'état» incorrect",
	0xA10D: "Paramètre «Etat présence carte» incorrect",
	0xA10E: "Paramètre «Etat tension carte» incorrect",
	0xA10F: "Paramètre «Aléa» incorrect",
	0xA110: "Paramètre «Numéro de série» incorrect",
	0xA111: "Paramètre «Nom de ressource» incorrect",
	0xA113: "Paramètre «Algorithme» incorrect",
	0xA114: "Paramètre «Type certificat» incorrect",
	0xA115: "Paramètre «Signature» incorrect",
	0xA116: "Paramètre «Longueur signature» incorrect",
	0xA117: "Paramètre «Version carte» incorrect",
	0xA118: "Paramètre «Etat carte» incorrect",
	0xA119: "Paramètre «Tempo exclusivite OI» incorrect",
	0xA121: "Paramètre «Tempo exclusivite OT» incorrect",
	0xA122: "Paramètre «Repetition exclusivite OT» incorrect",
	0xA123: "Paramètre «version» incorrect",
	0xA124: "Paramètre «Type carte» incorrect",
	0xA125: "Paramètre «Etat information» incorrect",
	0xA126: "Paramètre «Nombre Native» incorrect",
	0xA127: "Paramètre «Infos Natives» incorrect",
	0xA130: "Paramètre «Nombre Configuration» incorrect",
	0xA131: "Paramètre «Liste Configuration» incorrect",
	0xA132: "Paramètre «Infos Lecteur» incorrect",
	0xA133: "Paramètre «Taille de la signature» incorrect",
	0xA134: "Paramètre «Pointeur sur la signature de sortie» incorrect",
	0xA20B: "Le répertoire de travail du fichier ADM est non exploitable (avertissement)",
	0xA20C: "Impossible de créer ou d'ouvrir le fichier 159.adm (avertissement)",
	0xA20F: "Echec mode carte virtuelle",

	0xA800: "Nombre de champs incorrect dans le ième groupe de la zone de mémoire présentée en ",

	0xB000: "Le groupe d'identifiant nnn attendu une seule fois ou pas (cf doc.)",

	0xC100: "Le numéro d'identification facturation du PS figurant dans une des Factures est différent",
	0xC200: "Le numéro du certificat de conformité du logiciel TLA est invalide.",
	0xC300: "La valeur du nième champ est incohérente.",

	// SRT
	0xD000: "Identifiant du service inconnu de la fonction",
	0xD001: "Aucun acte ne répond au critère de recherche",
	0xD002: "Donnée absente du référentiel électronique :",
	0xD003: "Pas de valeur à la date de référence. La date fournie en paramètre est :",
	0xD004: "Date d'effet de la modification hors historique. La date fournie en paramètre est :",
	0xD005: "Simple avertissement(1) - Donnée exempte de toute modification par le PS",
	0xD007: "CCAM-42 : Code regroupement invalide à la date d'effet",
	0xD008: "TB13-1 : Code regroupement figurant déjà dans le référentiel",
	0xD009: "TB13-1 : Code regroupement = lettre clé de la NGAP",
	0xD100: "Identifiant du service (règle) inconnu de la fonction",
	0xD102: "Erreur d'exécution inhérente à des données incorrectes en entrée",
	0xD103: "Date (de référence ou d'exécution) invalide en entrée",
	0xD106: "Date de déplacement différente de la date d'exécution de l'acte (C-ExoFacture)",
	0xD107: "Renseignement des codes modificateurs erroné (C-Base ou contrôle complet)",
	0xD108: "Renseignement des numéros de dents erroné (C-Dent ou contrôle complet)",
	0xD109: "Nombre de groupes 151x incorrect en entrée de SRT_ControleComplet",
	0xD110: "Le code prestation est renseigné par un code regroupement (C-Ccam)",
	0xD111: "Actes incompatibles entre eux (C-Association)",
	0xD112: "Simple avertissement(1) - Groupe 3430 Incohérent (C-ExoPrevention) :",
	0xD113: "Date de référence antérieure à la date de naissance (C-Age-1 et C-Age-2)",
	0xD114: "Groupe 2020 manquant",
	0xD115: "Simple avertissement(1) - Groupe 3430 Incohérent (C-ExoPrevention) :",
	0xD121: "Erreur détectée sur une règle qui peut être outrepassée",
	0xD122: "Erreur détectée sur une règle imposée (retour prioritaire sur D121)",
	0xD123: "Erreur détectée sur C-Base ou C-Pu - résultat calculé dépassant la limite",
	0xD200: "N° du module à tracer inconnu",
	0xD201: "Erreur à l'ouverture du fichier de trace",
	0xD600: "Simple avertissement(1) - Image du référentiel électronique déjà en mémoire",
	0xD610: "Accès au fichier table_v2.srt impossible (fichier ou droit d'accès manquant)",
	0xD611: "Accès au fichier modrefv2.srt impossible (droit d'accès manquant en lecture)",
	0xD620: "Version du fichier table_v2.srt incompatible avec la bibliothèque de fonctions",
	0xD630: "Erreur de checksum sur le fichier table_v2.srt",
	0xD631: "Erreur de checksum sur le fichier modrefv2.srt",
	0xD640: "Erreur de structure interne au fichier table_v2.srt",
	0xD641: "Erreur de structure interne au fichier modrefv2.srt",
	0xD650: "Contenu du fichier table_v2.srt incomplet",
	0xD651: "Contenu du fichier modrefv2.srt incomplet",
	0xD680: "Fichier sesam.ini inaccessible en lecture (fichier ou droit d'accès manquant)",
	0xD700: "Sauvegarde du référentiel impossible (droit d'accès manquant en écriture)",
	0xDF00: "Référentiel non chargé en mémoire",
	0xDF01: "Référentiel en cours d'utilisation",
	0xDFFC: "Saturation de la mémoire vive",
	0xDFFE: "Erreur interne au référentiel électronique",
	0xDFFF: "Erreur interne aux SRT",
	0xE001: "N° de prestations incohérents en entrée",
	0xE100: "Nombre trop important des groupes 1610 (prestation), 1620 (indemnité forfaitaire de déplacement), 1630 (indemnité kilométrique de déplacement), 1710 (prestation détaillée) dans la Facture.",
	// 0xF6F1: "Simple avertissement(1) - Chemin d'accès aux fichiers des FSV absent du fichier sesam.ini",
	// 0xF6F2: "Simple avertissement(1) - Accès aux fichiers des FSV impossible",
	// 0xF6F5: "Librairie SGD manquante ou incomplète",
	// 0xF6F6: "Librairie SMC manquante ou incomplète",
	0xF807: "N° de session inconnu ou sans zone de mémoire associée en entrée",

	// STS (en plus des SRT)
	0xD800: "Il n'y a pas de fichier de tables externes pour la famille du PS ayant élaboré la facture",
	0xDFE0: "Erreur interne du module STS n° n",
	0xDFEF: "Saturation de la mémoire vive",

	0xE000: "Contenu du sous-ensemble de groupes de données rattachés à la ième prestation (groupe 1610) incohérent (cf doc.)",
	// 0xB01E: "Groupe d'id 30 supplémentaire non autorisé dans la zone mémoire d'entrée.",
	// 0xC300: "Le chargement d'une DRE est impossible avec un lecteur de version 1.31.",
	0xF001: "La Carte du Professionnel de Santé est absente du lecteur.",
	0xF002: "Carte du Professionnel de Santé bloquée. Lorsque trois codes porteur erronés ont été",
	0xF003: "Le code porteur présenté est erroné.",
	0xF004: "Carte du Professionnel de Santé est non valide ou inexploitable par le Logiciel Lecteur.",
	0xF005: "La Carte du Professionnel de Santé est retirée du lecteur.",
	0xF006: "Carte du Professionnel de Santé n'est pas habilitée à formater une Facture ou un lot de",
	0xF007: "Carte du Professionnel de Santé est inaccessible.",
	0xF011: "La carte Vitale est absente.",
	0xF014: "Défaut de communication avec la carte Vitale.",
	0xF015: "La carte Vitale est retirée du lecteur. Dans certaines configurations, le code de valeur",
	0xF022: "Sécurisation d'une série de lots en cours.",
	0xF023: "Le numéro national d'immatriculation de l'assuré fourni dans la zone de mémoire",
	0xF024: "Le numéro d'identification de facturation du Professionnel de Santé fourni dans la zone",
	0xF025: "Le numéro logique de la situation du Professionnel de Santé fourni dans la zone de",
	0xF026: "Les 2 cartes introduites dans le lecteur sont de types incompatibles : l'une est une carte",
	0xF030: "Erreur du lecteur de cartes à puces (dans certaines configurations, ce code peut être",
	0xF031: "Le délai de saisie du code porteur est atteint.",
	0xF040: "La mémoire du TLA est insuffisante.",
	0xF041: "Les données de chargement n'ont pas été précédées d'une demande de chargement.",
	0xF042: "Erreur code position.",
	0xF043: "L'attente de déchargement n'a pas été précédée d'une demande de déchargement.",
	0xF044: "Le numéro du Professionnel de Santé n'a pas été renseigné.",
	0xF045: "Erreur en phase de développement due au format des données dans le TLA.",
	0xF046: "Le nombre maximum de Factures dans la mémoire du TLA est atteint. Cette limite de",
	0xF047: "Problème d'accès à la mémoire du TLA.",
	0xF048: "Abandon suite à un refus d'allongement du temps.",
	0xF049: "Erreur en phase de développement, les données chargées dans le TLA ne sont pas",
	0xF050: "Refus de l'application TLA de mémoriser les en-tête FSE-TLA, présence de FSE TLA en",
	0xF051: "Erreur de chargement rencontrée par le TLA.",
	0xF052: "Les trois caractères identifiant l'appareil (en-tête des FSE) ne sont pas configurés sur le",
	0xF082: "Le délai de confirmation est atteint.",
	0xF088: "Mettre à jour Date Lecteur : la date n'est pas valable.",
	0xF091: "Refus de mise à jour par le lecteur de cartes. Cette erreur ne peut être générée que par",
	0xF092: "Refus de mise à jour par l'utilisateur.",
	0xF0F0: "Présence simultanée de périodes de droits Mutuelles et AMC.",
	0xF0FF: "Message du lecteur incohérent.",
	0xF100: "Erreur de synchronisation dans les échanges entre le lecteur de cartes et le poste de travail.",
	0xF101: "Configuration terminal lecteur : Nom logique de ressource lecteur ou CPS inexistant",
	0xF500: "Incohérence entre la nature d'assurance et le type de facture générée",
	0xF600: "La fonction Initialiser Librairie n'est pas encore appelée ou la fonction Terminer a déjà",
	0xF610: "Le fichier identifié par n est inaccessible en lecture (inexistant ou pas de droits d'accès",
	0xF620: "La version du fichier identifié par n est incompatible avec la bibliothèque des SSV.",
	0xF630: "L'intégrité du fichier identifié par n est incorrecte.",
	0xF640: "La structure interne du fichier identifié par n est invalide.",
	0xF650: "Le fichier identifié par n n'a pas pu être chargé en mémoire.",
	0xF660: "Le nom du fichier identifié par n est invalide.",
	0xF670: "La fonction Initialiser Librairie est déjà appelée.",
	0xF680: "Fichier SESAM.INI inaccessible en lecture (fichier ou droit d'accès manquant).",
	0xF690: "La bibliothèque SSV n'est pas chargée en mémoire.",
	0xF6A1: "Warning carte Vitale en opposition.",
	0xF6F1: "Le chemin du répertoire de travail est absent du fichier SESAM.INI.",
	0xF6F2: "Les fichiers d'extension adm ne sont pas accessibles en écriture.",
	0xF6F4: "Aucune version de FSV du socle technique trouvé.",
	0xF6F5: "Librairie SGD absente ou incomplète.",
	0xF6F6: "Librairie SMC absente ou incomplète.",
	0xF6F7: "Librairie SJS absente ou incomplète.",
	0xF6F8: "Librairie SMS absente ou incomplète.",
	0xF6F9: "CICA non initialisé ou version des modules CICA incompatibles.",
	0xF800: "Zone de mémoire non allouée en sortie : l'adresse du pointeur sur cette zone ou",
	0xF801: "Erreur d'allocation de la zone de mémoire en sortie.",
	0xF802: "Un des paramètres obligatoires d'entrée est non alloué ou invalide.",
	0xF803: "Zone de mémoire spécifiée en entrée non valide : le pointeur sur cette zone est NULL",
	0xF810: "Le format de la zone de mémoire d'entrée ou le nombre de zones mémoire est incorrect.",
	0xF901: "ième groupe de données non valide ou mal positionné.",
	0xFB00: "Nombre de Factures incorrect.",
	0xFB01: "Incohérence entre le contenu des Factures et leurs critères de regroupement en lot. Si",
	0xFB02: "Dépassement de capacité du cumul des totaux des FSE ou DRE du lot.",
	0xFB03: "L'une au moins des FSE ou DRE du lot est signée avec un numéro d'identification de",
	0xFB04: "Les données de la ou des Factures ou celles du Complément FSE TLA fournies en",
	0xFB05: "Formatage de la série de lots en cours interrompu (si une série était en cours de",
	0xFB06: "Mode de sécurisation incorrect.",
	0xFB08: "La FSE et/ou DRE ont déjà été chiffrées ou ne sont pas à chiffrer.",
	0xFB09: "La FSE et/ou DRE ne sont pas chiffrées.",
	0xFB0A: "La FSE et/ou DRE ont déjà été hachées ou signées.",
	0xFB0B: "La FSE et/ou DRE n'ont pas été hachées.",
	0xFC01: "Incohérence de contenu entre le premier groupe (critères de regroupement en fichier) et",
	0xFC02: "Incohérence entre le nombre des lots et la taille de l'ensemble que ces lots forment après",
	0xFD00: "Fichier de retour sans ARL à traduire.",
	0xFDFF: "Contenu du 255ème ARL ou d'un des ARL suivant incorrect ou bien nombre d'ARL trop",
	0xFE00: "Champ de données incorrect (date de création d'un Accusé de Réception Logique,",
	0xFF01: "Problème lors de l'initialisation du protocole.",
	0xFF02: "Time-out au niveau protocolaire ou transmission déjà en cours avec le lecteur.",
	0xFF03: "Taille insuffisante allouée en entrée d'une fonction du Resource Manager.",
	0xFF04: "Erreur de transmission du protocole.",
	0xFF05: "Lecteur absent ou indisponible.",
	0xFF06: "Le nom du lecteur transmis est inconnu du Resource Manager PC/SC.",
	0xFF07: "Erreur inconnue remontée par le Resource Manager PC/SC.",
	0xFF08: "Erreur interne Resource Manager PC/SC.",
	0xFF09: "Ressource déjà prise en exclusivité.",
	0xFF0A: "Protocole incompatible avec la carte à puce.",
	0xFF0B: "Paramètre incorrect.",
	0xFF0C: "Carte absente.",
	0xFF0D: "Etat carte modifié (reset carte ou mise hors tension).",
	0xFF0E: "Carte muette ou non supportée.",
	0xFF20: "Interface Full PC/SC : Carte Vitale non authentifiée",
	0xFF21: "Code porteur CPS non renseigné.",
	0xFF22: "Section MGC absente, ou clé RepertoireConfigTrace absente, ou fichier log4crc.xml non",
	0xFF23: "Fonctionnalité non gérée par les lecteurs PC/SC.",
	0xFF24: "Interface Full PC/SC : Ressource CPS déjà prise en exclusivité par cette instance de",
	0xFF25: "Interface Full PC/SC : Problème de chargement de la librairie cryptographique ou erreur",
	0xFF26: "Erreur lors du chiffrement.",
	0xFF28: "Erreur lors de la signature.",
	0xFF29: "Interface Full PC/SC : Plusieurs cartes du même type trouvées en détection automatique.",
	0xFF2A: "Valorisation incorrecte des paramètres de gestion de l'accès aux ressources dans le",
	0xFF30: "Interface Full PC/SC : Problème de chargement de la librairie cryptographique ou erreur",
	0xFF31: "Erreur de la librairie PC/SC ou de son chargement.",
}
