# Faire un mod qui marche bien avec l'outil

[English](mod-authors.md) | [Retour au README](../README.fr.md)

Rien n'est obligatoire. L'outil lit la plupart des mods tels quels. Ces habitudes l'aident à mieux lire le tien, et un fichier facultatif te permet d'écrire ta propre page.

## Les bonnes habitudes

**Pour les mods en texte (`.EXML`)**

- Partage des fichiers `.EXML`. L'outil ne sait pas lire les `.pak` ni les `.MBIN`.
- N'y mets que les valeurs que tu changes. Un fichier court se lit mieux, et entre moins en conflit avec les autres mods.
- Donne à chaque élément son `_id`, par exemple `_id="BIOROOM"`. L'outil s'en sert pour nommer le groupe et retrouver le réglage après une mise à jour.
- Garde chaque fichier sous 1 Mo.
- Garde le même nom de dossier d'une version à l'autre. Un numéro à la fin ne gêne pas : `Mon Mod 1.2` et `Mon Mod 1.3` comptent comme le même mod, et les joueurs gardent leurs réglages.

**Pour les scripts AMUMSS (`.lua`)**

- Mets les valeurs à régler en haut du script, une par ligne : `JETPACK_SPEED = 45`.
- Ajoute un commentaire sur la même ligne ou juste au-dessus. L'outil l'affiche comme une note de ta part.
- Écris-y la valeur du jeu, en anglais : `-- original: 30`. L'outil l'affiche alors comme la valeur sans mod.
- Livre le fichier `.lua` dans le dossier du mod, sous le même nom que dans `ModScript`.

## Ta propre page

Ajoute un fichier `nms-mod-config.json` dans le dossier de ton mod. Le jeu ne s'en sert pas. L'outil en fait une vraie page : tes explications, un avertissement à part, des curseurs, des préréglages et ton nom.

Pour un mod AMUMSS, tu peux aussi le laisser à côté du script, si ce script a son propre dossier dans `ModScript`.

```json
{
 "format": 1,
 "name": "Faster Jetpack",
 "author": "You",
 "nexus": 1234,
 "description": { "en": "Fly higher, for longer.", "fr": "Vole plus haut, plus longtemps." },
 "settings": {
  "JetpackMaxUpSpeed": {
   "label": { "en": "Climb speed", "fr": "Vitesse de montée" },
   "info": { "en": "Higher makes you climb faster.", "fr": "Plus haut, tu montes plus vite." },
   "warning": { "en": "Above 200, the ground may load too late.", "fr": "Au-delà de 200, le sol peut charger trop tard." },
   "vanilla": 30, "min": 1, "low": 10, "high": 200, "step": 5
  },
  "BIOROOM/Rate": { "info": "Power used by the biodome.", "unit": "kP" }
 },
 "presets": [
  { "name": "Vanilla", "factor": 1 },
  { "name": { "en": "Rocket", "fr": "Fusée" }, "info": "Hold on tight.", "values": { "JetpackMaxUpSpeed": 120 } }
 ]
}
```

[No Man's Bill](../cadeau), le petit mod offert avec l'outil, est un exemple complet en cinq langues.

### En haut du fichier

| Champ | À quoi il sert |
|---|---|
| `format` | Toujours `1`. Obligatoire. |
| `name`, `description`, `author` | Affichés en haut de la page. |
| `nexus` | Le numéro dans l'adresse Nexus Mods, pour le bouton. |
| `groups` | Des noms lisibles pour tes `_id` : `{ "BIOROOM": "Biodôme" }`. |
| `settings` | Une entrée par réglage, voir plus bas. |
| `presets` | Jusqu'à 12, voir plus bas. |

Chaque texte peut être une seule phrase, ou une par langue : `en`, `fr`, `es`, `pt`, `de`. S'il manque une langue, l'outil prend l'anglais.

### Les réglages

Utilise le nom du réglage dans le fichier, comme `JetpackMaxUpSpeed`. S'il apparaît plusieurs fois, mets l'`_id` devant : `BIOROOM/Rate`. Le plus précis l'emporte.

| Champ | À quoi il sert |
|---|---|
| `label` | Le nom affiché. |
| `info` | Ce qui change dans le jeu quand on monte ou baisse la valeur. |
| `warning` | Le point de vigilance, dans un bloc à part. |
| `vanilla` | La valeur du jeu, sans aucun mod. |
| `min`, `max` | Bornes absolues. L'outil refuse d'aller au-delà. |
| `low`, `high` | Plage conseillée. On peut la dépasser, avec un avertissement. |
| `step` | De combien les boutons + et − changent ce réglage : `1`, `5`, `0.01`... Le curseur le suit aussi. Sans lui, l'outil en choisit un selon la taille de la valeur. |
| `unit` | Affichée après la valeur, 8 caractères au plus. |
| `advanced` | `true` le range dans les réglages techniques. |

Écris les valeurs telles qu'elles sont dans le fichier. Une consommation électrique est négative dans les fichiers du jeu : pour un biodôme, `low` vaut `-150` et `high` vaut `-1`. L'outil les affiche dans le bon sens.

Un curseur apparaît dès qu'un réglage a les deux bouts d'une plage, conseillée ou absolue.

### Les préréglages

- `factor` multiplie les valeurs du jeu. `0.5` les divise par deux, `1` les remet. Il a besoin de `vanilla`, et n'arrondit jamais un nombre entier à 0.
- `values` donne des valeurs exactes. Tu peux aussi écrire `"vanilla"` ou `"mod"` pour revenir à l'une ou à l'autre.
- Combine les deux pour tout changer d'un coup sauf quelques réglages.

Un préréglage remplit seulement la page. Rien n'est écrit avant que le joueur clique sur Enregistrer.

## Vérifier ton fichier

Ouvre l'outil et choisis ton mod. Si le fichier contient une erreur, un message sur sa page te dit où. Après une modification, reviens dans la fenêtre de l'outil : il relit les fichiers.

Tout s'affiche en texte simple : les liens et le HTML ne marchent pas. Le fichier peut peser jusqu'à 512 Ko.
