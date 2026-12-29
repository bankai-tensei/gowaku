# Pictures of the README

`showcase-light.png` and `showcase-dark.png` are screenshots of an application built with gowaku. The rest are drawn by the examples themselves, at a scale of 2: those of notes on the CPU by its tests, the others on the GPU, on Windows. To make those again:

```bash
go run ./examples/tategaki -png tategaki.png
go run ./examples/glass -png glass.png
go run ./examples/gallery -png desktop-light.png -state desktop
go run ./examples/gallery -png desktop-dark.png -state desktop -dark
go run ./examples/scripts -png scripts.png
```

```bash
NOTES_SHOTS="$PWD" go test ./examples/notes -run TestScenes_Play
```

The last command draws every scene of notes to the folder `NOTES_SHOTS`. The README uses `palette.png` as `palette-light.png`, `palette-dark.png`, `vertical.png` as `notes-vertical-light.png` and `vertical-dark.png` as `notes-vertical-dark.png`.
