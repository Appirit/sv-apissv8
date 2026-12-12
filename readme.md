# SSV 8.10

SSV 8.10 : Services SESAM-Vitale - août 2022

Wrapper d'API SSV avec dépendances minimales

# Dependencies

Dépendances locales :
- gitlab.pyxdev.fr/noyau/go-libs/apissv8/pkg/apicr (décodage des codes erreursSésam Vitale)

# Vidages et logs

Les vidages et logs sont obtenus par **injection de dépendances**, c'est à dire que ces API appellent des méthodes si présentes. Ces méthodes sont passées sous forme d'une *struct* dans le constructeur qui peut être changé par la suite.

Il est de la responsabilité de l'appelant de fournir les méthodes adéquates

# Usage

