# Réglages des mods, pour No Man's Sky

Un petit outil Windows, en français, pour régler les mods installés dans `GAMEDATA\MODS`.

- Il trouve le jeu, les mods et AMUMSS.
- Il explique chaque réglage au survol.
- Il active ou désactive les mods.
- Il copie les fichiers avant chaque changement.
- Il se met à jour depuis les versions publiées ici.

## Installer

Télécharge `Reglages-Mods-NMS.exe` dans la dernière version publiée, range-le dans un dossier à toi (Documents, par exemple), puis lance-le. Il n'est pas signé : Windows peut afficher un avertissement.

## Publier une version

Change `version` dans `update.go`, ajoute une section dans `NOUVEAUTES.md`, puis pousse sur `main`. GitHub compile et publie.

Les explications sont dans `explications.json`. Les données de l'outil sont dans `%LOCALAPPDATA%\NMSModConfig`.

Polices Red Hat Display et Red Hat Text, sous licence SIL Open Font License. Projet non officiel, sans lien avec Hello Games.
