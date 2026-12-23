# Make your mod talk to the tool

[Français](createurs-de-mods.md) | [Back to the README](../README.md)

The tool already reads most mods as they are. If you want yours to have a page of its own, with your explanations, sliders and presets, write a few keywords in a **comment**. The game skips comments, so your mod works the same without the tool.

Nothing is required. Use the keywords you like, in the order you like.

## Text mods (`.EXML`)

Put one comment at the top of the file, just under the first line:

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

That's all. This mod now has a clear name, an explanation, a separate warning, a slider, a preset, and a step for each setting: 5 for the climb speed, 0.1 for the refill.

## Script mods (`.lua`, for AMUMSS)

Same keywords, in Lua comments. Beside a value, there's no need to name it:

```lua
-- @author You
-- @about Fly higher, for longer.
-- @preset Rocket = JETPACK_SPEED 120

JETPACK_SPEED = 45  -- @label Climb speed @info Higher makes you climb faster. @vanilla 30 @range 10..200 @step 5
```

Ship the `.lua` file in your mod's folder, with the same name as in `ModScript`. AMUMSS doesn't copy comments into the files it builds, so the tool reads them from the script.

## Keywords

**About the mod**

| Keyword | What it's for |
|---|---|
| `@mod` | The name shown. |
| `@author` | Your name. |
| `@about` | One or two sentences about the mod. |
| `@nexus` | The number in your Nexus Mods address, for the button. |
| `@step 5` | Default step for all settings. Each one can have its own, see below. |

**About a setting**, after `@setting Name` or beside the value

| Keyword | What it's for |
|---|---|
| `@label` | A clear name. |
| `@info` | What changes in the game when you raise or lower it. |
| `@warning` | What to watch out for. Shown in its own block. Only if there's something to say. |
| `@vanilla` | The game's value, without any mod. |
| `@range 10..200` | Recommended range. It adds a slider. Players can go past it, with a warning. |
| `@limits 0..500` | Hard limits. The tool refuses anything beyond. |
| `@step 5` | How much the + and − buttons, and the slider, change this setting. Each setting has its own. |
| `@unit s` | Shown after the value, 8 characters at most. |
| `@advanced` | Hides it behind "technical settings". |

**One step for all, or one for each.** Write `@step` at the top, before the first `@setting`, and it becomes the default for every setting in the mod. Any setting can still have its own, which wins:

```
@mod My ship
@step 5

@setting HoverMinSpeed
  @info Uses the default step, 5.
@setting MiniWarpChargeTime @step 0.1
@setting MiniWarpSpeed      @step 1000
```

Any number above 0 works. Whole numbers always move by at least 1, unless you give that setting a decimal step of its own. Without any `@step`, the tool picks one from the size of the value. Players can hold Shift to go ten times faster.

**The same setting on several objects.** Put the object's `_id` first. What you write for `Rate` applies to all of them, and `BIOROOM/Rate` adds to it:

```
@setting BIOROOM/Rate   @vanilla -50 @range -150..-1 @step 5
@setting PLANTER/Rate   @vanilla -5  @range -15..-1  @step 1
```

`@group BIOROOM Biodome` gives an object a readable name.

Write values as they are in the file. In the game's files, power use is negative, so a biodome goes from `-150` to `-1`. The tool shows it the right way round.

**Presets**

```
@preset Off-Peak = x0.5
@preset Full Price = vanilla
@preset Rocket = JetpackMaxUpSpeed 120, BIOROOM/Rate -5
  @preset.fr Fusée
  @info Hold on tight.
```

- `x0.5` multiplies the game's values, so it needs `@vanilla`. It never rounds a whole number down to 0.
- `vanilla` puts the game's values back.
- You can list exact values, separated by commas, and mix everything: `x0.5, BIOROOM/Rate -5`.

**Other languages.** Add `.fr`, `.es`, `.pt` or `.de` to any text. Without a suffix, it's the default text.

```
@info Higher makes you climb faster.
@info.fr Plus haut, tu montes plus vite.
@info.de Höher heißt schneller steigen.
```

## The compatibility score

The bolt beside a mod's name fills up with what the mod tells the tool. It says nothing about the mod's quality.

| Points | For |
|---|---|
| 50 | The tool can read and change the settings. Every ordinary mod starts here. |
| 15 | `@info` on the settings |
| 10 | `@range` or `@limits` on the numbers |
| 5 | `@label` on the settings |
| 5 | `@vanilla`, unless the tool already knows the value |
| 5 | At least one `@preset` |
| 5 | `@about` and `@author` |
| 5 | `@info` in two languages or more |

Points are shared out: explaining half of your settings gives half the points. Technical settings don't count. If your mod only has switches, `@info` also earns the points for ranges. Mods with nothing to adjust have no bolt.

At 100%, the bolt is supercharged. [No Man's Bill](../cadeau/METADATA/REALITY/TABLES/BASEBUILDINGOBJECTSTABLE.EXML), the small mod offered with the tool, gets there with a single comment. You can start from it.

## Check your work

Open the tool, pick your mod and click the bolt. You'll see what's missing, and any keyword the tool didn't understand. After a change, switch back to the tool's window: it reads the files again.

## Good habits

- Share `.EXML` files. The tool can't read `.pak` or `.MBIN` files.
- Include only the values you change, and keep each file under 1 MB.
- Give each entry its `_id`.
- Keep the same folder name from one version to the next, so players keep their settings. A version number at the end is fine.
- In an `.EXML` comment, never write two hyphens in a row (`--`): XML doesn't allow it.
- Everything is shown as plain text, so links and HTML won't work.

## If you'd rather use a separate file

Put `nms-mod-config.json` in your mod's folder. It accepts the same things in another form, and wins over the comments. `low` and `high` are the range, `min` and `max` the limits, `factor` is the `x0.5` of a preset.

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
