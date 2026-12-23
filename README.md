# NMS Mod Config Menu

**English** | [Français](README.fr.md)

A settings menu for your No Man's Sky mods. Change a value, flip a switch, save, play. No more hunting through files with a text editor.

![The settings of a mod, with an explanation next to the selected one](docs/settings-en.png)

**[Download the latest version](https://github.com/clement669/nms-mod-config-menu/releases/latest)** (Windows, free, nothing to install)

## What it does

- **Finds your mods by itself.** Open it and your installed mods are listed, with the ones you can adjust at the top.
- **Explains the settings.** Point at one to read what it does, its original value and, when known, the value without mods. If the tool is only guessing from a setting's name, it says so.
- **Turns mods on and off** with a switch, without deleting anything.
- **Lets you go back.** Every change is backed up first, and you can undo it from the Backups page.
- **Warns you** when two mods replace the same file, or when the game has turned all your mods off.
- **Speaks your language**: English, French, Spanish, Portuguese and German.
- **Offers its own updates**, and installs them only when you say yes.

## Getting started

1. Download the `.exe` file from the [latest release](https://github.com/clement669/nms-mod-config-menu/releases/latest) and put it in a folder of your own, such as Documents.
2. Open it. If it can't find the game, it asks you for the folder.
3. Pick a mod, change what you like, then click Save.
4. Start the game. Changes apply the next time it launches.

## Is it safe?

**Windows shows a warning the first time.** The tool isn't signed, because a signing certificate costs money every year. If you downloaded it from this page, choose *More info*, then *Run anyway*. If you'd rather check first, all the code is here, and GitHub builds the file you download directly from it.

- **Your saves are never touched.** The tool only changes mod files and the game's list of enabled mods.
- **It won't save while the game is running**, so it can't get in its way.
- **It checks every value** and refuses one that doesn't make sense.
- **Nothing about you is sent anywhere.** It only goes online to check for updates on GitHub.
- **To remove it**, delete the file. Its backups are in `%LOCALAPPDATA%\NMSModConfig`, which you can delete too.

## Good to know

- It adjusts mods, it doesn't download or install them. It works alongside Vortex and mods you installed by hand. If Vortex later reinstalls a mod, that mod's settings go back to the author's.
- Some mods have nothing to adjust, such as a new model or colour. They are listed so you can turn them on or off.
- Mods delivered as `.pak` or `.MBIN` files can't be read, so their settings don't appear.
- If you use [AMUMSS](https://github.com/HolterPhylo/AMUMSS), the tool can also change the settings in your scripts. You then rebuild the mod with AMUMSS.
- The tool is young. If a mod is shown wrongly, or an explanation is off, [tell us here](https://github.com/clement669/nms-mod-config-menu/issues).

---

Unofficial project, not affiliated with Hello Games. Fonts: Red Hat Display and Red Hat Text, SIL Open Font License.
