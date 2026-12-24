# NMS Mod Config Menu

**English** | [Français](README.fr.md)

A settings menu for your No Man's Sky mods. Change a value, flip a switch, save, play. No more hunting through files with a text editor.

![The settings of a mod, with an explanation next to the selected one](docs/settings-en.png)

**[Download the latest version](https://github.com/clement669/nms-mod-config-menu/releases/latest)** (Windows, free, a single file with no installer)

## What it does

- **Finds your mods by itself.** Open it and your installed mods are listed, with the ones you can adjust at the top.
- **Explains the settings.** Point at one to read what it does, its original value and, when known, the value without mods. If the tool is only guessing from a setting's name, it says so.
- **Has profiles.** Keep one set of settings for solo and another for multiplayer, each with its own colour, and switch in a second.
- **Finds the troublemaker.** If the game crashes, the Help page narrows down which mod is behind it.
- **Has presets and sliders** for mods that support them. A small one comes free: **No Man's Bill** sets how much power each part of your base uses.
- **Turns mods on and off** with a switch, without deleting anything.
- **Lets you go back.** Every change is backed up first, and you can undo it from the Backups page.
- **Keeps your settings** when a mod is updated. If an update resets them, one click puts them back.
- **Sorts out conflicts.** It compares your mods value by value, shows which one wins, and lets you give priority to another in one click.
- **Warns you** when the game has turned all your mods off.
- **Rebuilds script mods for you.** Some mods come as scripts for AMUMSS. The tool runs it in the background, shows the progress, then lets you choose what to install.
- **Speaks your language**: English, French, Spanish, Portuguese and German.
- **Offers its own updates**, and installs them only when you say yes.

## Getting started

1. Download the `.exe` file from the [latest release](https://github.com/clement669/nms-mod-config-menu/releases/latest) and put it in a folder of your own, such as Documents.
2. Open it. If it can't find the game, it asks you for the folder.
3. Pick a mod, change what you like, then click Save.
4. Launch the game and enjoy! Your changes are already in place.

**Do I need anything else?** Not for most mods. Only mods that come as scripts need [AMUMSS](https://github.com/HolterPhylo/AMUMSS), a free tool made by other people that you download separately. If you don't have any, you can ignore it.

## Is it safe?

**Windows shows a warning the first time.** The tool isn't signed, because a signing certificate costs money every year. If you downloaded it from this page, choose *More info*, then *Run anyway*. If you'd rather check first, all the code is here, and GitHub builds the file you download directly from it.

- **Your saves are never touched.** The tool only changes mod files and the game's list of enabled mods.
- **It won't save while the game is running**, so it can't get in its way.
- **It checks every value** and refuses one that doesn't make sense.
- **Nothing about you is sent anywhere.** It only goes online to check GitHub for updates and new explanations.
- **To remove it**, delete the file. Its backups are in `%LOCALAPPDATA%\NMSModConfig`, which you can delete too.

## Help explain a mod

[![Document a mod](https://img.shields.io/badge/Document_a_mod-1d7f78?style=for-the-badge)](https://github.com/clement669/nms-mod-config-menu/issues/new?template=document-a-mod.yml)

Are you a mod author, or do you know a mod well? Fill in a table with its settings: what each one does, its default value, its hard limits and its recommended range. You can add translations if you like. No code needed, just a GitHub account.

The easiest way is the **Document this mod** button in the tool: it opens the form with the settings already listed. Each proposal is reviewed before it reaches other players.

## Do you make mods?

Yours probably works already. To make it fully compatible, let its files talk to the tool: write a few keywords in a text file named `nmsMCM_infos.txt`, in your mod's folder.

```
@author You
@about Fly higher, for longer.

@setting JetpackMaxUpSpeed
  @label Climb speed
  @info Higher makes you climb faster.
  @range 10..200
  @step 5
```

Your code stays as it is. If you prefer, the same keywords also work in comments, beside each value or at the top of the file.

The tool turns them into a page with your explanations, warnings, sliders, presets and name. Set one step for the whole mod, or give each setting its own: one can move by 0.1 and the next by 1000. Everything is optional, and the game ignores it.

**Watch the bolt** beside your mod's name. It starts at 50% for an ordinary mod and fills up with each thing you add. At 100%, it's supercharged. Click it to see what's missing.

**You don't have to start from a blank page.** Click the bolt, then **Prepare the info file**: the tool lists all your settings in it, and you just write your sentences. Then include that file in the archive you publish, so players get your explanations with the mod.

The **[guide for mod authors](docs/mod-authors.md)** lists every keyword, with examples to copy.

## Good to know

- It adjusts mods, it doesn't download or install them, apart from the small one it offers. It works alongside Vortex and mods you installed by hand.
- Some mods have nothing to adjust, such as a new model or colour. They are listed so you can turn them on or off.
- Mods delivered as `.pak` or `.MBIN` files can't be read, so their settings don't appear.
- With AMUMSS, all your active scripts are rebuilt each time, which can take a few minutes. Nothing goes into the game until you confirm.
- The tool is young. If a mod is shown wrongly, or an explanation is off, [tell us here](https://github.com/clement669/nms-mod-config-menu/issues).

## You may also like

**[NMS Save Editor](https://github.com/clement669/nms-save-editor)**, my other No Man's Sky tool: a graphical save editor. Equip your ship in one click, build a new one in 3D, find any item, save, play.

## Licence

© 2026 Clément Gagnot. You can use the tool freely for any noncommercial purpose, under the [PolyForm Strict License 1.0.0](LICENSE.md). Want to reuse the code, change it or share it elsewhere? [Ask me first](https://github.com/clement669/nms-mod-config-menu/issues): I'm open to it, as long as I'm credited and it stays noncommercial.

---

Unofficial project, not affiliated with Hello Games. Fonts: Red Hat Display and Red Hat Text, SIL Open Font License. Smooth scrolling: Lenis; window: go-webview2; both MIT License.
