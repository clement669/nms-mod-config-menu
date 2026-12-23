# Contribuer / Contributing

**Traduire / Translate.** Une langue = un fichier `lang/xx.json`. Copie `lang/en.json`, traduis les valeurs (pas les clés, ni ce qui est entre accolades) : la langue apparaît dans le menu. Un texte absent s'affiche en anglais.
One language = one `lang/xx.json` file. Copy `lang/en.json` and translate the values, not the keys or anything in braces.

**Documenter un mod / Document a mod.** [Formulaire / Form](https://github.com/clement669/nms-mod-config-menu/issues/new?template=document-a-mod.yml). Un aperçu automatique indique ce qui est nouveau ou modifié. Le propriétaire répond `/ok` pour accepter : le texte est ajouté à `contributions.json`, que l'outil télécharge à son ouverture. / An automatic preview shows what is new or changed. The owner replies `/ok` to accept.

**Décrire un réglage du jeu / Describe a game setting.** Textes dans `lang/*.json` (`params`), limites et groupes dans `reglages.json`.

**Publier / Release.** Change `version` dans `update.go`, ajoute une section dans `NOUVEAUTES.md` (un titre `### Nom de la langue` par langue), puis pousse sur `main`. GitHub compile et publie.

**Licence.** En proposant un texte ou du code, tu acceptes qu'il soit utilisé et diffusé avec l'outil. / By contributing, you agree that your text or code may be used and distributed with the tool.
