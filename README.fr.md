# NMS Mod Config Menu

[English](README.md) | **Français**

Un menu de réglages pour tes mods No Man's Sky. Change une valeur, bascule un interrupteur, enregistre, joue. Plus besoin de fouiller dans des fichiers avec un éditeur de texte.

![Les réglages d'un mod, avec l'explication de celui qui est sélectionné](docs/settings-fr.png)

**[Télécharger la dernière version](https://github.com/clement669/nms-mod-config-menu/releases/latest)** (Windows, gratuit, un seul fichier, sans installateur)

## Ce qu'il fait

- **Il trouve tes mods tout seul.** Ouvre-le : tes mods installés sont là, avec en tête ceux que tu peux régler.
- **Il explique les réglages.** Survole-en un pour lire à quoi il sert, sa valeur de départ et, quand elle est connue, sa valeur sans mod. Si l'outil devine seulement d'après le nom, il le dit.
- **Il active ou désactive un mod** d'un clic, sans rien supprimer.
- **Il permet de revenir en arrière.** Chaque changement est précédé d'une copie, et s'annule depuis la page Copies de sécurité.
- **Il conserve tes réglages** quand un mod est mis à jour. Si la mise à jour les efface, un clic suffit pour les remettre.
- **Il te prévient** quand deux mods remplacent le même fichier, ou quand le jeu a désactivé tous tes mods.
- **Il recrée les mods en script à ta place.** Certains mods sont fournis en script pour AMUMSS. L'outil le lance en arrière-plan, montre l'avancement, puis te laisse choisir ce qu'il installe.
- **Il parle ta langue** : français, anglais, espagnol, portugais et allemand.
- **Il propose ses mises à jour**, et ne les installe qu'avec ton accord.

## Pour commencer

1. Télécharge le fichier `.exe` de la [dernière version](https://github.com/clement669/nms-mod-config-menu/releases/latest) et range-le dans un dossier à toi, comme Documents.
2. Ouvre-le. S'il ne trouve pas le jeu, il te demande son dossier.
3. Choisis un mod, change ce que tu veux, puis clique sur Enregistrer.
4. Lance le jeu et profite ! Tes changements sont déjà en place.

**Faut-il autre chose ?** Pas pour la plupart des mods. Seuls ceux fournis en script ont besoin d'[AMUMSS](https://github.com/HolterPhylo/AMUMSS), un outil gratuit, fait par d'autres, à télécharger à part. Si tu n'en as pas, tu peux l'ignorer.

## Est-ce sans risque ?

**Windows affiche un avertissement la première fois.** L'outil n'est pas signé, car un certificat de signature se paie chaque année. Si tu l'as téléchargé depuis cette page, choisis *Informations complémentaires*, puis *Exécuter quand même*. Si tu préfères vérifier d'abord, tout le code est ici, et c'est GitHub qui en tire directement le fichier que tu télécharges.

- **Tes sauvegardes ne sont jamais touchées.** L'outil ne modifie que les fichiers des mods et la liste des mods activés dans le jeu.
- **Il n'enregistre rien pendant que le jeu tourne**, pour ne pas le perturber.
- **Il vérifie chaque valeur** et refuse celles qui n'ont pas de sens.
- **Rien sur toi n'est envoyé.** Il ne va sur Internet que pour chercher ses mises à jour sur GitHub.
- **Pour le supprimer**, efface le fichier. Ses copies de sécurité sont dans `%LOCALAPPDATA%\NMSModConfig`, que tu peux effacer aussi.

## Bon à savoir

- Il règle les mods, il ne les télécharge pas et ne les installe pas. Il fonctionne avec Vortex comme avec les mods installés à la main.
- Certains mods n'ont rien à régler, comme un nouveau modèle ou une couleur. Ils sont listés pour que tu puisses les activer ou les désactiver.
- Les mods livrés en fichiers `.pak` ou `.MBIN` ne sont pas lisibles : leurs réglages n'apparaissent pas.
- Avec AMUMSS, tous tes scripts actifs sont recréés à chaque fois, ce qui peut prendre quelques minutes. Rien n'entre dans le jeu sans ton accord.
- L'outil est jeune. Si un mod s'affiche mal ou qu'une explication est fausse, [dis-le ici](https://github.com/clement669/nms-mod-config-menu/issues).

---

Projet non officiel, sans lien avec Hello Games. Polices : Red Hat Display et Red Hat Text, sous licence SIL Open Font License. Défilement : Lenis, fenêtre : go-webview2, sous licence MIT.
