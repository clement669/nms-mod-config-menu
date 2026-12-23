# Contribuer / Contributing

**Traduire / Translate.** Une langue = un fichier `lang/xx.json`. Copie `lang/en.json`, traduis les valeurs (pas les clés, ni ce qui est entre accolades) : la langue apparaît dans le menu. Un texte absent s'affiche en anglais.
One language = one `lang/xx.json` file. Copy `lang/en.json` and translate the values, not the keys or anything in braces.

**Décrire un réglage / Describe a setting.** Textes dans `lang/*.json` (`params`), limites et groupes dans `reglages.json`.

**Publier / Release.** Change `version` dans `update.go`, ajoute une section dans `NOUVEAUTES.md` (un titre `### Nom de la langue` par langue), puis pousse sur `main`. GitHub compile et publie.
