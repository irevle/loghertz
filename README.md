# Loghertz

Open a song and see what's in it: which frequencies are playing, how loud they
are, and what notes they land on.

![Loghertz showing a song's spectrum and waveform](images/screenshot.png)

I made this for a friend who composes music and wanted to study how other
songs sound.

The big graph is the spectrum at the current moment, low notes on the left and
high notes on the right. Point your cursor at it to read the frequency, the nearest note and
the level. The strip under it is the whole song. Drag it to move around.

It opens WAV, FLAC and MP3.

## Keys

Everything has a button too, except jumping to the next theme.

| Key          | Does              |
| ------------ | ----------------- |
| O            | open a song       |
| Space        | play or pause     |
| Left / Right | jump 5 seconds    |
| R            | back to the start |
| T            | next theme        |

## Themes

There are five presets built in. To make your own, press + in the theme menu. It copies
the current theme, and you change the colors from there. They save as you go.

## Download

Get it from the [releases page](https://github.com/irevle/loghertz/releases/latest),
unpack it and run `loghertz`. There's nothing to install.

Windows may warn you that it doesn't know the app, because I haven't paid to
have it signed. Click "More info", then "Run anyway".

> [!IMPORTANT]
> On Linux, the open dialog needs `zenity` installed.

## Building it yourself

You need [Go](https://go.dev/dl/) 1.27.5 or newer.

```sh
git clone https://github.com/irevle/loghertz
cd loghertz
go run .
```

You can also give it a file: `go run . song.flac`

## Known problems

- I use it on Linux. It builds for Windows, but nobody has tried it there yet.
- Dropping a file on the window doesn't work on some Wayland setups, like niri.
  Use the open button.
- MP3s start about 0.05 seconds late.
- Emoji in file names show up as boxes.

## License

[MIT](LICENSE). The Geist and Noto Sans fonts and the Lucide icons have their
own licenses, in `fonts/` and `icons/`.
