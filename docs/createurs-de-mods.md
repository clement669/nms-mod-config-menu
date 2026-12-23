# Faire parler ton mod à l'outil

[English](mod-authors.md) | [Retour au README](../README.fr.md)

L'outil lit déjà la plupart des mods tels quels. Si tu veux que le tien ait une page à lui, avec tes explications, des curseurs et des préréglages, écris quelques **mots-clés**. Le jeu les saute : ton mod marche pareil sans l'outil.

Rien n'est obligatoire. Prends les mots-clés que tu veux, dans l'ordre que tu veux.

## Où les écrire

Trois endroits, les mêmes mots-clés. Prends celui qui te plaît, ou mélange-les.

| Où | Pratique pour |
|---|---|
| Dans un fichier à part, `nmsMCM_infos.txt` | Garder ton code propre, les longs textes, les traductions |
| À côté de chaque valeur, en commentaire | Quelques réglages, tout sous les yeux |
| Dans un seul commentaire en haut du fichier | Partager un fichier unique |

Si tu dis deux fois la même chose, le commentaire à côté de la valeur l'emporte, puis le fichier à part, puis le haut du fichier.

### Dans un fichier à part

Le plus rapide : ouvre ton mod dans l'outil, clique sur l'éclair, puis sur **Préparer le fichier d'infos**. L'outil crée `nmsMCM_infos.txt` dans le dossier de ton mod, avec tous tes réglages déjà listés, et l'ouvre. Remplis ce que tu veux : les lignes laissées vides sont ignorées. Si tu ajoutes des réglages plus tard, le même endroit propose d'ajouter ceux qui manquent, sans toucher à ton texte.

**Livre ce fichier avec ton mod.** Mets-le dans le dossier du mod, à l'intérieur de l'archive que tu publies sur Nexus Mods ou ailleurs. Sans lui, les joueurs qui téléchargent ton mod ne verront pas tes explications.

```text
My Mod.zip
└─ My Mod/
   ├─ nmsMCM_infos.txt
   └─ GLOBALS/
      └─ GCPLAYERGLOBALS.GLOBAL.EXML
```

Tu peux aussi l'écrire toi-même. Ton code ne change pas d'une ligne :

```
@mod Faster Jetpack
@author You
@about Fly higher, for longer.

@setting JetpackMaxUpSpeed
  @label Climb speed
  @info Higher makes you climb faster.
  @warning Above 200, the ground may load too late.
  @vanilla 30
  @range 10..200
  @step 5

@setting JetpackFillRate
  @label Refill speed
  @info Higher refills your jetpack faster.
  @vanilla 0.5
  @range 0.1..3
  @step 0.1

@preset Rocket = JetpackMaxUpSpeed 120, JetpackFillRate 2
```

Ce mod a maintenant un nom clair, des explications, un avertissement à part, des curseurs, un préréglage, et un pas pour chaque réglage : 5 pour la montée, 0,1 pour la recharge. No Man's Bill, le petit mod offert avec l'outil, [est fait comme ça](../cadeau/nmsMCM_infos.txt).

### À côté de chaque valeur

Pas besoin de `@setting`, l'outil sait de quelle valeur tu parles. Le commentaire se met en bout de ligne, ou juste au-dessus :

```xml
<Data template="GcPlayerGlobals"> <!-- @author You @about Fly higher, for longer. -->
  <Property name="JetpackMaxUpSpeed" value="45.000000" /> <!-- @label Climb speed @info Higher makes you climb faster. @range 10..200 @step 5 -->
  <Property name="JetpackFillRate" value="0.700000" /> <!-- @label Refill speed @info Higher refills your jetpack faster. @range 0.1..3 @step 0.1 -->
</Data>
```

### En haut du fichier

Écris ce que tu mettrais dans le fichier à part entre `<!--` et `-->`, juste sous la ligne `<?xml ... ?>`.

Un mélange pratique : le nom du mod, le pas par défaut et les préréglages en haut, et le reste à côté de chaque valeur.

### Dans un script (`.lua`, pour AMUMSS)

Les trois mêmes endroits marchent, avec des commentaires Lua :

```lua
-- @author You
-- @about Fly higher, for longer.
-- @preset Rocket = JETPACK_SPEED 120

JETPACK_SPEED = 45  -- @label Climb speed @info Higher makes you climb faster. @vanilla 30 @range 10..200 @step 5
```

Livre le fichier `.lua` dans le dossier de ton mod, sous le même nom que dans `ModScript`. AMUMSS ne recopie pas les commentaires dans les fichiers qu'il crée : l'outil les lit donc dans le script. Le fichier à part peut aussi aller à côté du script, si ce script a son propre dossier.

## Les mots-clés

**Pour présenter le mod**

| Mot-clé | À quoi il sert |
|---|---|
| `@mod` | Le nom affiché. |
| `@author` | Ton nom. |
| `@about` | Une ou deux phrases sur le mod. |
| `@nexus` | Le numéro dans l'adresse Nexus Mods, pour le bouton. |
| `@step 5` | Le pas par défaut de tous les réglages. Chacun peut avoir le sien, voir plus bas. |

**Pour un réglage**, après `@setting Nom` ou à côté de la valeur

| Mot-clé | À quoi il sert |
|---|---|
| `@label` | Un nom clair. |
| `@info` | Ce qui change dans le jeu quand on monte ou baisse la valeur. |
| `@warning` | Le point de vigilance, affiché dans un bloc à part. Seulement s'il y a quelque chose à dire. |
| `@vanilla` | La valeur du jeu, sans aucun mod. |
| `@range 10..200` | La plage conseillée. Elle ajoute un curseur. On peut la dépasser, avec un avertissement. |
| `@limits 0..500` | Les bornes absolues. L'outil refuse d'aller au-delà. |
| `@step 5` | De combien les boutons + et −, et le curseur, changent ce réglage. Chacun a le sien. |
| `@unit s` | Affichée après la valeur, 8 caractères au plus. |
| `@section Speed` | Le range dans une catégorie, voir plus bas. |
| `@advanced` | Le range dans les réglages techniques. |

**Un pas pour tous, ou un pour chacun.** Écris `@step` en haut, avant le premier `@setting` : il devient la valeur par défaut de tous les réglages du mod. Chaque réglage peut quand même avoir le sien, qui l'emporte :

```
@mod Mon vaisseau
@step 5

@setting HoverMinSpeed
  @info Prend le pas par défaut, 5.
@setting MiniWarpChargeTime @step 0.1
@setting MiniWarpSpeed      @step 1000
```

Tout nombre au-dessus de 0 convient, avec un point pour les décimales. Un nombre entier avance toujours d'au moins 1, sauf si tu donnes à ce réglage son propre pas à virgule. Sans aucun `@step`, l'outil en choisit un selon la taille de la valeur. Le joueur peut garder Maj enfoncée pour aller dix fois plus vite.

**Le même réglage sur plusieurs objets.** Mets l'`_id` de l'objet devant. Ce que tu écris pour `Rate` vaut pour tous, et `BIOROOM/Rate` le complète :

```
@setting BIOROOM/Rate   @vanilla -50 @range -150..-1 @step 5
@setting PLANTER/Rate   @vanilla -5  @range -15..-1  @step 1
```

`@group.fr BIOROOM Biodôme` donne un nom lisible à un objet.

Écris les valeurs telles qu'elles sont dans le fichier. Dans les fichiers du jeu, une consommation est négative : un biodôme va donc de `-150` à `-1`. L'outil l'affiche dans le bon sens.

**Les catégories.** Tu as beaucoup de réglages ? Écris `@section`, puis liste les réglages qui en font partie. La page suit ton ordre :

```
@section Speed
  @section.fr Vitesse
@setting JetpackMaxUpSpeed @step 5
@setting JetpackFillRate   @step 0.1

@section Safety
@setting ShieldRechargeRate
```

À côté d'une valeur, `@section Speed` ne range que cette valeur. Un `@section` vide ferme la catégorie en cours.

**Les préréglages**

```
@preset Off-Peak = x0.5
@preset Full Price = vanilla
@preset Rocket = JetpackMaxUpSpeed 120, BIOROOM/Rate -5
  @preset.fr Fusée
  @info Hold on tight.
```

- `x0.5` multiplie les valeurs du jeu, il a donc besoin de `@vanilla`. Il n'arrondit jamais un nombre entier à 0.
- `vanilla` remet les valeurs du jeu.
- Tu peux donner des valeurs exactes, séparées par des virgules, et tout mélanger : `x0.5, BIOROOM/Rate -5`.

**Les autres langues.** Ajoute `.fr`, `.es`, `.pt` ou `.de` à n'importe quel texte. Sans suffixe, c'est le texte par défaut, en anglais de préférence.

```
@info Higher makes you climb faster.
@info.fr Plus haut, tu montes plus vite.
@info.de Höher heißt schneller steigen.
```

## Le score de compatibilité

L'éclair à côté du nom d'un mod se remplit avec ce que le mod raconte à l'outil. Il ne dit rien de la qualité du mod.

| Points | Pour |
|---|---|
| 50 | L'outil sait lire et changer les réglages. Tout mod ordinaire part de là. |
| 15 | `@info` sur les réglages |
| 10 | `@range` ou `@limits` sur les nombres |
| 5 | `@label` sur les réglages |
| 5 | `@vanilla`, sauf si l'outil connaît déjà la valeur |
| 5 | Au moins un `@preset` |
| 5 | `@about` et `@author` |
| 5 | `@info` dans au moins deux langues |

Les points se partagent : expliquer la moitié de tes réglages donne la moitié des points. Les réglages techniques ne comptent pas. Si ton mod n'a que des interrupteurs, `@info` rapporte aussi les points des plages. Un mod qui n'a rien à régler n'a pas d'éclair.

À 100 %, l'éclair crépite. [No Man's Bill](../cadeau/nmsMCM_infos.txt), le petit mod offert avec l'outil, y arrive avec un seul fichier texte. Tu peux partir de lui.

## Vérifier ton travail

Ouvre l'outil, choisis ton mod et clique sur l'éclair. Tu verras ce qui manque, et les mots-clés que l'outil n'a pas compris. Après une modification, reviens dans la fenêtre de l'outil : il relit les fichiers.

## Les bonnes habitudes

- Partage des fichiers `.EXML`. L'outil ne sait pas lire les `.pak` ni les `.MBIN`.
- N'y mets que les valeurs que tu changes, et garde chaque fichier sous 1 Mo.
- Donne à chaque élément son `_id`.
- Garde le même nom de dossier d'une version à l'autre, pour que les joueurs conservent leurs réglages. Un numéro de version à la fin ne gêne pas.
- Dans un commentaire `.EXML`, n'écris jamais deux tirets à la suite (`--`) : le XML l'interdit.
- Un texte s'arrête au mot-clé suivant ou à une ligne vide. Après une ligne vide, tu peux écrire des notes pour toi.
- Tout s'affiche en texte simple : les liens et le HTML ne marchent pas.
