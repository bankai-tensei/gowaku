# Pictures of the README

`showcase-light.png` and `showcase-dark.png` are screenshots of an application built with gowaku. The rest are drawn on the CPU by the tests of the examples, at a scale of 2. To make those again, give the tests a folder:

```bash
EXAMPLE_SHOTS="$PWD/shots" go test -count=1 ./examples/...
```

This draws every scene of every example. The README uses these:

| Picture here | Drawn as |
|---|---|
| `tategaki.png` | `tategaki.png` |
| `scripts.png` | `scripts.png` |
| `glass.png` | `glass.png` |
| `palette-light.png`, `palette-dark.png` | `notes-palette.png`, `notes-palette-dark.png` |
| `notes-vertical-light.png`, `notes-vertical-dark.png` | `notes-vertical.png`, `notes-vertical-dark.png` |
| `desktop-light.png`, `desktop-dark.png` | `gallery-desktop.png`, `gallery-desktop-dark.png` |
