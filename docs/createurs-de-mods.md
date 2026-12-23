# Faire parler ton mod à l'outil

[English](mod-authors.md) | [Retour au README](../README.fr.md)

L'outil lit déjà la plupart des mods tels quels. Si tu veux que le tien ait une page à lui, avec tes explications, des curseurs et des préréglages, écris quelques mots-clés dans un **commentaire**. Le jeu saute les commentaires : ton mod marche pareil sans l'outil.

Rien n'est obligatoire. Prends les mots-clés que tu veux, dans l'ordre que tu veux.

## Mods en texte (`.EXML`)

Mets un seul commentaire en haut du fichier, juste sous la première ligne :

```xml
<?xml version="1.0" encoding="utf-8"?>
<!--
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
-->
<Data template="GcPlayerGlobals">
  <Property name="JetpackMaxUpSpeed" value="45.000000" />
  <Property name="JetpackFillRate" value="0.700000" />
</Data>
```

C'est tout. Ce mod a maintenant un nom clair, une explication, un avertissement à part, un curseur, un préréglage, et un pas pour chaque réglage : 5 pour la montée, 0,1 pour la recharge.

## Mods en script (`.lua`, pour AMUMSS)

Les mêmes mots-clés, dans des commentaires Lua. À côté d'une valeur, pas besoin de la nommer :

```lua
-- @author You
-- @about Fly higher, for longer.
-- @preset Rocket = JETPACK_SPEED 120

JETPACK_SPEED = 45  -- @label Climb speed @info Higher makes you climb faster. @vanilla 30 @range 10..200 @step 5
```

Livre le fichier `.lua` dans le dossier de ton mod, sous le même nom que dans `ModScript`. AMUMSS ne recopie pas les commentaires dans les fichiers qu'il crée : l'outil les lit donc dans le script.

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

À 100 %, l'éclair crépite. [No Man's Bill](../cadeau/METADATA/REALITY/TABLES/BASEBUILDINGOBJECTSTABLE.EXML), le petit mod offert avec l'outil, y arrive avec un seul commentaire. Tu peux partir de lui.

## Vérifier ton travail

Ouvre l'outil, choisis ton mod et clique sur l'éclair. Tu verras ce qui manque, et les mots-clés que l'outil n'a pas compris. Après une modification, reviens dans la fenêtre de l'outil : il relit les fichiers.

## Les bonnes habitudes

- Partage des fichiers `.EXML`. L'outil ne sait pas lire les `.pak` ni les `.MBIN`.
- N'y mets que les valeurs que tu changes, et garde chaque fichier sous 1 Mo.
- Donne à chaque élément son `_id`.
- Garde le même nom de dossier d'une version à l'autre, pour que les joueurs conservent leurs réglages. Un numéro de version à la fin ne gêne pas.
- Dans un commentaire `.EXML`, n'écris jamais deux tirets à la suite (`--`) : le XML l'interdit.
- Tout s'affiche en texte simple : les liens et le HTML ne marchent pas.

## Si tu préfères un fichier à part

Mets `nms-mod-config.json` dans le dossier de ton mod. Il accepte les mêmes choses sous une autre forme, et l'emporte sur les commentaires. `low` et `high` sont la plage, `min` et `max` les bornes, `factor` le `x0.5` d'un préréglage.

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
