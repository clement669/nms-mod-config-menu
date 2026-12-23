# Making a mod that works well with the tool

[Français](createurs-de-mods.md) | [Back to the README](../README.md)

Nothing here is required. The tool reads most mods as they are. These habits help it read yours better, and one optional file lets you write your own page.

## Good habits

**For text mods (`.EXML`)**

- Share `.EXML` files. The tool can't read `.pak` or `.MBIN` files.
- Include only the values you change. A short file is easier to read, and it clashes less with other mods.
- Give each entry its `_id`, for example `_id="BIOROOM"`. The tool uses it to name the group and to find the setting again after an update.
- Keep each file under 1 MB.
- Keep the same folder name from one version to the next. A version number at the end is fine: `My Mod 1.2` and `My Mod 1.3` count as the same mod, so players keep their settings.

**For AMUMSS scripts (`.lua`)**

- Put the values players may change at the top of the script, one per line: `JETPACK_SPEED = 45`.
- Add a comment on the same line or just above. The tool shows it as your note.
- Write the game's own value in that comment, such as `-- original: 30`. The tool then shows it as the value without mods.
- Ship the `.lua` file in the mod folder, with the same name as in `ModScript`.

## Your own page

Add a file named `nms-mod-config.json` to your mod's folder. The game doesn't use it. The tool turns it into a full page: your explanations, a separate warning, sliders, presets and your name.

For an AMUMSS mod, you can also leave it next to the script, as long as the script has its own folder inside `ModScript`.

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

[No Man's Bill](../cadeau), the small mod offered with the tool, is a complete example in five languages.

### At the top

| Field | What it's for |
|---|---|
| `format` | Always `1`. Required. |
| `name`, `description`, `author` | Shown at the top of the page. |
| `nexus` | The number in your Nexus Mods address, for the button. |
| `groups` | Readable names for your `_id`s: `{ "BIOROOM": "Biodome" }`. |
| `settings` | One entry per setting, see below. |
| `presets` | Up to 12, see below. |

Any text can be a single sentence, or one per language: `en`, `fr`, `es`, `pt`, `de`. If a language is missing, the tool uses English.

### Settings

Use the setting's name in the file, such as `JetpackMaxUpSpeed`. If it appears several times, put the `_id` first: `BIOROOM/Rate`. The more precise one wins.

| Field | What it's for |
|---|---|
| `label` | The name shown. |
| `info` | What changes in the game when you raise or lower it. |
| `warning` | What to watch out for, in its own block. |
| `vanilla` | The game's value, without any mod. |
| `min`, `max` | Hard limits. The tool refuses anything beyond. |
| `low`, `high` | Recommended range. Players can go past it, with a warning. |
| `step` | How much the + and − buttons change this setting: `1`, `5`, `0.01`... The slider follows it too. Without it, the tool picks one from the size of the value. |
| `unit` | Shown after the value, 8 characters at most. |
| `advanced` | `true` hides it behind "technical settings". |

Write values exactly as they are in the file. Power use is negative in the game's files, so for a biodome `low` is `-150` and `high` is `-1`. The tool shows them the right way round.

A slider appears when a setting has both ends of a range, recommended or hard.

### Presets

- `factor` multiplies the game's values. `0.5` halves them, `1` puts them back. It needs `vanilla`, and never rounds a whole number down to 0.
- `values` sets exact values. You can also write `"vanilla"` or `"mod"` to return to either one.
- Use both together to scale everything except a few settings.

A preset only fills in the page. Nothing is written until the player clicks Save.

## Check your file

Open the tool and pick your mod. If the file has a mistake, a message on its page tells you where. After a change, switch back to the tool's window: it reads the files again.

Everything you write is shown as plain text, so links and HTML won't work. The file can be up to 512 KB.
